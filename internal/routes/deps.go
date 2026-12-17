package routes

import (
	"os"
	"speccly/config"
	"speccly/config/db"
	"speccly/internal/features/auth"
	"speccly/internal/features/section"
	"speccly/internal/features/space"
	"speccly/internal/features/storage"
	"speccly/internal/features/tasks"
	"speccly/internal/features/user"
	"speccly/internal/shared/middleware"
	"speccly/internal/shared/utils"

	"github.com/gin-gonic/gin"
)

var (
	maker  *utils.PasetoMaker
	authUc auth.Service
	userUc user.Service

	spaceUc   space.Service
	sectionUc section.Service
	tasksUc   tasks.Service

	storageUc storage.Service
)

func Init() {
	rd := config.Rdb
	maker = utils.NewPasetoMaker()

	frontendURL := os.Getenv("HOST_URL_PROD")
	if frontendURL == "" {
		frontendURL = "http://localhost:3000"
	}

	aRp := auth.NewPostgresRepository(db.DB)
	authUc = auth.NewUseCase(aRp, rd, maker, frontendURL)

	uRp := user.NewPostgresRepository(db.DB)
	userUc = user.NewUseCase(uRp, authUc, rd)

	spRp := space.NewPostgresRepository(db.DB)
	spaceUc = space.NewUseCase(spRp, authUc, rd, frontendURL)

	secRp := section.NewPostgresRepository(db.DB)
	sectionUc = section.NewUseCase(secRp, spaceUc, rd)

	tRp := tasks.NewPostgresRepository(db.DB)
	tasksUc = tasks.NewUseCase(tRp, spaceUc, sectionUc, rd)

	stRp := storage.NewPostgresRepository(db.DB)
	storageUc = storage.NewUseCase(stRp)
}

func authMiddleware() gin.HandlerFunc {
	return middleware.AuthMiddleware(maker, config.Rdb)
}

func preAuthMiddleware() gin.HandlerFunc {
	return middleware.PreAuthMiddleware(config.Rdb)
}

func idempotencyMiddleware() gin.HandlerFunc {
	return middleware.IdempotencyMiddleware(config.Rdb)
}
