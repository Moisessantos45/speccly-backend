package middleware

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"speccly/internal/shared/utils"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

func init() {
	gin.SetMode(gin.TestMode)
}

func TestJSONDepthOK(t *testing.T) {
	tests := []struct {
		name string
		body string
		max  int
		want bool
	}{
		{name: "flat object", body: `{"a":1,"b":"hello"}`, max: 1, want: true},
		{name: "exceeds max", body: `{"a":{"b":1}}`, max: 1, want: false},
		{name: "exact max", body: `{"a":{"b":[1,2,3]}}`, max: 3, want: true},
		{name: "braces inside string ignored", body: `{"a":"{{{{{[[[[["}`, max: 1, want: true},
		{name: "escaped quote inside string", body: `{"a":"foo \" { [ bar"}`, max: 1, want: true},
		{name: "escaped backslash before closing quote", body: `{"a":"foo\\","b":{"c":1}}`, max: 2, want: true},
		{name: "escaped backslash exceeds max", body: `{"a":"foo\\","b":{"c":1}}`, max: 1, want: false},
		{name: "primitive value depth zero", body: `123`, max: 0, want: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if !json.Valid([]byte(tc.body)) {
				t.Fatalf("test fixture is not valid JSON: %s", tc.body)
			}
			if got := jsonDepthOK([]byte(tc.body), tc.max); got != tc.want {
				t.Fatalf("jsonDepthOK(%s, %d) = %v, want %v", tc.body, tc.max, got, tc.want)
			}
		})
	}
}

func TestJSONDepthOKZeroAllocs(t *testing.T) {
	payload := []byte(`{"user":{"name":"Alice \"dev\"","tags":["go","{nested}","\\"]},"meta":{"ok":true}}`)
	allocs := testing.AllocsPerRun(100, func() {
		if !jsonDepthOK(payload, 20) {
			t.Fatal("expected payload to pass depth check")
		}
	})
	if allocs != 0 {
		t.Fatalf("expected 0 allocs/op, got %v", allocs)
	}
}

func TestIdempotencyNilRedisDegradesSafely(t *testing.T) {
	r := gin.New()
	r.Use(IdempotencyMiddleware(nil))
	r.POST("/payments", func(c *gin.Context) {
		c.JSON(http.StatusCreated, gin.H{"ok": true})
	})

	req := httptest.NewRequest(http.MethodPost, "/payments", strings.NewReader(`{}`))
	req.Header.Set("X-Idempotency-Key", "abc-123")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d", rec.Code)
	}
}

func TestIdempotencyScopeKey(t *testing.T) {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/api/v1/users", nil)

	if got := idempotencyScopeKey(c, "k1"); got != "idemp:POST:/api/v1/users:anon:k1" {
		t.Fatalf("unexpected anon scope key: %s", got)
	}

	c.Set("userID", "42")
	if got := idempotencyScopeKey(c, "k1"); got != "idemp:POST:/api/v1/users:42:k1" {
		t.Fatalf("unexpected user scope key: %s", got)
	}
}

func TestRequestLoggerProdFiltering(t *testing.T) {
	var buf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&buf, nil))

	r := gin.New()
	r.Use(RequestIDMiddleware())
	r.Use(RequestLoggerWithConfig(logger, true, 30*time.Millisecond))
	r.GET("/fast", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})
	r.GET("/bad", func(c *gin.Context) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "bad"})
	})
	r.GET("/slow", func(c *gin.Context) {
		time.Sleep(45 * time.Millisecond)
		c.JSON(http.StatusOK, gin.H{"slow": true})
	})

	// 1. Fast 200 in prod -> no log output
	req := httptest.NewRequest(http.MethodGet, "/fast", nil)
	req.Header.Set("X-Request-ID", "req-fast")
	r.ServeHTTP(httptest.NewRecorder(), req)
	if buf.Len() != 0 {
		t.Fatalf("expected no log for fast 200 in prod, got: %s", buf.String())
	}

	// 2. 400 in prod -> logged with request_id
	req = httptest.NewRequest(http.MethodGet, "/bad", nil)
	req.Header.Set("X-Request-ID", "req-bad")
	r.ServeHTTP(httptest.NewRecorder(), req)
	if !strings.Contains(buf.String(), `"request_id":"req-bad"`) || !strings.Contains(buf.String(), `"status":400`) {
		t.Fatalf("expected 400 log with request_id, got: %s", buf.String())
	}

	// 3. Slow 200 in prod -> logged with request_id
	buf.Reset()
	req = httptest.NewRequest(http.MethodGet, "/slow", nil)
	req.Header.Set("X-Request-ID", "req-slow")
	r.ServeHTTP(httptest.NewRecorder(), req)
	if !strings.Contains(buf.String(), `"request_id":"req-slow"`) || !strings.Contains(buf.String(), `"http_slow_request"`) {
		t.Fatalf("expected slow request log with request_id, got: %s", buf.String())
	}
}

func TestAuthMiddlewarePASETO(t *testing.T) {
	t.Setenv("SECRET_KEY_JWT", "0123456789abcdef0123456789abcdef")
	maker := utils.NewPasetoMaker()

	r := gin.New()
	r.Use(AuthMiddleware(maker, nil))
	r.GET("/me", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"user_id": c.GetString("userID")})
	})

	// Token inválido -> 401
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/me", nil)
	req.Header.Set("Authorization", "Bearer invalid-token-string-that-is-long-enough")
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for invalid token, got %d", rec.Code)
	}

	// Token PASETO válido con rd == nil -> 200
	tok, err := maker.NewTokenWithPlatform("77", "web", 5*time.Minute)
	if err != nil {
		t.Fatalf("failed to generate token: %v", err)
	}
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/me", nil)
	req.Header.Set("Authorization", "Bearer "+tok)
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"user_id":"77"`) {
		t.Fatalf("expected 200 with user_id=77, got %d %s", rec.Code, rec.Body.String())
	}
}

func TestPreAuthMiddlewareNilRedisFailsClosed(t *testing.T) {
	r := gin.New()
	r.Use(PreAuthMiddleware(nil))
	r.POST("/2fa", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/2fa", nil)
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected 503 when Redis is nil for PreAuthMiddleware, got %d", rec.Code)
	}
}
