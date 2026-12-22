package tasks

import (
	"log"
	"speccly/internal/shared/errorsx"
	"speccly/internal/shared/helper"
	"speccly/internal/shared/utils"

	"github.com/gin-gonic/gin"
)

type CreateTaskInput struct {
	SectionID       *uint64  `json:"section_id"`
	ExecutionModeID uint64   `json:"execution_mode_id" binding:"required"`
	Title           string   `json:"title" binding:"required"`
	Description     string   `json:"description"`
	RequiresReview  *bool    `json:"requires_review"`
	PriorityID      *uint64  `json:"priority_id"`
	DueDate         *string  `json:"due_date"`
	Color           string   `json:"color"`
	AssigneeIDs     []uint64 `json:"assignee_ids" binding:"required,min=1"`
}

type UpdateTaskInput struct {
	Title          *string `json:"title"`
	Description    *string `json:"description"`
	SectionID      *uint64 `json:"section_id"`
	RequiresReview *bool   `json:"requires_review"`
	PriorityID     *uint64 `json:"priority_id"`
	DueDate        *string `json:"due_date"`
	Color          *string `json:"color"`
}

type AssigneesInput struct {
	AuthIDs []uint64 `json:"auth_ids" binding:"required,min=1"`
}

type UpdateSubmissionStatusInput struct {
	StatusID uint64 `json:"status_id" binding:"required"`
}

type UpdateSubmissionContentInput struct {
	Content string `json:"content"`
}

type CreateCommentInput struct {
	Content string `json:"content" binding:"required"`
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

func (h *Handler) GetAllExecutionModes(c *gin.Context) {
	_, userID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		jwtError(c, err)
		return
	}

	result, err := h.s.GetAllExecutionModes(c.Request.Context(), userID)
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(200, gin.H{
		"data":    result,
		"message": "Modos de ejecución obtenidos correctamente",
		"success": true,
	})
}

func (h *Handler) GetAllSubmissionStatus(c *gin.Context) {
	_, userID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		jwtError(c, err)
		return
	}

	result, err := h.s.GetAllSubmissionStatus(c.Request.Context(), userID)
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(200, gin.H{
		"data":    result,
		"message": "Estados de entrega obtenidos correctamente",
		"success": true,
	})
}

func (h *Handler) GetAllPriorities(c *gin.Context) {
	_, userID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		jwtError(c, err)
		return
	}

	result, err := h.s.GetAllPriorities(c.Request.Context(), userID)
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(200, gin.H{
		"data":    result,
		"message": "Prioridades obtenidas correctamente",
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
		helper.RespondError(c, errorsx.BadRequest(err.Error()))
		return
	}

	result, err := h.s.GetAll(c.Request.Context(), userID, spaceSlug, params.SectionID, params.AssigneeID, params.StatusID, params.PriorityID, params.Page, params.PageSize)
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(200, gin.H{
		"data":    result,
		"message": "Tareas obtenidas correctamente",
		"success": true,
	})
}

func (h *Handler) GetAllBySectionSlug(c *gin.Context) {
	_, userID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		jwtError(c, err)
		return
	}

	sectionSlug, err := utils.ValidateParamsSlug(c, "")
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	params, err := utils.ParseStateQuery(c)
	if err != nil {
		helper.RespondError(c, errorsx.BadRequest(err.Error()))
		return
	}

	result, err := h.s.GetAllBySectionSlug(c.Request.Context(), userID, sectionSlug, params.AssigneeID, params.StatusID, params.PriorityID, params.Page, params.PageSize)
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(200, gin.H{
		"data":    result,
		"message": "Tareas de la sección obtenidas correctamente",
		"success": true,
	})
}

func (h *Handler) GetCalendar(c *gin.Context) {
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
		helper.RespondError(c, errorsx.BadRequest(err.Error()))
		return
	}

	result, err := h.s.GetCalendar(c.Request.Context(), userID, spaceSlug, CalendarFilter{
		StartDate:  c.Query("start_date"),
		EndDate:    c.Query("end_date"),
		View:       c.DefaultQuery("view", "month"),
		SectionID:  params.SectionID,
		StatusID:   params.StatusID,
		AssigneeID: params.AssigneeID,
		PriorityID: params.PriorityID,
		Search:     params.Query,
	})
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(200, gin.H{
		"data":    result,
		"message": "Calendario obtenido correctamente",
		"success": true,
	})
}

func (h *Handler) GetByID(c *gin.Context) {
	_, userID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		jwtError(c, err)
		return
	}

	taskID, err := utils.ValidateParamsId(c, "")
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	result, err := h.s.GetByID(c.Request.Context(), userID, taskID)
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(200, gin.H{
		"data":    result,
		"message": "Tarea obtenida correctamente",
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

	var req CreateTaskInput
	if !helper.BindJSON(c, &req) {
		return
	}

	err = h.s.Create(c.Request.Context(), userID, spaceSlug, req.SectionID, req.ExecutionModeID, req.Title, req.Description, req.RequiresReview, req.PriorityID, req.DueDate, req.Color, req.AssigneeIDs)
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(201, gin.H{
		"message": "Tarea creada correctamente",
		"success": true,
	})
}

func (h *Handler) Update(c *gin.Context) {
	_, userID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		jwtError(c, err)
		return
	}

	taskID, err := utils.ValidateParamsId(c, "")
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	var req UpdateTaskInput
	if !helper.BindJSON(c, &req) {
		return
	}

	err = h.s.Update(c.Request.Context(), userID, taskID, req.Title, req.Description, req.SectionID, req.RequiresReview, req.PriorityID, req.DueDate, req.Color)
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(200, gin.H{
		"message": "Tarea actualizada correctamente",
		"success": true,
	})
}

func (h *Handler) AddAssignees(c *gin.Context) {
	_, userID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		jwtError(c, err)
		return
	}

	taskID, err := utils.ValidateParamsId(c, "")
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	var req AssigneesInput
	if !helper.BindJSON(c, &req) {
		return
	}

	if err := h.s.AddAssignees(c.Request.Context(), userID, taskID, req.AuthIDs); err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(200, gin.H{
		"message": "Asignados agregados correctamente",
		"success": true,
	})
}

func (h *Handler) RemoveAssignees(c *gin.Context) {
	_, userID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		jwtError(c, err)
		return
	}

	taskID, err := utils.ValidateParamsId(c, "")
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	var req AssigneesInput
	if !helper.BindJSON(c, &req) {
		return
	}

	if err := h.s.RemoveAssignees(c.Request.Context(), userID, taskID, req.AuthIDs); err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(200, gin.H{
		"message": "Asignados actualizados correctamente",
		"success": true,
	})
}

func (h *Handler) UpdateSubmissionStatus(c *gin.Context) {
	_, userID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		jwtError(c, err)
		return
	}

	submissionID, err := utils.ValidateParamsId(c, "submission_id")
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	var req UpdateSubmissionStatusInput
	if !helper.BindJSON(c, &req) {
		return
	}

	if err := h.s.UpdateSubmissionStatus(c.Request.Context(), userID, submissionID, req.StatusID); err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(200, gin.H{
		"message": "Estado de la entrega actualizado correctamente",
		"success": true,
	})
}

func (h *Handler) UpdateSubmissionContent(c *gin.Context) {
	_, userID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		jwtError(c, err)
		return
	}

	submissionID, err := utils.ValidateParamsId(c, "submission_id")
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	var req UpdateSubmissionContentInput
	if !helper.BindJSON(c, &req) {
		return
	}

	if err := h.s.UpdateSubmissionContent(c.Request.Context(), userID, submissionID, req.Content); err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(200, gin.H{
		"message": "Contenido de la entrega actualizado correctamente",
		"success": true,
	})
}

func (h *Handler) AddComment(c *gin.Context) {
	_, userID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		jwtError(c, err)
		return
	}

	submissionID, err := utils.ValidateParamsId(c, "submission_id")
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	var req CreateCommentInput
	if !helper.BindJSON(c, &req) {
		return
	}

	if err := h.s.AddComment(c.Request.Context(), userID, submissionID, req.Content); err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(201, gin.H{
		"message": "Comentario agregado correctamente",
		"success": true,
	})
}

func (h *Handler) GetComments(c *gin.Context) {
	_, userID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		jwtError(c, err)
		return
	}

	submissionID, err := utils.ValidateParamsId(c, "submission_id")
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	result, err := h.s.GetComments(c.Request.Context(), userID, submissionID)
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(200, gin.H{
		"data":    result,
		"message": "Comentarios obtenidos correctamente",
		"success": true,
	})
}

func (h *Handler) GetSubmissionEvents(c *gin.Context) {
	_, userID, err := utils.ExtractedParamsJwt(c)
	if err != nil {
		jwtError(c, err)
		return
	}

	submissionID, err := utils.ValidateParamsId(c, "submission_id")
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	result, err := h.s.GetSubmissionEvents(c.Request.Context(), userID, submissionID)
	if err != nil {
		helper.RespondError(c, err)
		return
	}

	c.JSON(200, gin.H{
		"data":    result,
		"message": "Historial de la entrega obtenido correctamente",
		"success": true,
	})
}
