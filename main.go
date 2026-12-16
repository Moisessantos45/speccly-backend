package main

import (
	"context"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"speccly/config"
	"speccly/config/db"
	"speccly/internal/routes"
	"speccly/internal/shared/helper"
	"speccly/internal/shared/middleware"
	"strings"
	"syscall"
	"time"

	// _ "net/http/pprof"

	"github.com/danielkov/gin-helmet/ginhelmet"
	"github.com/gin-contrib/cors"
	"github.com/gin-contrib/gzip"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"golang.org/x/time/rate"
)

func shouldEnableGinGzip(isProd bool) bool {
	if v := strings.TrimSpace(strings.ToLower(os.Getenv("ENABLE_GIN_GZIP"))); v != "" {
		return v == "true" || v == "1"
	}
	return !isProd
}

func main() {
	if err := godotenv.Load(); err != nil {
		fmt.Println("Advertencia: no se encontró .env, se usan variables de entorno del sistema")
	}

	isProd := strings.TrimSpace(os.Getenv("GO_ENV")) == "prod"
	slog.SetDefault(middleware.NewAppLogger(isProd))

	if err := db.Connect(); err != nil {
		fmt.Println("Error initializing database:", err)
		return
	}

	if err := db.InitializeDatabase(); err != nil {
		fmt.Println("Error initializing database:", err)
		return
	}

	if err := config.InitRedis(context.Background()); err != nil {
		fmt.Println("Error initializing Redis:", err)
		return
	}

	go func() {
		defer func() {
			if r := recover(); r != nil {
				log.Printf("Recovered in cache goroutine: %v", r)
			}
		}()

		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		if sqlDB, err := db.GetSQLDB(); err == nil {
			if err := sqlDB.PingContext(ctx); err != nil {
				log.Printf("Advertencia en warm-up de DB: %v", err)
			}
		}
	}()

	// pprof debug server — solo en localhost para no exponer datos internos
	// Descomentar para profiling en desarrollo:
	// go func() {
	// 	log.Println("pprof disponible en http://localhost:6060/debug/pprof/")
	// 	log.Println(http.ListenAndServe("localhost:6060", nil))
	// }()

	HOST_PORT := os.Getenv("HOST_PORT")
	HOST_URL_DEV := os.Getenv("HOST_URL_DEV")
	HOST_URL_PROD := os.Getenv("HOST_URL_PROD")
	HOST_API_PROD := os.Getenv("HOST_API_PROD")
	HOST_URL_DEV_V2 := os.Getenv("HOST_URL_DEV_V2")

	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(middleware.RequestIDMiddleware())
	r.Use(middleware.RequestLogger(isProd), middleware.SafeRecovery())
	r.HandleMethodNotAllowed = true
	r.NoRoute(middleware.NotFound)
	r.NoMethod(middleware.MethodNotAllowed)
	if isProd {
		_ = r.SetTrustedProxies([]string{"127.0.0.1", "::1"})
	} else {
		_ = r.SetTrustedProxies(nil)
	}

	// En producción Nginx ya aplica gzip en C; desactivarlo en Gin ahorra CPU/memoria
	// y evita conflictos con IdempotencyMiddleware. Puede controlarse con ENABLE_GIN_GZIP.
	if shouldEnableGinGzip(isProd) {
		r.Use(gzip.Gzip(gzip.DefaultCompression,
			gzip.WithExcludedPaths([]string{"/health", "/ready", "/api/test"}),
			gzip.WithExcludedExtensions([]string{".png", ".gif", ".jpeg", ".jpg", ".webp", ".zip", ".gz"}),
		))
	}
	r.Use(ginhelmet.Default())
	r.Use(ginhelmet.Referrer())

	// Orígenes permitidos: sin vacíos (variables sin definir) y sin el origen de desarrollo en producción.
	candidates := []string{HOST_URL_PROD, HOST_API_PROD}
	if !isProd {
		candidates = append(candidates, HOST_URL_DEV, HOST_URL_DEV_V2)
	}

	allowOrigins := make([]string, 0, len(candidates))
	for _, o := range candidates {
		o = strings.TrimSpace(o)
		if o != "" && o != "*" {
			allowOrigins = append(allowOrigins, o)
		}
	}

	r.Use(cors.New(cors.Config{
		AllowOrigins:     allowOrigins,
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "PATCH", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization", "X-Requested-With", "X-Idempotency-Key"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	middleware.StartCleanup()
	// 25 req/seg con burst 80 a nivel global, compartido entre instancias vía Redis
	r.Use(middleware.RateLimiterRedis(config.Rdb, "global", rate.Limit(25), 80))

	// Solo application/json y multipart/form-data, con límites de tamaño y validación de JSON
	r.MaxMultipartMemory = 8 << 20
	r.Use(middleware.RequestGuard(middleware.DefaultGuardConfig))

	// Los errores de validación usan los nombres del tag json (p. ej. first_name)
	helper.RegisterJSONTagName()

	routes.Init()
	api := r.Group("/api/v1")
	{
		routes.UserRoutes(api)
		routes.SpaceRoutes(api)
		routes.SectionRoutes(api)
		routes.TaskRoutes(api)
		routes.StorageRoutes(api)
	}

	auth := api.Group("/auth")
	{
		routes.AuthRoutes(auth)
	}

	r.GET("/", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "Welcome to the CV API",
		})
	})

	r.GET("/api/test", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "OK"})
	})

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	addr := fmt.Sprintf(":%s", HOST_PORT)
	if isProd {
		addr = fmt.Sprintf("127.0.0.1:%s", HOST_PORT)
	}

	log.Println("Server starting on ...", addr)
	httpSrv := &http.Server{
		Addr:              addr,
		Handler:           r,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       120 * time.Second,
		MaxHeaderBytes:    1 << 20,
	}

	go func() {
		if err := httpSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal("Server failed: ", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := httpSrv.Shutdown(ctx); err != nil {
		log.Println("Server forced to shutdown:", err)
	}

	if config.Rdb != nil {
		if err := config.Rdb.Close(); err != nil {
			log.Println("Error closing Redis:", err)
		}
	}

	db.CloseDB()

	log.Println("Server exiting")
}
