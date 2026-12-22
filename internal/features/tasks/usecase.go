package tasks

import (
	"context"
	"encoding/json"
	"log"
	"math"
	"speccly/internal/features/section"
	"speccly/internal/features/space"
	"speccly/internal/models"
	"speccly/internal/shared/errorsx"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

const (
	cacheKeyExecutionModes     = "catalog:tasks:execution_modes"
	cacheKeySubmissionStatuses = "catalog:tasks:submission_statuses"
	cacheKeyTaskPriorities     = "catalog:tasks:priorities"
	catalogCacheTTL            = 24 * time.Hour
)

type UseCase struct {
	repo      Repository
	ucSpace   space.Service
	ucSection section.Service
	rd        *redis.Client
}

func NewUseCase(repo Repository, ucSpace space.Service, ucSection section.Service, rd *redis.Client) Service {
	return &UseCase{
		repo:      repo,
		ucSpace:   ucSpace,
		ucSection: ucSection,
		rd:        rd,
	}
}

func (uc *UseCase) isSpaceManager(ctx context.Context, authID uint64, spaceID uint64) (bool, error) {
	return uc.ucSpace.IsSpaceManager(ctx, authID, spaceID, ManagerRoles)
}

func (uc *UseCase) isAssignedToSubmission(ctx context.Context, sub *SubmissionSummary, authID uint64) (bool, error) {
	if sub.ExecutionModeID == ExecutionModeIndividual {
		return sub.AssigneeID != nil && *sub.AssigneeID == authID, nil
	}
	return uc.repo.IsSubmissionMember(ctx, sub.ID, authID)
}

func (uc *UseCase) GetAllExecutionModes(ctx context.Context, authID uint64) ([]models.ExecutionMode, error) {
	if authID == 0 {
		return nil, errorsx.BadRequest("Parámetros inválidos")
	}

	if uc.rd != nil {
		var cached []models.ExecutionMode
		if raw, err := uc.rd.Get(ctx, cacheKeyExecutionModes).Result(); err == nil && raw != "" {
			if err := json.Unmarshal([]byte(raw), &cached); err == nil && len(cached) > 0 {
				return cached, nil
			}
		}
	}

	modes, err := uc.repo.GetAllExecutionModes(ctx)
	if err != nil {
		return nil, err
	}

	if uc.rd != nil && len(modes) > 0 {
		go func(key string, data []models.ExecutionMode) {
			defer func() {
				if r := recover(); r != nil {
					log.Printf("Recovered in cache goroutine: %v", r)
				}
			}()

			ctxTimeout, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()

			if payload, err := json.Marshal(data); err == nil {
				uc.rd.Set(ctxTimeout, key, payload, catalogCacheTTL)
			}
		}(cacheKeyExecutionModes, modes)
	}

	return modes, nil
}

func (uc *UseCase) GetAllSubmissionStatus(ctx context.Context, authID uint64) ([]models.SubmissionStatus, error) {
	if authID == 0 {
		return nil, errorsx.BadRequest("Parámetros inválidos")
	}

	if uc.rd != nil {
		var cached []models.SubmissionStatus
		if raw, err := uc.rd.Get(ctx, cacheKeySubmissionStatuses).Result(); err == nil && raw != "" {
			if err := json.Unmarshal([]byte(raw), &cached); err == nil && len(cached) > 0 {
				return cached, nil
			}
		}
	}

	statuses, err := uc.repo.GetAllSubmissionStatus(ctx)
	if err != nil {
		return nil, err
	}

	if uc.rd != nil && len(statuses) > 0 {
		go func(key string, data []models.SubmissionStatus) {
			defer func() {
				if r := recover(); r != nil {
					log.Printf("Recovered in cache goroutine: %v", r)
				}
			}()

			ctxTimeout, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()

			if payload, err := json.Marshal(data); err == nil {
				uc.rd.Set(ctxTimeout, key, payload, catalogCacheTTL)
			}
		}(cacheKeySubmissionStatuses, statuses)
	}

	return statuses, nil
}

func (uc *UseCase) GetAllPriorities(ctx context.Context, authID uint64) ([]models.TaskPriority, error) {
	if authID == 0 {
		return nil, errorsx.BadRequest("Parámetros inválidos")
	}

	if uc.rd != nil {
		var cached []models.TaskPriority
		if raw, err := uc.rd.Get(ctx, cacheKeyTaskPriorities).Result(); err == nil && raw != "" {
			if err := json.Unmarshal([]byte(raw), &cached); err == nil && len(cached) > 0 {
				return cached, nil
			}
		}
	}

	priorities, err := uc.repo.GetAllPriorities(ctx)
	if err != nil {
		return nil, err
	}

	if uc.rd != nil && len(priorities) > 0 {
		go func(key string, data []models.TaskPriority) {
			defer func() {
				if r := recover(); r != nil {
					log.Printf("Recovered in cache goroutine: %v", r)
				}
			}()

			ctxTimeout, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()

			if payload, err := json.Marshal(data); err == nil {
				uc.rd.Set(ctxTimeout, key, payload, catalogCacheTTL)
			}
		}(cacheKeyTaskPriorities, priorities)
	}

	return priorities, nil
}

func (uc *UseCase) GetAll(ctx context.Context, authID uint64, spaceSlug string, sectionID uint64, memberAuthID uint64, statusID uint64, priorityID uint64, page int, pageSize int) (*Paginated, error) {
	spaceSlug = strings.TrimSpace(spaceSlug)
	if authID == 0 || spaceSlug == "" {
		return nil, errorsx.BadRequest("Parámetros inválidos")
	}
	if _, err := uuid.Parse(spaceSlug); err != nil {
		return nil, errorsx.BadRequest("El slug del espacio es inválido")
	}

	sp, err := uc.ucSpace.GetSummaryBySlug(ctx, authID, spaceSlug)
	if err != nil {
		return nil, err
	}
	if sp == nil {
		return nil, errorsx.NotFound("Espacio no encontrado")
	}

	manager, err := uc.isSpaceManager(ctx, authID, sp.ID)
	if err != nil {
		return nil, err
	}
	if !manager {
		return nil, errorsx.Forbidden("Solo los encargados pueden ver la vista general de tareas del espacio")
	}

	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}

	offset := (page - 1) * pageSize
	items, total, err := uc.repo.GetAll(ctx, sp.ID, offset, pageSize, sectionID, memberAuthID, statusID, priorityID)
	if err != nil {
		return nil, err
	}

	totalPages := int(math.Ceil(float64(total) / float64(pageSize)))
	if total > 0 && page > totalPages {
		return nil, errorsx.BadRequest("Página fuera de rango")
	}

	return &Paginated{
		Data: items,
		Paginate: models.Pagination{
			Page:       page,
			PageSize:   pageSize,
			Total:      total,
			TotalPages: totalPages,
		},
	}, nil
}

func (uc *UseCase) GetAllBySectionSlug(ctx context.Context, authID uint64, sectionSlug string, memberAuthID uint64, statusID uint64, priorityID uint64, page int, pageSize int) (*Paginated, error) {
	sectionSlug = strings.TrimSpace(sectionSlug)
	if authID == 0 || sectionSlug == "" {
		return nil, errorsx.BadRequest("Parámetros inválidos")
	}
	if _, err := uuid.Parse(sectionSlug); err != nil {
		return nil, errorsx.BadRequest("El slug de la sección es inválido")
	}

	sec, err := uc.ucSection.GetSummaryBySlug(ctx, authID, sectionSlug)
	if err != nil {
		return nil, err
	}
	if sec == nil {
		return nil, errorsx.NotFound("Sección no encontrada")
	}

	manager, err := uc.isSpaceManager(ctx, authID, sec.SpaceID)
	if err != nil {
		return nil, err
	}

	effectiveMemberFilter := memberAuthID
	if !manager {
		effectiveMemberFilter = 0
	}

	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}

	offset := (page - 1) * pageSize
	items, total, err := uc.repo.GetAllBySectionID(ctx, sec.ID, authID, manager, offset, pageSize, effectiveMemberFilter, statusID, priorityID)
	if err != nil {
		return nil, err
	}

	totalPages := int(math.Ceil(float64(total) / float64(pageSize)))
	if total > 0 && page > totalPages {
		return nil, errorsx.BadRequest("Página fuera de rango")
	}

	return &Paginated{
		Data: items,
		Paginate: models.Pagination{
			Page:       page,
			PageSize:   pageSize,
			Total:      total,
			TotalPages: totalPages,
		},
	}, nil
}

const maxCalendarRangeDays = 42

func (uc *UseCase) GetCalendar(ctx context.Context, authID uint64, spaceSlug string, filter CalendarFilter) (*CalendarResponse, error) {
	spaceSlug = strings.TrimSpace(spaceSlug)
	if authID == 0 || spaceSlug == "" {
		return nil, errorsx.BadRequest("Parámetros inválidos")
	}

	filter.StartDate = strings.TrimSpace(filter.StartDate)
	filter.EndDate = strings.TrimSpace(filter.EndDate)
	if filter.StartDate == "" || filter.EndDate == "" {
		return nil, errorsx.BadRequest("Los parámetros 'start_date' y 'end_date' son obligatorios (formato YYYY-MM-DD)")
	}

	startTime, err := time.Parse("2006-01-02", filter.StartDate)
	if err != nil {
		return nil, errorsx.BadRequest("El parámetro 'start_date' debe tener formato YYYY-MM-DD")
	}
	endTime, err := time.Parse("2006-01-02", filter.EndDate)
	if err != nil {
		return nil, errorsx.BadRequest("El parámetro 'end_date' debe tener formato YYYY-MM-DD")
	}
	if endTime.Before(startTime) {
		return nil, errorsx.BadRequest("'end_date' debe ser mayor o igual a 'start_date'")
	}
	if int(endTime.Sub(startTime).Hours()/24) > maxCalendarRangeDays {
		return nil, errorsx.BadRequest("El rango máximo permitido para el calendario es de 42 días")
	}

	filter.View = strings.ToLower(strings.TrimSpace(filter.View))
	if filter.View == "" {
		filter.View = "month"
	}
	switch filter.View {
	case "day", "week", "month":
	default:
		return nil, errorsx.BadRequest("El parámetro 'view' debe ser 'day', 'week' o 'month'")
	}

	if filter.StatusID > 0 && !isValidSubmissionStatus(filter.StatusID) {
		return nil, errorsx.BadRequest("El parámetro 'status_id' es inválido")
	}

	role, err := uc.ucSpace.GetMyRole(ctx, authID, spaceSlug)
	if err != nil {
		return nil, err
	}

	if !role.IsManager {
		filter.AssigneeID = 0
	}

	items, err := uc.repo.GetCalendar(ctx, role.SpaceID, authID, role.IsManager, filter)
	if err != nil {
		return nil, err
	}
	if items == nil {
		items = []CalendarItem{}
	}

	return &CalendarResponse{
		Range: CalendarRange{
			StartDate: filter.StartDate,
			EndDate:   filter.EndDate,
		},
		Total: len(items),
		Items: items,
	}, nil
}

func (uc *UseCase) GetByID(ctx context.Context, authID uint64, taskID uint64) (*TaskDetail, error) {
	if authID == 0 || taskID == 0 {
		return nil, errorsx.BadRequest("Parámetros inválidos")
	}

	task, err := uc.repo.GetTaskByID(ctx, authID, taskID)
	if err != nil {
		return nil, err
	}
	if task == nil {
		return nil, errorsx.NotFound("Tarea no encontrada")
	}

	// sp, err := uc.ucSpace.GetByID(ctx, authID, task.SpaceID)
	// if err != nil {
	// 	return nil, err
	// }
	// if sp == nil {
	// 	return nil, errorsx.Forbidden("No tienes acceso a este espacio")
	// }

	manager, err := uc.isSpaceManager(ctx, authID, task.SpaceID)
	if err != nil {
		return nil, err
	}

	subs, err := uc.repo.GetTaskSubmissions(ctx, task.ID, authID, manager)
	if err != nil {
		return nil, err
	}
	if !manager && len(subs) == 0 {
		return nil, errorsx.Forbidden("No tienes acceso a esta tarea")
	}

	return &TaskDetail{
		Task:        *task,
		Submissions: subs,
	}, nil
}

func (uc *UseCase) Create(ctx context.Context, authID uint64, spaceSlug string, sectionID *uint64, executionModeID uint64, title string, description string, requiresReview *bool, priorityID *uint64, dueDate *string, color string, assigneeIDs []uint64) error {
	spaceSlug = strings.TrimSpace(spaceSlug)
	if authID == 0 || spaceSlug == "" {
		return errorsx.BadRequest("Parámetros inválidos")
	}
	if _, err := uuid.Parse(spaceSlug); err != nil {
		return errorsx.BadRequest("El slug del espacio es inválido")
	}

	uniqueAssignees, err := deduplicateIDs(assigneeIDs)
	if err != nil {
		return err
	}

	sp, err := uc.ucSpace.GetSummaryBySlug(ctx, authID, spaceSlug)
	if err != nil {
		return err
	}
	if sp == nil {
		return errorsx.NotFound("Espacio no encontrado")
	}

	manager, err := uc.isSpaceManager(ctx, authID, sp.ID)
	if err != nil {
		return err
	}
	if !manager {
		return errorsx.Forbidden("Solo los encargados del espacio pueden crear y asignar tareas")
	}

	validMembers, err := uc.ucSpace.ValidateSpaceMembers(ctx, sp.ID, uniqueAssignees)
	if err != nil {
		return err
	}
	if !validMembers {
		return errorsx.BadRequest("Uno o más usuarios asignados no pertenecen a este espacio")
	}

	var validSectionID *uint64
	if sectionID != nil && *sectionID > 0 {
		belongs, err := uc.repo.SectionBelongsToSpace(ctx, *sectionID, sp.ID)
		if err != nil {
			return err
		}
		if !belongs {
			return errorsx.BadRequest("La sección indicada no pertenece a este espacio")
		}
		sid := *sectionID
		validSectionID = &sid
	}

	participantCount, err := uc.ucSpace.CountActiveParticipants(ctx, sp.ID)
	if err != nil {
		return err
	}

	task, err := newTask(sp.ID, authID, validSectionID, executionModeID, title, description, requiresReview, priorityID, dueDate, color, uniqueAssignees, participantCount)
	if err != nil {
		return err
	}

	return uc.repo.WithTransaction(func(txRepo Repository) error {
		if err := txRepo.CreateTask(ctx, task); err != nil {
			return err
		}

		if task.ExecutionModeID == ExecutionModeIndividual {
			for _, uid := range uniqueAssignees {
				assigneeID := uid
				sub := &models.TaskSubmission{
					TaskID:     task.ID,
					AssigneeID: &assigneeID,
					StatusID:   StatusPending,
				}
				if err := txRepo.CreateSubmission(ctx, sub); err != nil {
					return err
				}
			}
			return nil
		}

		sub := &models.TaskSubmission{
			TaskID:     task.ID,
			AssigneeID: nil,
			StatusID:   StatusPending,
		}
		if err := txRepo.CreateSubmission(ctx, sub); err != nil {
			return err
		}

		return txRepo.AddSubmissionMembers(ctx, sub.ID, uniqueAssignees)
	})
}

func (uc *UseCase) Update(ctx context.Context, authID uint64, taskID uint64, title *string, description *string, sectionID *uint64, requiresReview *bool, priorityID *uint64, dueDate *string, color *string) error {
	if authID == 0 || taskID == 0 {
		return errorsx.BadRequest("Parámetros inválidos")
	}

	task, err := uc.repo.GetSummaryTaskByID(ctx, authID, taskID)
	if err != nil {
		return err
	}
	if task == nil {
		return errorsx.NotFound("Tarea no encontrada")
	}

	manager, err := uc.isSpaceManager(ctx, authID, task.SpaceID)
	if err != nil {
		return err
	}
	if !manager {
		return errorsx.Forbidden("Solo los encargados pueden actualizar tareas")
	}

	if sectionID != nil && *sectionID > 0 {
		belongs, err := uc.repo.SectionBelongsToSpace(ctx, *sectionID, task.SpaceID)
		if err != nil {
			return err
		}
		if !belongs {
			return errorsx.BadRequest("La sección indicada no pertenece a este espacio")
		}
	}

	data, err := buildTaskUpdateData(title, description, sectionID, requiresReview, priorityID, dueDate, color)
	if err != nil {
		return err
	}

	return uc.repo.UpdateTask(ctx, taskID, data)
}

func (uc *UseCase) AddAssignees(ctx context.Context, authID uint64, taskID uint64, assigneeIDs []uint64) error {
	if authID == 0 || taskID == 0 {
		return errorsx.BadRequest("Parámetros inválidos")
	}

	uniqueIDs, err := deduplicateIDs(assigneeIDs)
	if err != nil {
		return err
	}

	task, err := uc.repo.GetSummaryTaskByID(ctx, authID, taskID)
	if err != nil {
		return err
	}
	if task == nil {
		return errorsx.NotFound("Tarea no encontrada")
	}

	manager, err := uc.isSpaceManager(ctx, authID, task.SpaceID)
	if err != nil {
		return err
	}
	if !manager {
		return errorsx.Forbidden("Solo los encargados pueden agregar asignados a una tarea")
	}

	validMembers, err := uc.ucSpace.ValidateSpaceMembers(ctx, task.SpaceID, uniqueIDs)
	if err != nil {
		return err
	}
	if !validMembers {
		return errorsx.BadRequest("Uno o más usuarios no pertenecen a este espacio")
	}

	return uc.repo.WithTransaction(func(txRepo Repository) error {
		if task.ExecutionModeID == ExecutionModeIndividual {
			for _, uid := range uniqueIDs {
				existing, err := txRepo.GetSubmissionByTaskAndAssignee(ctx, task.ID, uid)
				if err != nil {
					return err
				}
				if existing != nil {
					if existing.StatusID == StatusCancelled {
						if err := txRepo.UpdateSubmissionStatus(ctx, existing.ID, StatusPending, nil, nil); err != nil {
							return err
						}
						if err := txRepo.CreateSubmissionEvent(ctx, &models.SubmissionEvent{
							SubmissionID: existing.ID,
							ActorID:      authID,
							FromStatusID: StatusCancelled,
							ToStatusID:   StatusPending,
						}); err != nil {
							return err
						}
					}
					continue
				}

				assigneeID := uid
				sub := &models.TaskSubmission{
					TaskID:     task.ID,
					AssigneeID: &assigneeID,
					StatusID:   StatusPending,
				}
				if err := txRepo.CreateSubmission(ctx, sub); err != nil {
					return err
				}
			}
			return nil
		}

		subID, err := txRepo.GetCollaborativeSubmissionByTaskID(ctx, task.ID)
		if err != nil {
			return err
		}
		if subID == 0 {
			sub := &models.TaskSubmission{
				TaskID:     task.ID,
				AssigneeID: nil,
				StatusID:   StatusPending,
			}
			if err := txRepo.CreateSubmission(ctx, sub); err != nil {
				return err
			}
			subID = sub.ID
		}

		return txRepo.AddSubmissionMembers(ctx, subID, uniqueIDs)
	})
}

func (uc *UseCase) RemoveAssignees(ctx context.Context, authID uint64, taskID uint64, assigneeIDs []uint64) error {
	if authID == 0 || taskID == 0 {
		return errorsx.BadRequest("Parámetros inválidos")
	}

	uniqueIDs, err := deduplicateIDs(assigneeIDs)
	if err != nil {
		return err
	}

	task, err := uc.repo.GetSummaryTaskByID(ctx, authID, taskID)
	if err != nil {
		return err
	}
	if task == nil {
		return errorsx.NotFound("Tarea no encontrada")
	}

	manager, err := uc.isSpaceManager(ctx, authID, task.SpaceID)
	if err != nil {
		return err
	}
	if !manager {
		return errorsx.Forbidden("Solo los encargados pueden eliminar o cancelar asignados de una tarea")
	}

	return uc.repo.WithTransaction(func(txRepo Repository) error {
		if task.ExecutionModeID == ExecutionModeIndividual {
			return txRepo.CancelIndividualSubmissions(ctx, task.ID, uniqueIDs)
		}

		subID, err := txRepo.GetCollaborativeSubmissionByTaskID(ctx, task.ID)
		if err != nil {
			return err
		}
		if subID == 0 {
			return errorsx.NotFound("No existe entrega colaborativa para esta tarea")
		}

		return txRepo.RemoveSubmissionMembers(ctx, subID, uniqueIDs)
	})
}

func (uc *UseCase) UpdateSubmissionStatus(ctx context.Context, authID uint64, submissionID uint64, statusID uint64) error {
	if authID == 0 || submissionID == 0 || !isValidSubmissionStatus(statusID) {
		return errorsx.BadRequest("Parámetros o estado inválido")
	}

	sub, err := uc.repo.GetSubmissionWithTask(ctx, submissionID)
	if err != nil {
		return err
	}
	if sub == nil {
		return errorsx.NotFound("Entrega no encontrada")
	}

	manager, err := uc.isSpaceManager(ctx, authID, sub.SpaceID)
	if err != nil {
		return err
	}

	assigned, err := uc.isAssignedToSubmission(ctx, sub, authID)
	if err != nil {
		return err
	}

	if !manager && !assigned {
		return errorsx.Forbidden("No tienes permiso para modificar el estado de esta entrega")
	}

	if sub.StatusID == StatusCancelled && !manager {
		return errorsx.Forbidden("Esta entrega está cancelada; solo un encargado puede reactivarla")
	}

	if !manager {
		if sub.RequiresReview {
			if !isAllowedReviewAssigneeStatus(statusID) {
				return errorsx.Forbidden("Solo los encargados pueden mover la entrega a este estado")
			}
		} else {
			if !isAllowedPersonalAssigneeStatus(statusID) {
				return errorsx.Forbidden("Estado no permitido para una tarea sin revisión")
			}
		}
	}

	now := time.Now()
	var submittedAt *time.Time
	var reviewedAt *time.Time

	if statusID == StatusDesignReview || statusID == StatusCodeReview || (statusID == StatusDone && !sub.RequiresReview) {
		submittedAt = &now
	}
	if manager && (statusID == StatusReadyForDev || statusID == StatusChangesRequested || statusID == StatusDone) {
		reviewedAt = &now
	}

	return uc.repo.WithTransaction(func(txRepo Repository) error {
		if err := txRepo.UpdateSubmissionStatus(ctx, sub.ID, statusID, submittedAt, reviewedAt); err != nil {
			return err
		}
		if sub.StatusID != statusID {
			return txRepo.CreateSubmissionEvent(ctx, &models.SubmissionEvent{
				SubmissionID: sub.ID,
				ActorID:      authID,
				FromStatusID: sub.StatusID,
				ToStatusID:   statusID,
			})
		}
		return nil
	})
}

func (uc *UseCase) GetSubmissionEvents(ctx context.Context, authID uint64, submissionID uint64) ([]SubmissionEventItem, error) {
	if authID == 0 || submissionID == 0 {
		return nil, errorsx.BadRequest("Parámetros inválidos")
	}

	sub, err := uc.repo.GetSubmissionWithTask(ctx, submissionID)
	if err != nil {
		return nil, err
	}
	if sub == nil {
		return nil, errorsx.NotFound("Entrega no encontrada")
	}

	manager, err := uc.isSpaceManager(ctx, authID, sub.SpaceID)
	if err != nil {
		return nil, err
	}

	assigned, err := uc.isAssignedToSubmission(ctx, sub, authID)
	if err != nil {
		return nil, err
	}

	if !manager && !assigned {
		return nil, errorsx.Forbidden("No tienes permiso para ver el historial de esta entrega")
	}

	return uc.repo.GetSubmissionEvents(ctx, sub.ID)
}

func (uc *UseCase) UpdateSubmissionContent(ctx context.Context, authID uint64, submissionID uint64, content string) error {
	if authID == 0 || submissionID == 0 {
		return errorsx.BadRequest("Parámetros inválidos")
	}

	sub, err := uc.repo.GetSubmissionWithTask(ctx, submissionID)
	if err != nil {
		return err
	}
	if sub == nil {
		return errorsx.NotFound("Entrega no encontrada")
	}

	manager, err := uc.isSpaceManager(ctx, authID, sub.SpaceID)
	if err != nil {
		return err
	}

	assigned, err := uc.isAssignedToSubmission(ctx, sub, authID)
	if err != nil {
		return err
	}

	if !manager && !assigned {
		return errorsx.Forbidden("No tienes permiso para editar el contenido de esta entrega")
	}

	if sub.StatusID == StatusCancelled {
		return errorsx.Forbidden("No se puede editar una entrega cancelada; un encargado debe reactivarla primero")
	}

	return uc.repo.UpdateSubmissionContent(ctx, sub.ID, content)
}

func (uc *UseCase) AddComment(ctx context.Context, authID uint64, submissionID uint64, content string) error {
	content = strings.TrimSpace(content)
	if authID == 0 || submissionID == 0 || content == "" {
		return errorsx.BadRequest("El contenido del comentario es obligatorio")
	}

	sub, err := uc.repo.GetSubmissionWithTask(ctx, submissionID)
	if err != nil {
		return err
	}
	if sub == nil {
		return errorsx.NotFound("Entrega no encontrada")
	}

	manager, err := uc.isSpaceManager(ctx, authID, sub.SpaceID)
	if err != nil {
		return err
	}
	if !manager {
		return errorsx.Forbidden("Solo los encargados pueden agregar comentarios a las entregas")
	}

	comment := &models.SubmissionComment{
		SubmissionID: sub.ID,
		AuthorID:     authID,
		Content:      content,
	}

	return uc.repo.CreateComment(ctx, comment)
}

func (uc *UseCase) GetComments(ctx context.Context, authID uint64, submissionID uint64) ([]CommentItem, error) {
	if authID == 0 || submissionID == 0 {
		return nil, errorsx.BadRequest("Parámetros inválidos")
	}

	sub, err := uc.repo.GetSubmissionWithTask(ctx, submissionID)
	if err != nil {
		return nil, err
	}
	if sub == nil {
		return nil, errorsx.NotFound("Entrega no encontrada")
	}

	manager, err := uc.isSpaceManager(ctx, authID, sub.SpaceID)
	if err != nil {
		return nil, err
	}

	assigned, err := uc.isAssignedToSubmission(ctx, sub, authID)
	if err != nil {
		return nil, err
	}

	if !manager && !assigned {
		return nil, errorsx.Forbidden("No tienes permiso para ver los comentarios de esta entrega")
	}

	return uc.repo.GetCommentsBySubmissionID(ctx, sub.ID)
}
