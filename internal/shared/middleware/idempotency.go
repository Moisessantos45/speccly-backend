package middleware

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

const (
	idempotencyTTL          = 5 * time.Minute
	idempotencyLockTTL      = 30 * time.Second
	idempotencyRedisTimeout = 300 * time.Millisecond
	idempotencyProcessing   = `{"status_code":0}`
)

type cachedResponse struct {
	StatusCode  int             `json:"status_code"`
	ContentType string          `json:"content_type,omitempty"`
	Body        json.RawMessage `json:"body,omitempty"`
}

// bodyWriter wraps gin.ResponseWriter to capture the response body.
type bodyWriter struct {
	gin.ResponseWriter
	body   *bytes.Buffer
	status int
	wrote  bool
}

func (w *bodyWriter) Write(b []byte) (int, error) {
	if !w.wrote {
		w.wrote = true
		if w.status == 0 {
			w.status = http.StatusOK
		}
	}
	w.body.Write(b)
	return w.ResponseWriter.Write(b)
}

func (w *bodyWriter) WriteHeader(code int) {
	if !w.wrote {
		w.wrote = true
	}
	w.status = code
	w.ResponseWriter.WriteHeader(code)
}

func (w *bodyWriter) WriteHeaderNow() {
	if !w.wrote {
		w.wrote = true
		w.status = w.ResponseWriter.Status()
	}
	w.ResponseWriter.WriteHeaderNow()
}

// WriteString writes a string to the response (used by c.String internally).
func (w *bodyWriter) WriteString(s string) (int, error) {
	return w.Write([]byte(s))
}

func idempotencyScopeKey(c *gin.Context, key string) string {
	userID := "anon"
	if v, ok := c.Get("userID"); ok && v != nil {
		if s := strings.TrimSpace(fmt.Sprint(v)); s != "" {
			userID = s
		}
	}
	return fmt.Sprintf("idemp:%s:%s:%s:%s", c.Request.Method, c.Request.URL.Path, userID, key)
}

func IdempotencyMiddleware(rd *redis.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Solo aplica a métodos que crean/modifican recursos
		if c.Request.Method != http.MethodPost &&
			c.Request.Method != http.MethodPut &&
			c.Request.Method != http.MethodPatch {
			c.Next()
			return
		}

		key := strings.TrimSpace(c.GetHeader("X-Idempotency-Key"))
		if key == "" {
			c.Next()
			return
		}

		// Degradación segura si Redis no está inicializado
		if rd == nil {
			c.Next()
			return
		}

		redisKey := idempotencyScopeKey(c, key)

		// Adquisición atómica del lock para evitar race condition entre requests concurrentes
		lockCtx, cancelLock := context.WithTimeout(c.Request.Context(), idempotencyRedisTimeout)
		acquired, err := rd.SetNX(lockCtx, redisKey, idempotencyProcessing, idempotencyLockTTL).Result()
		cancelLock()
		if err != nil {
			slog.Warn("idempotency redis SetNX failed, bypassing",
				"request_id", c.GetString("RequestID"),
				"error", err,
			)
			c.Next()
			return
		}

		if !acquired {
			getCtx, cancelGet := context.WithTimeout(c.Request.Context(), idempotencyRedisTimeout)
			val, err := rd.Get(getCtx, redisKey).Result()
			cancelGet()

			if err != nil {
				if errors.Is(err, redis.Nil) {
					// La clave expiró o se limpió justo entre SetNX y Get; reintentar lock una vez
					retryCtx, cancelRetry := context.WithTimeout(c.Request.Context(), idempotencyRedisTimeout)
					acquired, err = rd.SetNX(retryCtx, redisKey, idempotencyProcessing, idempotencyLockTTL).Result()
					cancelRetry()
					if err != nil {
						slog.Warn("idempotency redis retry SetNX failed, bypassing",
							"request_id", c.GetString("RequestID"),
							"error", err,
						)
						c.Next()
						return
					}
					if !acquired {
						c.AbortWithStatusJSON(http.StatusConflict, gin.H{"message": "Request ya en proceso"})
						return
					}
				} else {
					slog.Warn("idempotency redis Get failed, bypassing",
						"request_id", c.GetString("RequestID"),
						"error", err,
					)
					c.Next()
					return
				}
			} else {
				var cached cachedResponse
				if json.Unmarshal([]byte(val), &cached) == nil && cached.StatusCode > 0 {
					contentType := cached.ContentType
					if contentType == "" {
						contentType = "application/json; charset=utf-8"
					}
					c.Header("Content-Type", contentType)
					c.Header("X-Idempotency-Replayed", "true")
					c.Writer.WriteHeader(cached.StatusCode)
					if len(cached.Body) > 0 {
						_, _ = c.Writer.Write(cached.Body)
					}
					c.Abort()
					return
				}

				// Key existe pero sigue en estado "processing"
				c.AbortWithStatusJSON(http.StatusConflict, gin.H{"message": "Request ya en proceso"})
				return
			}
		}

		// Liberar el lock si el handler entra en panic antes de completar
		completed := false
		defer func() {
			if !completed {
				delCtx, cancelDel := context.WithTimeout(context.Background(), idempotencyRedisTimeout)
				_ = rd.Del(delCtx, redisKey).Err()
				cancelDel()
			}
		}()

		// Wrap response writer para capturar la respuesta
		bw := &bodyWriter{
			ResponseWriter: c.Writer,
			body:           &bytes.Buffer{},
			status:         0,
		}
		c.Writer = bw

		c.Next()

		completed = true

		// Después del handler: cachear o limpiar usando contexto independiente con timeout
		finalStatus := bw.status
		if finalStatus == 0 {
			finalStatus = c.Writer.Status()
		}
		if finalStatus == 0 {
			finalStatus = http.StatusOK
		}

		saveCtx, cancelSave := context.WithTimeout(context.Background(), idempotencyRedisTimeout)
		defer cancelSave()

		if finalStatus >= 200 && finalStatus < 400 {
			rawBody := bw.body.Bytes()
			// Evita cachear payloads comprimidos o no-JSON que corromperían json.RawMessage
			if len(rawBody) == 0 || json.Valid(rawBody) {
				cached := cachedResponse{
					StatusCode:  finalStatus,
					ContentType: c.Writer.Header().Get("Content-Type"),
				}
				if len(rawBody) > 0 {
					cached.Body = json.RawMessage(rawBody)
				}
				if data, marshalErr := json.Marshal(cached); marshalErr == nil {
					if setErr := rd.Set(saveCtx, redisKey, data, idempotencyTTL).Err(); setErr != nil {
						slog.Warn("idempotency redis Set failed",
							"request_id", c.GetString("RequestID"),
							"error", setErr,
						)
					}
					return
				}
			}
		}

		// Error del handler o respuesta no cacheable: eliminar lock para permitir reintento
		if delErr := rd.Del(saveCtx, redisKey).Err(); delErr != nil {
			slog.Warn("idempotency redis Del failed",
				"request_id", c.GetString("RequestID"),
				"error", delErr,
			)
		}
	}
}
