package space

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"math"
	"speccly/internal/features/auth"
	"speccly/internal/models"
	"speccly/internal/shared/errorsx"
	"speccly/internal/shared/templates"
	"speccly/internal/shared/utils"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

const (
	memberStatusPending uint64 = 1
	memberStatusActive  uint64 = 2

	spaceInvitationTTL          = 24 * time.Hour
	spaceInvitationDurationText = "24 horas"
	spaceInvitationRedisPrefix  = "space_invitation:"
	spaceInvitationActivePrefix = "space_invitation_active:"
	spaceInvitationRedisTimeout = 2 * time.Second

	cacheKeyRoles        = "catalog:space:roles"
	cacheKeySpaceTypes   = "catalog:space:types"
	cacheKeyMemberStatus = "catalog:space:member_statuses"
	catalogCacheTTL      = 24 * time.Hour
)

type UseCase struct {
	repo   Repository
	ucAuth auth.Service
	rd     *redis.Client
	host   string
}

func NewUseCase(repo Repository, ucAuth auth.Service, rd *redis.Client, host string) Service {
	return &UseCase{
		repo:   repo,
		ucAuth: ucAuth,
		rd:     rd,
		host:   strings.TrimRight(strings.TrimSpace(host), "/"),
	}
}

func activeInvitationKey(spaceID, memberAuthID uint64) string {
	return fmt.Sprintf("%s%d:%d", spaceInvitationActivePrefix, spaceID, memberAuthID)
}

func (uc *UseCase) buildInvitation(sp *Summary, user *auth.UserBasic, invitedBy uint64) (string, []byte, string, error) {
	invitationID, err := utils.GenerateInvitationID()
	if err != nil {
		return "", nil, "", errorsx.Internal("No se pudo generar el identificador de invitación", err)
	}

	payloadBytes, err := json.Marshal(SpaceInvitationPayload{
		InvitationID: invitationID,
		SpaceID:      sp.ID,
		SpaceName:    sp.Name,
		AuthID:       user.ID,
		InvitedBy:    invitedBy,
		Email:        user.Email,
	})
	if err != nil {
		return "", nil, "", errorsx.Internal("No se pudo preparar la invitación", err)
	}

	renderer, err := templates.NewEmailRenderer()
	if err != nil {
		return "", nil, "", errorsx.Internal("No se pudo inicializar la plantilla de correo", err)
	}

	invitationLink := fmt.Sprintf("%s/%s/%s", uc.host, templates.SPACE_INVITATION_PATH, invitationID)
	htmlContent, err := renderer.RenderSpaceInvitation(templates.SpaceInvitationData{
		Name:           user.Email,
		SpaceName:      sp.Name,
		Duration:       spaceInvitationDurationText,
		InvitationLink: invitationLink,
	})
	if err != nil {
		return "", nil, "", errorsx.Internal("No se pudo renderizar el correo de invitación", err)
	}

	return invitationID, payloadBytes, htmlContent, nil
}

func (uc *UseCase) GetAllRoles(ctx context.Context, authID uint64) ([]models.Role, error) {
	if authID == 0 {
		return nil, errorsx.BadRequest("Parámetros inválidos")
	}

	if uc.rd != nil {
		var cached []models.Role
		if raw, err := uc.rd.Get(ctx, cacheKeyRoles).Result(); err == nil && raw != "" {
			if err := json.Unmarshal([]byte(raw), &cached); err == nil && len(cached) > 0 {
				return cached, nil
			}
		}
	}

	roles, err := uc.repo.GetAllRoles(ctx)
	if err != nil {
		return nil, err
	}

	if uc.rd != nil && len(roles) > 0 {
		go func(key string, data []models.Role) {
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
		}(cacheKeyRoles, roles)
	}

	return roles, nil
}

func (uc *UseCase) GetAllSpaceTypes(ctx context.Context, authID uint64) ([]models.SpaceType, error) {
	if authID == 0 {
		return nil, errorsx.BadRequest("Parámetros inválidos")
	}

	if uc.rd != nil {
		var cached []models.SpaceType
		if raw, err := uc.rd.Get(ctx, cacheKeySpaceTypes).Result(); err == nil && raw != "" {
			if err := json.Unmarshal([]byte(raw), &cached); err == nil && len(cached) > 0 {
				return cached, nil
			}
		}
	}

	types, err := uc.repo.GetAllSpaceTypes(ctx)
	if err != nil {
		return nil, err
	}

	if uc.rd != nil && len(types) > 0 {
		go func(key string, data []models.SpaceType) {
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
		}(cacheKeySpaceTypes, types)
	}

	return types, nil
}

func (uc *UseCase) GetAllStatusMembers(ctx context.Context, authID uint64) ([]models.SpaceMemberStatus, error) {
	if authID == 0 {
		return nil, errorsx.BadRequest("Parámetros inválidos")
	}

	if uc.rd != nil {
		var cached []models.SpaceMemberStatus
		if raw, err := uc.rd.Get(ctx, cacheKeyMemberStatus).Result(); err == nil && raw != "" {
			if err := json.Unmarshal([]byte(raw), &cached); err == nil && len(cached) > 0 {
				return cached, nil
			}
		}
	}

	statuses, err := uc.repo.GetAllStatusMembers(ctx)
	if err != nil {
		return nil, err
	}

	if uc.rd != nil && len(statuses) > 0 {
		go func(key string, data []models.SpaceMemberStatus) {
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
		}(cacheKeyMemberStatus, statuses)
	}

	return statuses, nil
}

func (uc *UseCase) GetAll(ctx context.Context, authID uint64, page int, pageSize int) (*Paginated, error) {
	if authID == 0 {
		return nil, errorsx.BadRequest("Parámetros inválidos")
	}

	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}

	offset := (page - 1) * pageSize
	result, total, err := uc.repo.GetAll(ctx, authID, offset, pageSize)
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
			Page:     page,
			PageSize: pageSize,
			Total:    total,
		},
	}

	return paginated, nil
}

func (uc *UseCase) GetAllMembers(ctx context.Context, authID uint64, slug string, page int, pageSize int, statusID uint64) (*PaginatedMembers, error) {
	if authID == 0 {
		return nil, errorsx.BadRequest("Parámetros inválidos")
	}

	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}

	offset := (page - 1) * pageSize
	result, total, err := uc.repo.GetAllMembers(ctx, authID, slug, offset, pageSize, statusID)
	if err != nil {
		return nil, err
	}

	totalPages := int(math.Ceil(float64(total) / float64(pageSize)))
	if total > 0 && page > totalPages {
		return nil, errorsx.BadRequest("Página fuera de rango")
	}

	paginated := &PaginatedMembers{
		Data: result,
		Paginate: models.Pagination{
			Page:     page,
			PageSize: pageSize,
			Total:    total,
		},
	}

	return paginated, nil
}

func (uc *UseCase) GetByID(ctx context.Context, authID uint64, spaceID uint64) (*models.Space, error) {
	if authID == 0 || spaceID == 0 {
		return nil, errorsx.BadRequest("Parámetros inválidos")
	}

	space, err := uc.repo.GetByID(ctx, authID, spaceID)
	if err != nil {
		return nil, err
	}

	if space == nil {
		return nil, errorsx.NotFound("Espacio no encontrado")
	}

	return space, nil
}

func (uc *UseCase) GetBySlug(ctx context.Context, authID uint64, slug string) (*models.Space, error) {
	slug = strings.TrimSpace(slug)
	if authID == 0 || slug == "" {
		return nil, errorsx.BadRequest("Parámetros inválidos")
	}

	space, err := uc.repo.GetBySlug(ctx, authID, slug)
	if err != nil {
		return nil, err
	}
	if space == nil {
		return nil, errorsx.NotFound("Espacio no encontrado")
	}

	return space, nil
}

func (uc *UseCase) GetSummaryBySlug(ctx context.Context, authID uint64, slug string) (*Summary, error) {
	slug = strings.TrimSpace(slug)
	if authID == 0 || slug == "" {
		return nil, errorsx.BadRequest("Parámetros inválidos")
	}

	space, err := uc.repo.GetSummaryBySlug(ctx, authID, slug)
	if err != nil {
		return nil, err
	}
	if space == nil {
		return nil, errorsx.NotFound("Espacio no encontrado")
	}

	return space, nil
}

func (uc *UseCase) Create(ctx context.Context, authID uint64, name string, description string, spaceTypeID uint64, color string) error {
	if authID == 0 {
		return errorsx.BadRequest("Parámetros inválidos")
	}

	space, err := new(authID, name, description, spaceTypeID, color)
	if err != nil {
		return err
	}

	err = uc.repo.Create(ctx, space)
	if err != nil {
		return err
	}

	return nil
}

func (uc *UseCase) resolveOwnedSpaceBySlug(ctx context.Context, authID uint64, slug string, forbiddenMsg string) (*Summary, error) {
	slug = strings.TrimSpace(slug)
	if slug == "" {
		return nil, errorsx.BadRequest("Parámetros inválidos")
	}
	if _, err := uuid.Parse(slug); err != nil {
		return nil, errorsx.BadRequest("El slug del espacio es inválido")
	}

	sp, err := uc.repo.GetSummaryBySlug(ctx, authID, slug)
	if err != nil {
		return nil, err
	}
	if sp == nil {
		return nil, errorsx.NotFound("Espacio no encontrado")
	}
	if sp.CreatedBy != authID {
		return nil, errorsx.Forbidden(forbiddenMsg)
	}

	return sp, nil
}

func (uc *UseCase) CreateMember(ctx context.Context, authID uint64, slug string, email string, roleID uint64) error {
	if authID == 0 || roleID == 0 {
		return errorsx.BadRequest("Parámetros inválidos")
	}

	email = strings.TrimSpace(email)
	if email == "" || len(email) <= 10 || !utils.EmailRegex.MatchString(email) {
		return errorsx.BadRequest("El correo electrónico es inválido")
	}

	if uc.rd == nil {
		return errorsx.Internal("Servicio de invitaciones no disponible", fmt.Errorf("redis client is nil"))
	}

	sp, err := uc.resolveOwnedSpaceBySlug(ctx, authID, slug, "Solo el dueño del espacio puede invitar miembros")
	if err != nil {
		return err
	}

	exists, err := uc.repo.IsMemberByEmail(ctx, authID, sp.ID, email)
	if err != nil {
		return err
	}
	if exists {
		return errorsx.BadRequest("El usuario ya es miembro del espacio")
	}

	user, err := uc.ucAuth.GetBasicByEmail(email)
	if err != nil {
		return err
	}
	if user == nil {
		return errorsx.BadRequest("El usuario no existe")
	}

	invitationID, payloadBytes, htmlContent, err := uc.buildInvitation(sp, user, authID)
	if err != nil {
		return err
	}

	member := &models.SpaceMember{
		SpaceID:  sp.ID,
		AuthID:   user.ID,
		RoleID:   roleID,
		StatusID: memberStatusPending,
	}

	invitationKey := spaceInvitationRedisPrefix + invitationID
	activeKey := activeInvitationKey(sp.ID, user.ID)
	subject := fmt.Sprintf("Invitación al espacio %s — Speccly", sp.Name)

	return uc.repo.WithTransaction(func(txRepo Repository) error {
		if err := txRepo.CreateMember(ctx, member); err != nil {
			return err
		}

		rdCtx, cancel := context.WithTimeout(ctx, spaceInvitationRedisTimeout)
		pipe := uc.rd.Pipeline()
		pipe.Set(rdCtx, invitationKey, payloadBytes, spaceInvitationTTL)
		pipe.Set(rdCtx, activeKey, invitationID, spaceInvitationTTL)
		_, setErr := pipe.Exec(rdCtx)
		cancel()
		if setErr != nil {
			return errorsx.Internal("No se pudo guardar la invitación", setErr)
		}

		if err := utils.EnqueueEmail([]string{user.Email}, subject, htmlContent); err != nil {
			delCtx, delCancel := context.WithTimeout(context.Background(), spaceInvitationRedisTimeout)
			_ = uc.rd.Del(delCtx, invitationKey, activeKey).Err()
			delCancel()
			return errorsx.Internal("No se pudo enviar el correo de invitación", err)
		}

		return nil
	})
}

func (uc *UseCase) ResendInvitation(ctx context.Context, authID uint64, slug string, email string) error {
	if authID == 0 {
		return errorsx.BadRequest("Parámetros inválidos")
	}

	email = strings.TrimSpace(email)
	if email == "" || len(email) <= 10 || !utils.EmailRegex.MatchString(email) {
		return errorsx.BadRequest("El correo electrónico es inválido")
	}

	if uc.rd == nil {
		return errorsx.Internal("Servicio de invitaciones no disponible", fmt.Errorf("redis client is nil"))
	}

	sp, err := uc.resolveOwnedSpaceBySlug(ctx, authID, slug, "Solo el dueño del espacio puede reenviar invitaciones")
	if err != nil {
		return err
	}

	user, err := uc.ucAuth.GetBasicByEmail(email)
	if err != nil {
		return err
	}
	if user == nil {
		return errorsx.BadRequest("El usuario no existe")
	}

	statusID, err := uc.repo.IsStatusMember(ctx, user.ID, sp.ID)
	if err != nil {
		return err
	}

	if statusID == 0 {
		return errorsx.BadRequest("El usuario no es miembro del espacio")
	}

	if statusID == memberStatusActive {
		return errorsx.Conflict("El usuario ya es miembro del espacio")
	}
	if statusID != memberStatusPending {
		return errorsx.BadRequest("El usuario no tiene una invitación pendiente")
	}

	invitationID, payloadBytes, htmlContent, err := uc.buildInvitation(sp, user, authID)
	if err != nil {
		return err
	}

	activeKey := activeInvitationKey(sp.ID, user.ID)
	newInvitationKey := spaceInvitationRedisPrefix + invitationID

	getCtx, getCancel := context.WithTimeout(ctx, spaceInvitationRedisTimeout)
	oldID, getErr := uc.rd.Get(getCtx, activeKey).Result()
	getCancel()
	if getErr != nil && !errors.Is(getErr, redis.Nil) {
		return errorsx.Internal("No se pudo consultar la invitación anterior", getErr)
	}

	setCtx, setCancel := context.WithTimeout(ctx, spaceInvitationRedisTimeout)
	pipe := uc.rd.Pipeline()
	if oldID != "" {
		pipe.Del(setCtx, spaceInvitationRedisPrefix+oldID)
	}
	pipe.Set(setCtx, newInvitationKey, payloadBytes, spaceInvitationTTL)
	pipe.Set(setCtx, activeKey, invitationID, spaceInvitationTTL)
	_, pipeErr := pipe.Exec(setCtx)
	setCancel()
	if pipeErr != nil {
		return errorsx.Internal("No se pudo renovar la invitación", pipeErr)
	}

	subject := fmt.Sprintf("Invitación al espacio %s — Speccly", sp.Name)
	if err := utils.EnqueueEmail([]string{user.Email}, subject, htmlContent); err != nil {
		delCtx, delCancel := context.WithTimeout(context.Background(), spaceInvitationRedisTimeout)
		_ = uc.rd.Del(delCtx, newInvitationKey, activeKey).Err()
		delCancel()
		return errorsx.Internal("No se pudo reenviar el correo de invitación", err)
	}

	return nil
}

func (uc *UseCase) JoinMember(ctx context.Context, authID uint64, invitationID string) error {
	invitationID = strings.TrimSpace(invitationID)
	if authID == 0 || invitationID == "" {
		return errorsx.BadRequest("Parámetros inválidos")
	}

	if uc.rd == nil {
		return errorsx.Internal("Servicio de invitaciones no disponible", fmt.Errorf("redis client is nil"))
	}

	invitationKey := spaceInvitationRedisPrefix + invitationID

	rdCtx, cancel := context.WithTimeout(ctx, spaceInvitationRedisTimeout)
	raw, err := uc.rd.Get(rdCtx, invitationKey).Result()
	cancel()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return errorsx.BadRequest("La invitación es inválida o ha expirado")
		}
		return errorsx.Internal("No se pudo validar la invitación", err)
	}

	var payload SpaceInvitationPayload
	if err := json.Unmarshal([]byte(raw), &payload); err != nil {
		return errorsx.Internal("Datos de invitación corruptos", err)
	}

	if payload.AuthID != authID {
		return errorsx.Forbidden("Esta invitación no corresponde a tu cuenta")
	}

	statusID, err := uc.repo.IsStatusMember(ctx, authID, payload.SpaceID)
	if err != nil {
		return err
	}

	if statusID == memberStatusActive {
		return errorsx.Conflict("Ya eres miembro de este espacio")
	}
	if statusID != memberStatusPending {
		return errorsx.BadRequest("No tienes una invitación pendiente para unirte al espacio")
	}

	if err := uc.repo.TogleMemberStatus(ctx, authID, payload.SpaceID, memberStatusActive); err != nil {
		return err
	}

	delCtx, delCancel := context.WithTimeout(context.Background(), spaceInvitationRedisTimeout)
	_ = uc.rd.Del(delCtx, invitationKey, activeInvitationKey(payload.SpaceID, authID)).Err()
	delCancel()

	return nil
}

func (uc *UseCase) Update(ctx context.Context, authID uint64, spaceID uint64, name *string, description *string, spaceTypeID *uint64, color *string) error {
	if authID == 0 {
		return errorsx.BadRequest("Parámetros inválidos")
	}

	update := buildUpdateData(name, description, spaceTypeID, color)
	if len(update) == 0 {
		return errorsx.BadRequest("No se proporcionaron campos para actualizar")
	}

	return uc.repo.Update(ctx, authID, spaceID, update)
}

func (uc *UseCase) UpdateMemberRole(ctx context.Context, authID uint64, slug string, memberAuthID uint64, roleID uint64) error {
	if authID == 0 || memberAuthID == 0 || roleID == 0 {
		return errorsx.BadRequest("Parámetros inválidos")
	}

	sp, err := uc.resolveOwnedSpaceBySlug(ctx, authID, slug, "Solo el dueño del espacio puede cambiar el rol de los miembros")
	if err != nil {
		return err
	}

	return uc.repo.UpdateMemberRole(ctx, memberAuthID, sp.ID, roleID)
}

func (uc *UseCase) Deactivate(ctx context.Context, authID uint64, spaceID uint64) error {
	if authID == 0 || spaceID == 0 {
		return errorsx.BadRequest("Parámetros inválidos")
	}

	isOwner, err := uc.repo.isOwner(ctx, authID, spaceID)
	if err != nil {
		return err
	}
	if !isOwner {
		return errorsx.Forbidden("Solo el dueño del espacio puede desactivarlo")
	}

	return uc.repo.Deactivate(ctx, authID, spaceID)
}

func (uc *UseCase) TogleMemberStatus(ctx context.Context, authID uint64, slug string, memberAuthID uint64, statusID uint64) error {
	if authID == 0 || memberAuthID == 0 || statusID == 0 {
		return errorsx.BadRequest("Parámetros inválidos")
	}

	sp, err := uc.resolveOwnedSpaceBySlug(ctx, authID, slug, "Solo el dueño del espacio puede desactivar miembros")
	if err != nil {
		return err
	}

	return uc.repo.TogleMemberStatus(ctx, memberAuthID, sp.ID, statusID)
}

func (uc *UseCase) IsOwner(ctx context.Context, authID uint64, spaceID uint64) (bool, error) {
	if authID == 0 || spaceID == 0 {
		return false, errorsx.BadRequest("Parámetros inválidos")
	}

	return uc.repo.isOwner(ctx, authID, spaceID)
}

func (uc *UseCase) IsMemberWithRoles(ctx context.Context, authID uint64, spaceID uint64, roleIDs []uint64) (bool, error) {
	if authID == 0 || spaceID == 0 || len(roleIDs) == 0 {
		return false, errorsx.BadRequest("Parámetros inválidos")
	}

	return uc.repo.IsMemberWithRoles(ctx, authID, spaceID, roleIDs)
}

func (uc *UseCase) IsSpaceManager(ctx context.Context, authID uint64, spaceID uint64, managerRoles []uint64) (bool, error) {
	if authID == 0 || spaceID == 0 {
		return false, errorsx.BadRequest("Parámetros inválidos")
	}

	owner, err := uc.repo.isOwner(ctx, authID, spaceID)
	if err != nil {
		return false, err
	}
	if owner {
		return true, nil
	}
	if len(managerRoles) == 0 {
		return false, nil
	}

	return uc.repo.IsMemberWithRoles(ctx, authID, spaceID, managerRoles)
}

func (uc *UseCase) CountActiveParticipants(ctx context.Context, spaceID uint64) (int64, error) {
	if spaceID == 0 {
		return 0, errorsx.BadRequest("Parámetros inválidos")
	}

	return uc.repo.CountActiveParticipants(ctx, spaceID)
}

func (uc *UseCase) ValidateSpaceMembers(ctx context.Context, spaceID uint64, authIDs []uint64) (bool, error) {
	if spaceID == 0 || len(authIDs) == 0 {
		return false, errorsx.BadRequest("Parámetros inválidos")
	}

	seen := make(map[uint64]struct{}, len(authIDs))
	unique := make([]uint64, 0, len(authIDs))
	for _, id := range authIDs {
		if id == 0 {
			return false, errorsx.BadRequest("ID de usuario inválido")
		}
		if _, ok := seen[id]; !ok {
			seen[id] = struct{}{}
			unique = append(unique, id)
		}
	}

	return uc.repo.ValidateSpaceMembers(ctx, spaceID, unique)
}

func (uc *UseCase) GetMyRole(ctx context.Context, authID uint64, slug string) (*MySpaceRole, error) {
	slug = strings.TrimSpace(slug)
	if authID == 0 || slug == "" {
		return nil, errorsx.BadRequest("Parámetros inválidos")
	}
	if _, err := uuid.Parse(slug); err != nil {
		return nil, errorsx.BadRequest("El slug del espacio es inválido")
	}

	sp, err := uc.repo.GetSummaryBySlug(ctx, authID, slug)
	if err != nil {
		return nil, err
	}
	if sp == nil {
		return nil, errorsx.Forbidden("No tienes acceso a este espacio")
	}

	if sp.CreatedBy == authID {
		return &MySpaceRole{
			SpaceID:   sp.ID,
			IsOwner:   true,
			IsManager: true,
			RoleID:    nil,
			RoleName:  "OWNER",
		}, nil
	}

	role, err := uc.repo.GetMemberRole(ctx, authID, sp.ID)
	if err != nil {
		return nil, err
	}
	if role == nil || role.RoleID == nil || *role.RoleID == 0 {
		return nil, errorsx.Forbidden("No tienes acceso a este espacio")
	}

	role.SpaceID = sp.ID
	role.IsOwner = false
	role.IsManager = *role.RoleID == 1 || *role.RoleID == 2
	return role, nil
}

func (uc *UseCase) GetDashboard(ctx context.Context, authID uint64, slug string, limit int) (*SpaceDashboard, error) {
	role, err := uc.GetMyRole(ctx, authID, slug)
	if err != nil {
		return nil, err
	}

	if limit <= 0 {
		limit = 5
	}
	if limit > 10 {
		limit = 10
	}

	return uc.repo.GetDashboard(ctx, role.SpaceID, authID, role.IsManager, limit)
}
