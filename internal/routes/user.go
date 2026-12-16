package routes

import (
	"speccly/internal/features/user"

	"github.com/gin-gonic/gin"
)

func UserRoutes(rg *gin.RouterGroup) {
	h := user.NewHandler(userUc)

	protected := rg.Group("/users")
	protected.Use(authMiddleware())
	protected.Use(idempotencyMiddleware())
	{
		protected.GET("/me", h.GetByAuthID)
		protected.POST("/complete-profile", h.CompleteProfile)
		protected.POST("/upload-avatar", h.UploadAvatar)
		protected.PUT("", h.Update)
		// protected.PATCH("/me/update-access-count", h.UpdateAccessCount)
	}
}
