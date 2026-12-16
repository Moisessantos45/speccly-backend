package middleware

import (
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
)

const SlowRequestThreshold = 200 * time.Millisecond

// NewAppLogger construye un *slog.Logger JSON en producción y texto en desarrollo.
func NewAppLogger(isProd bool) *slog.Logger {
	if isProd {
		return slog.New(slog.NewJSONHandler(os.Stdout, nil))
	}
	return slog.New(slog.NewTextHandler(os.Stdout, nil))
}

// RequestLogger reemplaza gin.Logger() con log/slog.
// En producción solo registra errores (status >= 400) y peticiones lentas (> 200ms) con request_id.
func RequestLogger(isProd bool) gin.HandlerFunc {
	return RequestLoggerWithConfig(NewAppLogger(isProd), isProd, SlowRequestThreshold)
}

// RequestLoggerWithConfig permite inyectar un logger y umbral personalizados (útil para tests).
func RequestLoggerWithConfig(logger *slog.Logger, isProd bool, slowThreshold time.Duration) gin.HandlerFunc {
	if logger == nil {
		logger = slog.Default()
	}

	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		rawQuery := c.Request.URL.RawQuery

		c.Next()

		latency := time.Since(start)
		status := c.Writer.Status()
		isSlow := slowThreshold > 0 && latency > slowThreshold
		isError := status >= http.StatusBadRequest

		if isProd && !isError && !isSlow {
			return
		}

		level := slog.LevelInfo
		msg := "http_request"
		switch {
		case status >= http.StatusInternalServerError:
			level = slog.LevelError
			msg = "http_server_error"
		case isError:
			level = slog.LevelWarn
			msg = "http_client_error"
		case isSlow:
			level = slog.LevelWarn
			msg = "http_slow_request"
		}

		attrs := []slog.Attr{
			slog.String("request_id", c.GetString("RequestID")),
			slog.String("method", c.Request.Method),
			slog.String("path", path),
			slog.Int("status", status),
			slog.Int64("latency_ms", latency.Milliseconds()),
			slog.String("ip", c.ClientIP()),
		}
		if rawQuery != "" && !isProd {
			attrs = append(attrs, slog.String("query", rawQuery))
		}
		if len(c.Errors) > 0 {
			attrs = append(attrs, slog.String("errors", c.Errors.String()))
		}

		logger.LogAttrs(c.Request.Context(), level, msg, attrs...)
	}
}
