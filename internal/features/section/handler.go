package section

import (
	"log"
	"speccly/internal/shared/errorsx"
	"speccly/internal/shared/helper"
	"speccly/internal/shared/utils"

	"github.com/gin-gonic/gin"
)

type CreateSectionInput struct {
	Name        string `json:"name" binding:"required"`
	Description string `json:"description" binding:"required"`
	StatusID    uint64 `json:"status_id" binding:"required"`
	Position    int    `json:"position" binding:"required"`
	Color       string `json:"color" binding:"required"`
}

type UpdateSectionInput struct {
	Name        *string `json:"name"`
	Description *string `json:"description"`
	Position    *int    `json:"position"`
	Color       *string `json:"color"`
}

type TogleSectionStatusInput struct {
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

func (h *Handler) GetAllStatuses(c *gin.Context) {
	_, userID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		jwtError(c, err)
		return
	}

	result, err := h.s.GetAllStatuses(c.Request.Context(), userID)
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(200, gin.H{
		"data":    result,
		"message": "Estados de secciones obtenidos correctamente",
		"success": true,
	})
}

func (h *Handler) GetAll(c *gin.Context) {
	_, userID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		jwtError(c, err)
		return
	}

	spaceSlug, err := utils.ValidateParamsSlug(c, "")
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	params, err := utils.ParseStateQuery(c)
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	result, err := h.s.GetAll(c.Request.Context(), userID, spaceSlug, params.State, params.Page, params.PageSize)
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(200, gin.H{
		"data":    result,
		"message": "Secciones obtenidas correctamente",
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
		"message": "Sección obtenida correctamente",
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
		"message": "Sección obtenida correctamente",
		"success": true,
	})
}

func (h *Handler) Create(c *gin.Context) {
	_, userID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		jwtError(c, err)
		return
	}

	spaceSlug, err := utils.ValidateParamsSlug(c, "")
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	var req CreateSectionInput
	if !helper.BindJSON(c, &req) {
		return
	}

	err = h.s.Create(c.Request.Context(), userID, spaceSlug, req.Name, req.Description, req.StatusID, req.Position, req.Color)
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(201, gin.H{
		"message": "Sección creada correctamente",
		"success": true,
	})
}

func (h *Handler) Update(c *gin.Context) {
	_, userID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		jwtError(c, err)
		return
	}

	sectionID, err := utils.ValidateParamsId(c, "")
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	var req UpdateSectionInput
	if !helper.BindJSON(c, &req) {
		return
	}

	err = h.s.Update(c.Request.Context(), userID, sectionID, req.Name, req.Description, req.Position, req.Color)
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(200, gin.H{
		"message": "Sección actualizada correctamente",
		"success": true,
	})
}

func (h *Handler) TogleStatus(c *gin.Context) {
	_, userID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		jwtError(c, err)
		return
	}

	sectionID, err := utils.ValidateParamsId(c, "")
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	var req TogleSectionStatusInput
	if !helper.BindJSON(c, &req) {
		return
	}

	err = h.s.TogleStatus(c.Request.Context(), userID, sectionID, req.StatusID)
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(200, gin.H{
		"message": "Estado de la sección actualizado correctamente",
		"success": true,
	})
}
