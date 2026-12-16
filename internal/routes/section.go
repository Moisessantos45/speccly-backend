package routes

import (
	"speccly/internal/features/section"

	"github.com/gin-gonic/gin"
)

func SectionRoutes(rg *gin.RouterGroup) {
	h := section.NewHandler(sectionUc)

	protected := rg.Group("/sections")
	protected.Use(authMiddleware())
	protected.Use(idempotencyMiddleware())
	{
		protected.GET("/statuses", h.GetAllStatuses)
		protected.GET("/space/:slug", h.GetAll)
		protected.GET("/slug/:slug", h.GetBySlug)
		protected.GET("/:id", h.GetByID)

		protected.POST("/space/:slug", h.Create)
		protected.PUT("/:id", h.Update)
		protected.PUT("/:id/status", h.TogleStatus)
	}
}
