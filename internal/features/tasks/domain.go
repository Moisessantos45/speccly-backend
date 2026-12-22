package tasks

import (
	"context"
	"speccly/internal/models"
	"speccly/internal/shared/errorsx"
	"speccly/internal/shared/utils"
	"strings"
	"time"
)

const (
	ExecutionModeIndividual    uint64 = 1
	ExecutionModeCollaborative uint64 = 2

	StatusPending          uint64 = 1
	StatusInDesign         uint64 = 2
	StatusDesignReview     uint64 = 3
	StatusReadyForDev      uint64 = 4
	StatusInProgress       uint64 = 5
	StatusCodeReview       uint64 = 6
	StatusChangesRequested uint64 = 7
	StatusDone             uint64 = 8
	StatusCancelled        uint64 = 9

	RoleTechLead  uint64 = 1
	RoleDeveloper uint64 = 2
	RoleMember    uint64 = 3

	PriorityLow    uint64 = 1
	PriorityMedium uint64 = 2
	PriorityHigh   uint64 = 3
	PriorityUrgent uint64 = 4
)

var ManagerRoles = []uint64{RoleTechLead, RoleDeveloper}

type Item struct {
	ID                uint64  `json:"id"`
	SectionSlug       string  `json:"section_slug"`
	SubmissionID      uint64  `json:"submission_id"`
	ExecutionModeName string  `json:"execution_mode_name"`
	AssigneeID        *uint64 `json:"assignee_id"`
	StatusID          uint64  `json:"status_id"`
	StatusName        string  `json:"status_name"`
	Title             string  `json:"title"`
	Description       string  `json:"description"`
	PriorityID        uint64  `json:"priority_id"`
	PriorityName      string  `json:"priority_name"`
	AssigneeName      string  `json:"assignee_name"`
	DueDate           *string `json:"due_date"`
}

type Summary struct {
	ID              uint64 `json:"id"`
	SpaceID         uint64 `json:"space_id"`
	ExecutionModeID uint64 `json:"execution_mode_id"`
}

type Paginated struct {
	Data     []Item            `json:"data"`
	Paginate models.Pagination `json:"paginate"`
}

type SubmissionDetail struct {
	ID           uint64     `json:"id"`
	TaskID       uint64     `json:"task_id"`
	AssigneeID   *uint64    `json:"assignee_id"`
	StatusID     uint64     `json:"status_id"`
	Content      string     `json:"content"`
	SubmittedAt  *time.Time `json:"submitted_at"`
	ReviewedAt   *time.Time `json:"reviewed_at"`
	MemberIDsRaw []byte     `json:"-" gorm:"column:member_ids_raw"`
	MemberIDs    []uint64   `json:"member_ids,omitempty" gorm:"-"`
}

type SubmissionSummary struct {
	ID              uint64  `json:"id"`
	SpaceID         uint64  `json:"space_id"`
	ExecutionModeID uint64  `json:"execution_mode_id"`
	AssigneeID      *uint64 `json:"assignee_id"`
	StatusID        uint64  `json:"status_id"`
	RequiresReview  bool    `json:"requires_review"`
}

type SubmissionStatusSummary struct {
	ID       uint64 `json:"id"`
	StatusID uint64 `json:"status_id"`
}

type TaskDetail struct {
	models.Task
	Submissions []SubmissionDetail `json:"submissions"`
}

type CommentItem struct {
	ID           uint64    `json:"id"`
	SubmissionID uint64    `json:"submission_id"`
	AuthorID     uint64    `json:"author_id"`
	AuthorName   string    `json:"author_name"`
	Content      string    `json:"content"`
	CreatedAt    time.Time `json:"created_at"`
}

type SubmissionEventItem struct {
	ID             uint64    `json:"id"`
	SubmissionID   uint64    `json:"submission_id"`
	ActorID        uint64    `json:"actor_id"`
	ActorName      string    `json:"actor_name"`
	FromStatusID   uint64    `json:"from_status_id"`
	FromStatusName string    `json:"from_status_name"`
	ToStatusID     uint64    `json:"to_status_id"`
	ToStatusName   string    `json:"to_status_name"`
	CreatedAt      time.Time `json:"created_at"`
}

type CalendarRange struct {
	StartDate string `json:"start_date"`
	EndDate   string `json:"end_date"`
}

type CalendarMember struct {
	AuthID uint64 `json:"auth_id"`
	Name   string `json:"name"`
}

type CalendarItem struct {
	ID              uint64           `json:"id"`
	SubmissionID    uint64           `json:"submission_id"`
	SectionID       *uint64          `json:"section_id"`
	SectionSlug     string           `json:"section_slug"`
	SectionName     string           `json:"section_name"`
	ExecutionModeID uint64           `json:"execution_mode_id"`
	StatusID        uint64           `json:"status_id"`
	Title           string           `json:"title"`
	PriorityID      uint64           `json:"priority_id"`
	PriorityName    string           `json:"priority_name"`
	Color           string           `json:"color"`
	DueDate         string           `json:"due_date"`
	AssigneeID      *uint64          `json:"assignee_id"`
	AssigneeName    *string          `json:"assignee_name"`
	MembersRaw      []byte           `json:"-" gorm:"column:members_raw"`
	Members         []CalendarMember `json:"members" gorm:"-"`
}

type CalendarResponse struct {
	Range CalendarRange  `json:"range"`
	Total int            `json:"total"`
	Items []CalendarItem `json:"items"`
}

type CalendarFilter struct {
	StartDate  string
	EndDate    string
	View       string
	SectionID  uint64
	StatusID   uint64
	AssigneeID uint64
	PriorityID uint64
	Search     string
}

type Repository interface {
	WithTransaction(fn func(repo Repository) error) error
	GetAllExecutionModes(ctx context.Context) ([]models.ExecutionMode, error)
	GetAllSubmissionStatus(ctx context.Context) ([]models.SubmissionStatus, error)
	GetAllPriorities(ctx context.Context) ([]models.TaskPriority, error)
	GetAll(ctx context.Context, spaceID uint64, offset int, limit int, sectionID uint64, memberAuthID uint64, statusID uint64, priorityID uint64) ([]Item, int64, error)
	GetAllBySectionID(ctx context.Context, sectionID uint64, authID uint64, isManager bool, offset int, limit int, memberAuthID uint64, statusID uint64, priorityID uint64) ([]Item, int64, error)
	GetCalendar(ctx context.Context, spaceID uint64, authID uint64, isManager bool, filter CalendarFilter) ([]CalendarItem, error)

	GetTaskByID(ctx context.Context, authID uint64, taskID uint64) (*models.Task, error)
	GetSummaryTaskByID(ctx context.Context, authID uint64, taskID uint64) (*Summary, error)
	SectionBelongsToSpace(ctx context.Context, sectionID uint64, spaceID uint64) (bool, error)
	CreateTask(ctx context.Context, task *models.Task) error
	UpdateTask(ctx context.Context, taskID uint64, data map[string]any) error

	CreateSubmission(ctx context.Context, sub *models.TaskSubmission) error
	GetTaskSubmissions(ctx context.Context, taskID uint64, authID uint64, isManager bool) ([]SubmissionDetail, error)
	GetSubmissionByTaskAndAssignee(ctx context.Context, taskID uint64, assigneeID uint64) (*SubmissionStatusSummary, error)
	GetCollaborativeSubmissionByTaskID(ctx context.Context, taskID uint64) (uint64, error)
	GetSubmissionWithTask(ctx context.Context, submissionID uint64) (*SubmissionSummary, error)
	UpdateSubmissionStatus(ctx context.Context, submissionID uint64, statusID uint64, submittedAt *time.Time, reviewedAt *time.Time) error
	UpdateSubmissionContent(ctx context.Context, submissionID uint64, content string) error
	CancelIndividualSubmissions(ctx context.Context, taskID uint64, assigneeIDs []uint64) error

	AddSubmissionMembers(ctx context.Context, submissionID uint64, authIDs []uint64) error
	RemoveSubmissionMembers(ctx context.Context, submissionID uint64, authIDs []uint64) error
	IsSubmissionMember(ctx context.Context, submissionID uint64, authID uint64) (bool, error)

	CreateComment(ctx context.Context, comment *models.SubmissionComment) error
	GetCommentsBySubmissionID(ctx context.Context, submissionID uint64) ([]CommentItem, error)

	CreateSubmissionEvent(ctx context.Context, event *models.SubmissionEvent) error
	GetSubmissionEvents(ctx context.Context, submissionID uint64) ([]SubmissionEventItem, error)
}

type Service interface {
	GetAllExecutionModes(ctx context.Context, authID uint64) ([]models.ExecutionMode, error)
	GetAllSubmissionStatus(ctx context.Context, authID uint64) ([]models.SubmissionStatus, error)
	GetAllPriorities(ctx context.Context, authID uint64) ([]models.TaskPriority, error)
	GetAll(ctx context.Context, authID uint64, spaceSlug string, sectionID uint64, memberAuthID uint64, statusID uint64, priorityID uint64, page int, pageSize int) (*Paginated, error)
	GetAllBySectionSlug(ctx context.Context, authID uint64, sectionSlug string, memberAuthID uint64, statusID uint64, priorityID uint64, page int, pageSize int) (*Paginated, error)
	GetCalendar(ctx context.Context, authID uint64, spaceSlug string, filter CalendarFilter) (*CalendarResponse, error)
	GetByID(ctx context.Context, authID uint64, taskID uint64) (*TaskDetail, error)

	Create(ctx context.Context, authID uint64, spaceSlug string, sectionID *uint64, executionModeID uint64, title string, description string, requiresReview *bool, priorityID *uint64, dueDate *string, color string, assigneeIDs []uint64) error
	Update(ctx context.Context, authID uint64, taskID uint64, title *string, description *string, sectionID *uint64, requiresReview *bool, priorityID *uint64, dueDate *string, color *string) error

	AddAssignees(ctx context.Context, authID uint64, taskID uint64, assigneeIDs []uint64) error
	RemoveAssignees(ctx context.Context, authID uint64, taskID uint64, assigneeIDs []uint64) error

	UpdateSubmissionStatus(ctx context.Context, authID uint64, submissionID uint64, statusID uint64) error
	UpdateSubmissionContent(ctx context.Context, authID uint64, submissionID uint64, content string) error
	GetSubmissionEvents(ctx context.Context, authID uint64, submissionID uint64) ([]SubmissionEventItem, error)

	AddComment(ctx context.Context, authID uint64, submissionID uint64, content string) error
	GetComments(ctx context.Context, authID uint64, submissionID uint64) ([]CommentItem, error)
}

func deduplicateIDs(ids []uint64) ([]uint64, error) {
	if len(ids) == 0 {
		return nil, errorsx.BadRequest("Debes proporcionar al menos un usuario")
	}
	seen := make(map[uint64]struct{}, len(ids))
	out := make([]uint64, 0, len(ids))
	for _, id := range ids {
		if id == 0 {
			return nil, errorsx.BadRequest("ID de usuario inválido en la lista")
		}
		if _, ok := seen[id]; !ok {
			seen[id] = struct{}{}
			out = append(out, id)
		}
	}
	return out, nil
}

func isValidSubmissionStatus(statusID uint64) bool {
	return statusID >= StatusPending && statusID <= StatusCancelled
}

func isAllowedReviewAssigneeStatus(statusID uint64) bool {
	switch statusID {
	case StatusInDesign, StatusDesignReview, StatusInProgress, StatusCodeReview:
		return true
	default:
		return false
	}
}

func isAllowedPersonalAssigneeStatus(statusID uint64) bool {
	switch statusID {
	case StatusPending, StatusInProgress, StatusDone, StatusCancelled:
		return true
	default:
		return false
	}
}

func resolvePriorityID(priorityID *uint64, allowDefault bool) (uint64, error) {
	if priorityID == nil || *priorityID == 0 {
		if allowDefault {
			return PriorityMedium, nil
		}
		return 0, errorsx.BadRequest("Prioridad inválida")
	}
	return *priorityID, nil
}

func validateDueDate(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	parsed, err := time.Parse("2006-01-02", trimmed)
	if err != nil {
		return "", errorsx.BadRequest("La fecha límite debe tener formato YYYY-MM-DD")
	}

	today := utils.AppTodayUTC()
	if !parsed.After(today) {
		return "", errorsx.BadRequest("La fecha límite debe ser posterior al día de hoy")
	}

	return trimmed, nil
}

func newTask(spaceID uint64, authID uint64, sectionID *uint64, executionModeID uint64, title string, description string, requiresReview *bool, priorityID *uint64, dueDate *string, color string, assigneeIDs []uint64, participantCount int64) (*models.Task, error) {
	if spaceID == 0 || authID == 0 {
		return nil, errorsx.BadRequest("Parámetros inválidos")
	}

	title = strings.TrimSpace(title)
	if title == "" {
		return nil, errorsx.BadRequest("El título de la tarea es obligatorio")
	}

	if executionModeID != ExecutionModeIndividual && executionModeID != ExecutionModeCollaborative {
		return nil, errorsx.BadRequest("Modo de ejecución inválido (1 = INDIVIDUAL, 2 = COLLABORATIVE)")
	}

	validPriorityID, err := resolvePriorityID(priorityID, true)
	if err != nil {
		return nil, err
	}

	review := true
	if requiresReview != nil {
		review = *requiresReview
	}
	if (len(assigneeIDs) == 1 && assigneeIDs[0] == authID) || participantCount <= 1 {
		review = false
	}

	color = strings.TrimSpace(color)
	if color == "" {
		color = "esmeralda"
	}

	var cleanDueDate *string
	if dueDate != nil {
		if trimmed := strings.TrimSpace(*dueDate); trimmed != "" {
			validDate, err := validateDueDate(trimmed)
			if err != nil {
				return nil, err
			}
			cleanDueDate = &validDate
		}
	}

	return &models.Task{
		SpaceID:         spaceID,
		SectionID:       sectionID,
		CreatedBy:       authID,
		ExecutionModeID: executionModeID,
		Title:           title,
		Description:     strings.TrimSpace(description),
		RequiresReview:  review,
		PriorityID:      validPriorityID,
		DueDate:         cleanDueDate,
		Color:           color,
	}, nil
}

func buildTaskUpdateData(title *string, description *string, sectionID *uint64, requiresReview *bool, priorityID *uint64, dueDate *string, color *string) (map[string]any, error) {
	data := make(map[string]any)

	if title != nil && strings.TrimSpace(*title) != "" {
		data["title"] = strings.TrimSpace(*title)
	}
	if description != nil {
		data["description"] = strings.TrimSpace(*description)
	}
	if sectionID != nil {
		if *sectionID == 0 {
			data["section_id"] = nil
		} else {
			data["section_id"] = *sectionID
		}
	}
	if requiresReview != nil {
		data["requires_review"] = *requiresReview
	}
	if priorityID != nil {
		validPriorityID, err := resolvePriorityID(priorityID, false)
		if err != nil {
			return nil, err
		}
		data["priority_id"] = validPriorityID
	}
	if dueDate != nil {
		trimmed := strings.TrimSpace(*dueDate)
		if trimmed == "" {
			data["due_date"] = nil
		} else {
			validDate, err := validateDueDate(trimmed)
			if err != nil {
				return nil, err
			}
			data["due_date"] = validDate
		}
	}
	if color != nil && strings.TrimSpace(*color) != "" {
		data["color"] = strings.TrimSpace(*color)
	}

	if len(data) == 0 {
		return nil, errorsx.BadRequest("No se proporcionaron campos para actualizar")
	}

	return data, nil
}
