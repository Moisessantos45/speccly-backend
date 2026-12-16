package space

import (
	"log"
	"speccly/internal/shared/errorsx"
	"speccly/internal/shared/helper"
	"speccly/internal/shared/utils"

	"github.com/gin-gonic/gin"
)

type CreateSpaceInput struct {
	Name        string `json:"name" binding:"required"`
	Description string `json:"description" binding:"required"`
	SpaceTypeID uint64 `json:"space_type_id" binding:"required"`
	Color       string `json:"color" binding:"required"`
}

type UpdateSpaceInput struct {
	Name        *string `json:"name"`
	Description *string `json:"description"`
	SpaceTypeID *uint64 `json:"space_type_id"`
	Color       *string `json:"color"`
}

type CreateSpaceMemberInput struct {
	Email  string `json:"email" binding:"required,email"`
	RoleID uint64 `json:"role_id" binding:"required"`
}

type ResendInvitationInput struct {
	Email string `json:"email" binding:"required,email"`
}

type UpdateSpaceMemberRoleInput struct {
	RoleID uint64 `json:"role_id" binding:"required"`
}

type TogleSpaceMemberStatusInput struct {
	StatusID uint64 `json:"status_id" binding:"required"`
}

type Handler struct {
	s Service
}

func NewHandler(s Service) *Handler {
	return &Handler{s: s}
}

func jwtError(c *gin.Context, err error) {
	log.Printf("Error extrayendo datos del JWT: %v", err)
	helper.RespondError(c, errorsx.ErrUnauthorized)
}

func (h *Handler) GetAllRoles(c *gin.Context) {
	_, userID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		jwtError(c, err)
		return
	}

	result, err := h.s.GetAllRoles(c.Request.Context(), userID)
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(200, gin.H{
		"data":    result,
		"message": "Roles obtenidos correctamente",
		"success": true,
	})
}

func (h *Handler) GetAllSpaceTypes(c *gin.Context) {
	_, userID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		jwtError(c, err)
		return
	}

	result, err := h.s.GetAllSpaceTypes(c.Request.Context(), userID)
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(200, gin.H{
		"data":    result,
		"message": "Tipos de espacios obtenidos correctamente",
		"success": true,
	})
}

func (h *Handler) GetAllStatusMembers(c *gin.Context) {
	_, userID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		jwtError(c, err)
		return
	}

	result, err := h.s.GetAllStatusMembers(c.Request.Context(), userID)
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(200, gin.H{
		"data":    result,
		"message": "Estados de miembros obtenidos correctamente",
		"success": true,
	})
}

func (h *Handler) GetAll(c *gin.Context) {
	_, userID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		jwtError(c, err)
		return
	}

	params, err := utils.ParseStateQuery(c)
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	result, err := h.s.GetAll(c.Request.Context(), userID, params.Page, params.PageSize)
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(200, gin.H{
		"data":    result,
		"message": "Espacios obtenidos correctamente",
		"success": true,
	})
}

func (h *Handler) GetAllMembers(c *gin.Context) {
	_, userID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		jwtError(c, err)
		return
	}

	slug, err := utils.ValidateParamsSlug(c, "")
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	params, err := utils.ParseStateQuery(c)
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	result, err := h.s.GetAllMembers(c.Request.Context(), userID, slug, params.Page, params.PageSize, params.State)
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(200, gin.H{
		"data":    result,
		"message": "Miembros obtenidos correctamente",
		"success": true,
	})
}

func (h *Handler) GetByID(c *gin.Context) {
	_, userID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		jwtError(c, err)
		return
	}

	id, err := utils.ValidateParamsId(c, "")
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	result, err := h.s.GetByID(c.Request.Context(), userID, id)
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(200, gin.H{
		"data":    result,
		"message": "Espacio obtenido correctamente",
		"success": true,
	})
}

func (h *Handler) GetBySlug(c *gin.Context) {
	_, userID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		jwtError(c, err)
		return
	}

	slug, err := utils.ValidateParamsSlug(c, "")
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	result, err := h.s.GetBySlug(c.Request.Context(), userID, slug)
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(200, gin.H{
		"data":    result,
		"message": "Espacio obtenido correctamente",
		"success": true,
	})
}

func (h *Handler) Create(c *gin.Context) {
	_, userID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		jwtError(c, err)
		return
	}

	var req CreateSpaceInput
	if !helper.BindJSON(c, &req) {
		return
	}

	err = h.s.Create(c.Request.Context(), userID, req.Name, req.Description, req.SpaceTypeID, req.Color)
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(201, gin.H{
		"message": "Espacio creado correctamente",
		"success": true,
	})
}

func (h *Handler) CreateMember(c *gin.Context) {
	_, userID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		jwtError(c, err)
		return
	}

	slug, err := utils.ValidateParamsSlug(c, "")
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	var req CreateSpaceMemberInput
	if !helper.BindJSON(c, &req) {
		return
	}

	err = h.s.CreateMember(c.Request.Context(), userID, slug, req.Email, req.RoleID)
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(201, gin.H{
		"message": "Miembro agregado correctamente",
		"success": true,
	})
}

func (h *Handler) ResendInvitation(c *gin.Context) {
	_, userID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		jwtError(c, err)
		return
	}

	slug, err := utils.ValidateParamsSlug(c, "")
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	var req ResendInvitationInput
	if !helper.BindJSON(c, &req) {
		return
	}

	err = h.s.ResendInvitation(c.Request.Context(), userID, slug, req.Email)
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(200, gin.H{
		"message": "Invitación reenviada correctamente",
		"success": true,
	})
}

func (h *Handler) JoinMember(c *gin.Context) {
	_, userID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		jwtError(c, err)
		return
	}

	invitationID, err := utils.ValidateQueryParam(c, "invitation_id")
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	err = h.s.JoinMember(c.Request.Context(), userID, invitationID)
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(200, gin.H{
		"message": "Te has unido al espacio correctamente",
		"success": true,
	})
}

func (h *Handler) Update(c *gin.Context) {
	_, userID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		jwtError(c, err)
		return
	}

	spaceID, err := utils.ValidateParamsId(c, "")
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	var req UpdateSpaceInput
	if !helper.BindJSON(c, &req) {
		return
	}

	err = h.s.Update(c.Request.Context(), userID, spaceID, req.Name, req.Description, req.SpaceTypeID, req.Color)
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(200, gin.H{
		"message": "Espacio actualizado correctamente",
		"success": true,
	})
}

func (h *Handler) UpdateMemberRole(c *gin.Context) {
	_, userID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		jwtError(c, err)
		return
	}

	slug, err := utils.ValidateParamsSlug(c, "")
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	memberAuthID, err := utils.ValidateParamsId(c, "member_auth_id")
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	var req UpdateSpaceMemberRoleInput
	if !helper.BindJSON(c, &req) {
		return
	}

	err = h.s.UpdateMemberRole(c.Request.Context(), userID, slug, memberAuthID, req.RoleID)
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(200, gin.H{
		"message": "Rol del miembro actualizado correctamente",
		"success": true,
	})
}

func (h *Handler) TogleMemberStatus(c *gin.Context) {
	_, userID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		jwtError(c, err)
		return
	}

	slug, err := utils.ValidateParamsSlug(c, "")
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	memberAuthID, err := utils.ValidateParamsId(c, "member_auth_id")
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	var req TogleSpaceMemberStatusInput
	if !helper.BindJSON(c, &req) {
		return
	}

	err = h.s.TogleMemberStatus(c.Request.Context(), userID, slug, memberAuthID, req.StatusID)
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(200, gin.H{
		"message": "Estado del miembro actualizado correctamente",
		"success": true,
	})
}

func (h *Handler) Deactivate(c *gin.Context) {
	_, userID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		jwtError(c, err)
		return
	}

	spaceID, err := utils.ValidateParamsId(c, "")
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	err = h.s.Deactivate(c.Request.Context(), userID, spaceID)
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(200, gin.H{
		"message": "Espacio desactivado correctamente",
		"success": true,
	})
}

func (h *Handler) GetMyRole(c *gin.Context) {
	_, userID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		jwtError(c, err)
		return
	}

	slug, err := utils.ValidateParamsSlug(c, "")
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	result, err := h.s.GetMyRole(c.Request.Context(), userID, slug)
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(200, gin.H{
		"data":    result,
		"message": "Rol obtenido correctamente",
		"success": true,
	})
}

func (h *Handler) GetDashboard(c *gin.Context) {
	_, userID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		jwtError(c, err)
		return
	}

	slug, err := utils.ValidateParamsSlug(c, "id")
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	params, err := utils.ParseStateQuery(c)
	if err != nil {
		helper.RespondError(c, errorsx.BadRequest(err.Error()))
		return
	}

	result, err := h.s.GetDashboard(c.Request.Context(), userID, slug, params.Limit)
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(200, gin.H{
		"data":    result,
		"message": "Dashboard del espacio obtenido correctamente",
		"success": true,
	})
}
