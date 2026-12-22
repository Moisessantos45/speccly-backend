package space

import (
	"context"
	"speccly/internal/models"
	"speccly/internal/shared/errorsx"
	"strings"
	"time"

	"github.com/lib/pq"
)

type Item struct {
	ID            uint64         `json:"id"`
	Slug          string         `json:"slug"`
	SpaceTypeID   uint64         `json:"space_type_id"`
	Name          string         `json:"name"`
	Description   string         `json:"description"`
	Color         string         `json:"color"`
	OwnerName     string         `json:"owner_name"`
	TotalSections int            `json:"total_sections"`
	TotalMembers  int            `json:"total_members"`
	TotalTasks    int            `json:"total_tasks"`
	MembersNames  pq.StringArray `json:"members_names" gorm:"type:text[]"`
}

type ItemMember struct {
	ID       uint64    `json:"id"`
	AuthID   uint64    `json:"auth_id"`
	Name     string    `json:"name"`
	Email    string    `json:"email"`
	RoleID   uint64    `json:"role_id"`
	RoleName string    `json:"role_name"`
	StatusID uint64    `json:"status_id"`
	JoinedAt time.Time `json:"joined_at"`
}

type SpaceInvitationPayload struct {
	InvitationID string `json:"invitation_id"`
	SpaceID      uint64 `json:"space_id"`
	SpaceName    string `json:"space_name"`
	AuthID       uint64 `json:"auth_id"`
	InvitedBy    uint64 `json:"invited_by"`
	Email        string `json:"email"`
}

type Summary struct {
	ID        uint64 `json:"id"`
	CreatedBy uint64 `json:"created_by"`
	Name      string `json:"name"`
}

type Paginated struct {
	Data     []Item            `json:"data"`
	Paginate models.Pagination `json:"paginate"`
}

type PaginatedMembers struct {
	Data     []ItemMember      `json:"data"`
	Paginate models.Pagination `json:"paginate"`
}

type MySpaceRole struct {
	SpaceID   uint64  `json:"space_id"`
	IsOwner   bool    `json:"is_owner"`
	IsManager bool    `json:"is_manager"`
	RoleID    *uint64 `json:"role_id"`
	RoleName  string  `json:"role_name"`
}

type DashboardStats struct {
	TotalTasks    int64 `json:"total_tasks"`
	InProgress    int64 `json:"in_progress"`
	PendingReview int64 `json:"pending_review"`
	Done          int64 `json:"done"`
}

type DashboardReviewItem struct {
	ID           uint64  `json:"id"`
	SubmissionID uint64  `json:"submission_id"`
	Title        string  `json:"title"`
	SectionID    *uint64 `json:"section_id"`
	SectionSlug  string  `json:"section_slug"`
	SectionName  string  `json:"section_name"`
	StatusID     uint64  `json:"status_id"`
	PriorityID   uint64  `json:"priority_id"`
	PriorityName string  `json:"priority_name"`
	AssigneeID   *uint64 `json:"assignee_id"`
	AssigneeName string  `json:"assignee_name"`
	DueDate      *string `json:"due_date"`
	Color        string  `json:"color"`
}

type DashboardReviewQueue struct {
	Total int64                 `json:"total"`
	Items []DashboardReviewItem `json:"items"`
}

type DashboardSectionItem struct {
	ID         uint64 `json:"id"`
	Slug       string `json:"slug"`
	Name       string `json:"name"`
	Color      string `json:"color"`
	Progress   int    `json:"progress"`
	TotalTasks int    `json:"total_tasks"`
}

type DashboardSections struct {
	Total int64                  `json:"total"`
	Items []DashboardSectionItem `json:"items"`
}

type DashboardUpcomingTask struct {
	ID           uint64  `json:"id"`
	SubmissionID uint64  `json:"submission_id"`
	Title        string  `json:"title"`
	SectionID    *uint64 `json:"section_id"`
	SectionSlug  string  `json:"section_slug"`
	SectionName  string  `json:"section_name"`
	StatusID     uint64  `json:"status_id"`
	PriorityID   uint64  `json:"priority_id"`
	PriorityName string  `json:"priority_name"`
	DueDate      string  `json:"due_date"`
	Color        string  `json:"color"`
}

type DashboardTeamMember struct {
	AuthID   uint64 `json:"auth_id"`
	Name     string `json:"name"`
	Email    string `json:"email"`
	RoleID   uint64 `json:"role_id"`
	RoleName string `json:"role_name"`
}

type DashboardTeam struct {
	Total   int64                 `json:"total"`
	Members []DashboardTeamMember `json:"members"`
}

type SpaceDashboard struct {
	Stats         DashboardStats          `json:"stats"`
	ReviewQueue   DashboardReviewQueue    `json:"review_queue"`
	Sections      DashboardSections       `json:"sections"`
	UpcomingTasks []DashboardUpcomingTask `json:"upcoming_tasks"`
	Team          DashboardTeam           `json:"team"`
}

type Repository interface {
	WithTransaction(fn func(repo Repository) error) error
	GetAllRoles(ctx context.Context) ([]models.Role, error)
	GetAllSpaceTypes(ctx context.Context) ([]models.SpaceType, error)
	GetAllStatusMembers(ctx context.Context) ([]models.SpaceMemberStatus, error)
	GetAll(ctx context.Context, authID uint64, offset int, limit int) ([]Item, int64, error)
	GetAllMembers(ctx context.Context, authID uint64, slug string, offset int, limit int, statusID uint64) ([]ItemMember, int64, error)
	GetByID(ctx context.Context, authID uint64, spaceID uint64) (*models.Space, error)
	GetBySlug(ctx context.Context, authID uint64, slug string) (*models.Space, error)
	GetSummaryBySlug(ctx context.Context, authID uint64, slug string) (*Summary, error)
	GetDashboard(ctx context.Context, spaceID uint64, authID uint64, isManager bool, limit int) (*SpaceDashboard, error)
	isOwner(ctx context.Context, authID uint64, spaceID uint64) (bool, error)
	IsMember(ctx context.Context, authID uint64, spaceID uint64) (bool, error)
	IsMemberWithRoles(ctx context.Context, authID uint64, spaceID uint64, roleIDs []uint64) (bool, error)
	GetMemberRole(ctx context.Context, authID uint64, spaceID uint64) (*MySpaceRole, error)
	CountActiveParticipants(ctx context.Context, spaceID uint64) (int64, error)
	ValidateSpaceMembers(ctx context.Context, spaceID uint64, authIDs []uint64) (bool, error)
	IsMemberByEmail(ctx context.Context, authID uint64, spaceID uint64, email string) (bool, error)
	IsStatusMember(ctx context.Context, authID uint64, spaceID uint64) (uint64, error)

	Create(ctx context.Context, space *models.Space) error
	CreateMember(ctx context.Context, member *models.SpaceMember) error
	Update(ctx context.Context, authID uint64, spaceID uint64, data map[string]any) error
	UpdateMemberRole(ctx context.Context, authID uint64, spaceID uint64, roleID uint64) error
	Deactivate(ctx context.Context, authID uint64, spaceID uint64) error
	TogleMemberStatus(ctx context.Context, authID uint64, spaceID uint64, statusID uint64) error
}

type Service interface {
	GetAllSpaceTypes(ctx context.Context, authID uint64) ([]models.SpaceType, error)
	GetAllRoles(ctx context.Context, authID uint64) ([]models.Role, error)
	GetAllStatusMembers(ctx context.Context, authID uint64) ([]models.SpaceMemberStatus, error)
	GetAll(ctx context.Context, authID uint64, page int, pageSize int) (*Paginated, error)
	GetAllMembers(ctx context.Context, authID uint64, slug string, page int, pageSize int, statusID uint64) (*PaginatedMembers, error)
	GetByID(ctx context.Context, authID uint64, spaceID uint64) (*models.Space, error)
	GetBySlug(ctx context.Context, authID uint64, slug string) (*models.Space, error)
	GetSummaryBySlug(ctx context.Context, authID uint64, slug string) (*Summary, error)
	GetDashboard(ctx context.Context, authID uint64, slug string, limit int) (*SpaceDashboard, error)
	GetMyRole(ctx context.Context, authID uint64, slug string) (*MySpaceRole, error)
	IsOwner(ctx context.Context, authID uint64, spaceID uint64) (bool, error)
	IsMemberWithRoles(ctx context.Context, authID uint64, spaceID uint64, roleIDs []uint64) (bool, error)
	IsSpaceManager(ctx context.Context, authID uint64, spaceID uint64, managerRoles []uint64) (bool, error)
	CountActiveParticipants(ctx context.Context, spaceID uint64) (int64, error)
	ValidateSpaceMembers(ctx context.Context, spaceID uint64, authIDs []uint64) (bool, error)

	Create(ctx context.Context, authID uint64, name string, description string, spaceTypeID uint64, color string) error
	CreateMember(ctx context.Context, authID uint64, slug string, email string, roleID uint64) error
	ResendInvitation(ctx context.Context, authID uint64, slug string, email string) error
	JoinMember(ctx context.Context, authID uint64, invitationID string) error
	Update(ctx context.Context, authID uint64, spaceID uint64, name *string, description *string, spaceTypeID *uint64, color *string) error
	UpdateMemberRole(ctx context.Context, authID uint64, slug string, memberAuthID uint64, roleID uint64) error
	Deactivate(ctx context.Context, authID uint64, spaceID uint64) error
	TogleMemberStatus(ctx context.Context, authID uint64, slug string, memberAuthID uint64, statusID uint64) error
}

func new(authID uint64, name string, description string, spaceTypeID uint64, color string) (*models.Space, error) {
	if authID == 0 {
		return nil, errorsx.BadRequest("Parámetros inválidos")
	}

	if spaceTypeID == 0 {
		return nil, errorsx.BadRequest("El tipo de espacio es obligatorio")
	}

	if strings.TrimSpace(name) == "" {
		return nil, errorsx.BadRequest("El nombre del espacio es obligatorio")
	}

	if strings.TrimSpace(color) == "" {
		color = "esmeralda"
	}

	return &models.Space{
		CreatedBy:   authID,
		Name:        name,
		Description: description,
		SpaceTypeID: spaceTypeID,
		Color:       color,
	}, nil

}

func buildUpdateData(name *string, description *string, spaceTypeID *uint64, color *string) map[string]any {
	data := make(map[string]any)

	if name != nil && strings.TrimSpace(*name) != "" {
		data["name"] = *name
	}

	if description != nil && strings.TrimSpace(*description) != "" {
		data["description"] = *description
	}

	if spaceTypeID != nil && *spaceTypeID != 0 {
		data["space_type_id"] = *spaceTypeID
	}

	if color != nil && strings.TrimSpace(*color) != "" {
		data["color"] = *color
	}

	return data
}
