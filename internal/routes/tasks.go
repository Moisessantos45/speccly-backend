package routes

import (
	"speccly/internal/features/tasks"

	"github.com/gin-gonic/gin"
)

func TaskRoutes(rg *gin.RouterGroup) {
	h := tasks.NewHandler(tasksUc)

	protected := rg.Group("/tasks")
	protected.Use(authMiddleware())
	protected.Use(idempotencyMiddleware())
	{
		protected.GET("/execution-modes", h.GetAllExecutionModes)
		protected.GET("/submission-statuses", h.GetAllSubmissionStatus)
		protected.GET("/priorities", h.GetAllPriorities)
		protected.GET("/space/:slug", h.GetAll)
		protected.GET("/space/:slug/calendar", h.GetCalendar)
		protected.GET("/section/:slug", h.GetAllBySectionSlug)
		protected.GET("/:id", h.GetByID)

		protected.POST("/space/:slug", h.Create)
		protected.PUT("/:id", h.Update)

		protected.POST("/:id/assignees", h.AddAssignees)
		protected.DELETE("/:id/assignees", h.RemoveAssignees)

		submissions := protected.Group("/submissions")
		{
			submissions.PUT("/:submission_id/status", h.UpdateSubmissionStatus)
			submissions.PUT("/:submission_id/content", h.UpdateSubmissionContent)
			submissions.GET("/:submission_id/events", h.GetSubmissionEvents)
			submissions.POST("/:submission_id/comments", h.AddComment)
			submissions.GET("/:submission_id/comments", h.GetComments)
		}
	}
}
