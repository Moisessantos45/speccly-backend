package section

import (
	"context"
	"math"
	"speccly/internal/features/space"
	"speccly/internal/models"
	"speccly/internal/shared/errorsx"
	"strings"

	"github.com/google/uuid"
)

type UseCase struct {
	repo    Repository
	ucSpace space.Service
}

func NewUseCase(repo Repository, ucSpace space.Service) Service {
	return &UseCase{
		repo:    repo,
		ucSpace: ucSpace,
	}
}

func (uc *UseCase) GetAllStatuses(ctx context.Context, authID uint64) ([]models.SpaceSectionStatus, error) {
	if authID == 0 {
		return nil, errorsx.BadRequest("Parámetros inválidos")
	}

	return uc.repo.GetAllStatuses(ctx)
}

func (uc *UseCase) GetAll(ctx context.Context, authID uint64, spaceSlug string, statusID uint64, page int, pageSize int) (*Paginated, error) {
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

	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}

	offset := (page - 1) * pageSize
	result, total, err := uc.repo.GetAll(ctx, sp.ID, statusID, offset, pageSize)
	if err != nil {
		return nil, err
	}

	totalPages := int(math.Ceil(float64(total) / float64(pageSize)))
	if total > 0 && page > totalPages {
		return nil, errorsx.BadRequest("Página fuera de rango")
	}

	paginated := &Paginated{
		Data: result,
		Paginate: models.Pagination{
			Page:       page,
			PageSize:   pageSize,
			Total:      total,
			TotalPages: totalPages,
		},
	}

	return paginated, nil
}

func (uc *UseCase) GetByID(ctx context.Context, authID uint64, sectionID uint64) (*models.Section, error) {
	if authID == 0 || sectionID == 0 {
		return nil, errorsx.BadRequest("Parámetros inválidos")
	}

	sec, err := uc.repo.GetByID(ctx, authID, sectionID)
	if err != nil {
		return nil, err
	}
	if sec == nil {
		return nil, errorsx.NotFound("Sección no encontrada")
	}

	return sec, nil
}

func (uc *UseCase) GetBySlug(ctx context.Context, authID uint64, slug string) (*models.Section, error) {
	slug = strings.TrimSpace(slug)
	if authID == 0 || slug == "" {
		return nil, errorsx.BadRequest("Parámetros inválidos")
	}
	if _, err := uuid.Parse(slug); err != nil {
		return nil, errorsx.BadRequest("El slug de la sección es inválido")
	}

	sec, err := uc.repo.GetBySlug(ctx, authID, slug)
	if err != nil {
		return nil, err
	}
	if sec == nil {
		return nil, errorsx.NotFound("Sección no encontrada")
	}

	return sec, nil
}

func (uc *UseCase) GetSummaryBySlug(ctx context.Context, authID uint64, slug string) (*Summary, error) {
	slug = strings.TrimSpace(slug)
	if authID == 0 || slug == "" {
		return nil, errorsx.BadRequest("Parámetros inválidos")
	}
	if _, err := uuid.Parse(slug); err != nil {
		return nil, errorsx.BadRequest("El slug de la sección es inválido")
	}

	sec, err := uc.repo.GetSummaryBySlug(ctx, authID, slug)
	if err != nil {
		return nil, err
	}
	if sec == nil {
		return nil, errorsx.NotFound("Sección no encontrada")
	}

	return sec, nil
}

func (uc *UseCase) Create(ctx context.Context, authID uint64, spaceSlug string, name string, description string, statusID uint64, position int, color string) error {
	spaceSlug = strings.TrimSpace(spaceSlug)
	if authID == 0 || spaceSlug == "" {
		return errorsx.BadRequest("Parámetros inválidos")
	}
	if _, err := uuid.Parse(spaceSlug); err != nil {
		return errorsx.BadRequest("El slug del espacio es inválido")
	}

	sp, err := uc.ucSpace.GetSummaryBySlug(ctx, authID, spaceSlug)
	if err != nil {
		return err
	}
	if sp == nil {
		return errorsx.NotFound("Espacio no encontrado")
	}
	if sp.CreatedBy != authID {
		return errorsx.Forbidden("Solo el dueño del espacio puede crear secciones")
	}

	sec, err := newSection(sp.ID, name, description, statusID, position, color)
	if err != nil {
		return err
	}

	return uc.repo.Create(ctx, sec)
}

func (uc *UseCase) Update(ctx context.Context, authID uint64, sectionID uint64, name *string, description *string, position *int, color *string) error {
	if authID == 0 || sectionID == 0 {
		return errorsx.BadRequest("Parámetros inválidos")
	}

	update := buildUpdateData(name, description, position, color)
	if len(update) == 0 {
		return errorsx.BadRequest("No se proporcionaron campos para actualizar")
	}

	isOwner, err := uc.repo.IsSpaceOwner(ctx, authID, sectionID)
	if err != nil {
		return err
	}
	if !isOwner {
		return errorsx.Forbidden("Solo el dueño del espacio puede actualizar secciones")
	}

	return uc.repo.Update(ctx, sectionID, update)
}

func (uc *UseCase) TogleStatus(ctx context.Context, authID uint64, sectionID uint64, statusID uint64) error {
	if authID == 0 || sectionID == 0 || statusID == 0 {
		return errorsx.BadRequest("Parámetros inválidos")
	}

	isOwner, err := uc.repo.IsSpaceOwner(ctx, authID, sectionID)
	if err != nil {
		return err
	}
	if !isOwner {
		return errorsx.Forbidden("Solo el dueño del espacio puede cambiar el estado de la sección")
	}

	return uc.repo.TogleStatus(ctx, sectionID, statusID)
}
