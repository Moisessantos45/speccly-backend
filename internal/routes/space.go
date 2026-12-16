package routes

import (
	"speccly/internal/features/space"

	"github.com/gin-gonic/gin"
)

func SpaceRoutes(rg *gin.RouterGroup) {
	s := space.NewHandler(spaceUc)

	protected := rg.Group("/spaces")
	protected.Use(authMiddleware())
	protected.Use(idempotencyMiddleware())
	{
		protected.GET("/roles", s.GetAllRoles)
		protected.GET("/types", s.GetAllSpaceTypes)
		protected.GET("", s.GetAll)
		protected.GET("/:id", s.GetByID)
		protected.GET("/:id/dashboard", s.GetDashboard)
		protected.GET("/slug/:slug", s.GetBySlug)
		protected.POST("", s.Create)
		protected.PUT("/:id", s.Update)
		protected.DELETE("/:id", s.Deactivate)

		members := protected.Group("/members")
		{
			members.GET("/statuses", s.GetAllStatusMembers)
			members.GET("/:slug", s.GetAllMembers)
			members.GET("/:slug/me", s.GetMyRole)
			members.POST("/join", s.JoinMember)
			members.POST("/:slug", s.CreateMember)
			members.POST("/:slug/resend-invitation", s.ResendInvitation)
			members.PUT("/:slug/:member_auth_id/role", s.UpdateMemberRole)
			members.PUT("/:slug/:member_auth_id/status", s.TogleMemberStatus)
		}
	}
}
