package section

import (
	"context"
	"speccly/internal/models"
	"speccly/internal/shared/errorsx"
	"strings"
)

type Item struct {
	ID          uint64 `json:"id"`
	Slug        string `json:"slug"`
	StatusID    uint64 `json:"status_id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Position    int    `json:"position"`
	Color       string `json:"color"`
	Progress    int    `json:"progress"` // calculando de todas las tareas cuántas están en estatus 8
	TotalTasks  int    `json:"total_tasks"`
}

type Summary struct {
	ID      uint64 `json:"id"`
	SpaceID uint64 `json:"space_id"`
}

type Paginated struct {
	Data     []Item            `json:"data"`
	Paginate models.Pagination `json:"paginate"`
}

type Repository interface {
	WithTransaction(fn func(repo Repository) error) error
	GetAllStatuses(ctx context.Context) ([]models.SpaceSectionStatus, error)
	GetAll(ctx context.Context, spaceID uint64, statusID uint64, offset int, limit int) ([]Item, int64, error)
	GetByID(ctx context.Context, authID uint64, sectionID uint64) (*models.Section, error)
	GetBySlug(ctx context.Context, authID uint64, slug string) (*models.Section, error)
	GetSummaryBySlug(ctx context.Context, authID uint64, slug string) (*Summary, error)
	IsSpaceOwner(ctx context.Context, authID uint64, sectionID uint64) (bool, error)

	Create(ctx context.Context, section *models.Section) error
	Update(ctx context.Context, sectionID uint64, data map[string]any) error
	TogleStatus(ctx context.Context, sectionID uint64, statusID uint64) error
}

type Service interface {
	GetAllStatuses(ctx context.Context, authID uint64) ([]models.SpaceSectionStatus, error)
	GetAll(ctx context.Context, authID uint64, spaceSlug string, statusID uint64, page int, pageSize int) (*Paginated, error)
	GetByID(ctx context.Context, authID uint64, sectionID uint64) (*models.Section, error)
	GetBySlug(ctx context.Context, authID uint64, slug string) (*models.Section, error)
	GetSummaryBySlug(ctx context.Context, authID uint64, slug string) (*Summary, error)

	Create(ctx context.Context, authID uint64, spaceSlug string, name string, description string, statusID uint64, position int, color string) error
	Update(ctx context.Context, authID uint64, sectionID uint64, name *string, description *string, position *int, color *string) error
	TogleStatus(ctx context.Context, authID uint64, sectionID uint64, statusID uint64) error
}

func newSection(spaceID uint64, name string, description string, statusID uint64, position int, color string) (*models.Section, error) {
	if spaceID == 0 {
		return nil, errorsx.BadRequest("Parámetros inválidos")
	}

	name = strings.TrimSpace(name)
	if name == "" {
		return nil, errorsx.BadRequest("El nombre de la sección es obligatorio")
	}

	if statusID == 0 {
		statusID = 1
	}

	if position < 0 {
		position = 0
	}

	color = strings.TrimSpace(color)
	if color == "" {
		color = "esmeralda"
	}

	return &models.Section{
		SpaceID:     spaceID,
		StatusID:    statusID,
		Name:        name,
		Description: strings.TrimSpace(description),
		Position:    position,
		Color:       color,
	}, nil
}

func buildUpdateData(name *string, description *string, position *int, color *string) map[string]any {
	data := make(map[string]any)

	if name != nil && strings.TrimSpace(*name) != "" {
		data["name"] = strings.TrimSpace(*name)
	}

	if description != nil {
		data["description"] = strings.TrimSpace(*description)
	}

	if position != nil && *position >= 0 {
		data["position"] = *position
	}

	if color != nil && strings.TrimSpace(*color) != "" {
		data["color"] = strings.TrimSpace(*color)
	}

	return data
}
