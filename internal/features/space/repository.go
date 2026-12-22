package space

import (
	"context"
	"errors"
	"speccly/internal/models"
	"speccly/internal/shared/helper"
	"speccly/internal/shared/utils"

	"gorm.io/gorm"
)

type PostgresRepository struct {
	db *gorm.DB
}

func NewPostgresRepository(db *gorm.DB) Repository {
	return &PostgresRepository{db: db}
}

func (r *PostgresRepository) WithTransaction(fn func(repo Repository) error) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		txRepo := &PostgresRepository{db: tx}
		return fn(txRepo)
	})
}

func (r *PostgresRepository) GetAllRoles(ctx context.Context) ([]models.Role, error) {
	var data []models.Role
	if err := r.db.WithContext(ctx).Find(&data).Error; err != nil {
		return nil, helper.TranslateDBError(err)
	}

	return data, nil
}

func (r *PostgresRepository) GetAllSpaceTypes(ctx context.Context) ([]models.SpaceType, error) {
	var data []models.SpaceType
	if err := r.db.WithContext(ctx).Find(&data).Error; err != nil {
		return nil, helper.TranslateDBError(err)
	}

	return data, nil
}

func (r *PostgresRepository) GetAllStatusMembers(ctx context.Context) ([]models.SpaceMemberStatus, error) {
	var data []models.SpaceMemberStatus
	if err := r.db.WithContext(ctx).Find(&data).Error; err != nil {
		return nil, helper.TranslateDBError(err)
	}

	return data, nil
}

func (r *PostgresRepository) GetAll(ctx context.Context, authID uint64, offset int, limit int) ([]Item, int64, error) {
	var totalCount int64

	baseQuery := r.db.WithContext(ctx).Model(&models.Space{}).
		Where("spaces.active = true AND (spaces.created_by = ? OR EXISTS (SELECT 1 FROM space_members WHERE space_members.space_id = spaces.id AND space_members.auth_id = ? AND space_members.status_id = 2))", authID, authID)

	countSession := baseQuery.Session(&gorm.Session{})
	dataSession := baseQuery.Session(&gorm.Session{})

	if err := countSession.Count(&totalCount).Error; err != nil {
		return nil, 0, helper.TranslateDBError(err)
	}

	if totalCount == 0 {
		return []Item{}, 0, nil
	}

	var data []Item

	if err := dataSession.Select(`
		spaces.id,
		spaces.slug,
		spaces.name,
		spaces.description,
		spaces.space_type_id,
		spaces.color,
		owner.first_name AS owner_name,
		COUNT(DISTINCT sections.id) AS total_sections,
		COUNT(DISTINCT space_members.id) AS total_members,
		COUNT(DISTINCT tasks.id) AS total_tasks,
		COALESCE(
		    ARRAY_AGG(DISTINCT users.first_name) FILTER (WHERE users.first_name IS NOT NULL),
		    '{}'
		) AS members_names
		`).
		Joins("LEFT JOIN space_members ON space_members.space_id = spaces.id AND space_members.status_id = 2").
		Joins("LEFT JOIN sections ON sections.space_id = spaces.id AND sections.status_id = 2").
		Joins("LEFT JOIN tasks ON tasks.space_id = spaces.id").
		Joins("LEFT JOIN task_submissions ON task_submissions.task_id = tasks.id AND task_submissions.status_id != 8 ").
		Joins("LEFT JOIN users ON users.auth_id = space_members.auth_id").
		Joins("LEFT JOIN users AS owner ON owner.auth_id = spaces.created_by").
		Group("spaces.id, owner.first_name").
		Offset(offset).
		Limit(limit).
		Order("spaces.created_at DESC").
		Find(&data).Error; err != nil {
		return nil, 0, helper.TranslateDBError(err)
	}

	return data, totalCount, nil
}

func (r *PostgresRepository) GetAllMembers(ctx context.Context, authID uint64, slug string, offset int, limit int, statusID uint64) ([]ItemMember, int64, error) {
	var totalCount int64

	baseQuery := r.db.WithContext(ctx).Model(&models.SpaceMember{}).
		Joins("JOIN spaces ON spaces.id = space_members.space_id").
		Where("spaces.slug = ? AND (spaces.created_by = ? OR EXISTS (SELECT 1 FROM space_members WHERE space_members.space_id = spaces.id AND space_members.auth_id = ? AND space_members.status_id = 2 AND space_members.role_id IN (?) ))", slug, authID, authID, []uint64{1, 2})

	if statusID != 0 {
		baseQuery = baseQuery.Where("space_members.status_id = ?", statusID)
	}

	countSession := baseQuery.Session(&gorm.Session{})
	dataSession := baseQuery.Session(&gorm.Session{})

	if err := countSession.Count(&totalCount).Error; err != nil {
		return nil, 0, helper.TranslateDBError(err)
	}

	if totalCount == 0 {
		return []ItemMember{}, 0, nil
	}

	var data []ItemMember

	if err := dataSession.Select(`
		space_members.id,
		space_members.auth_id,
		users.first_name AS name,
		auths.email,
		roles.name AS role_name,
		space_members.role_id,
		space_members.status_id,
		space_members.joined_at
		`).
		Joins("JOIN roles ON roles.id = space_members.role_id").
		Joins("JOIN auths ON auths.id = space_members.auth_id").
		Joins("JOIN users ON users.auth_id = space_members.auth_id").
		Order("space_members.joined_at DESC").
		Offset(offset).
		Limit(limit).
		Find(&data).Error; err != nil {
		return nil, 0, helper.TranslateDBError(err)
	}

	return data, totalCount, nil
}

func (r *PostgresRepository) GetByID(ctx context.Context, authID uint64, spaceID uint64) (*models.Space, error) {
	var data models.Space
	err := r.db.
		WithContext(ctx).
		Where("id = ? AND active = true AND (created_by = ? OR EXISTS (SELECT 1 FROM space_members WHERE space_id = ? AND auth_id = ? AND status_id = 2))", spaceID, authID, spaceID, authID).
		First(&data).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, helper.TranslateDBError(err)
	}

	return &data, nil
}

func (r *PostgresRepository) GetBySlug(ctx context.Context, authID uint64, slug string) (*models.Space, error) {
	var data models.Space
	err := r.db.
		WithContext(ctx).
		Where("slug = ? AND active = true AND (created_by = ? OR EXISTS (SELECT 1 FROM space_members WHERE space_id = spaces.id AND auth_id = ? AND status_id = 2))", slug, authID, authID).
		First(&data).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, helper.TranslateDBError(err)
	}

	return &data, nil
}

func (r *PostgresRepository) GetSummaryBySlug(ctx context.Context, authID uint64, slug string) (*Summary, error) {
	var data Summary
	err := r.db.
		WithContext(ctx).
		Model(&models.Space{}).
		Select("id, created_by, name").
		Where("slug = ? AND active = true AND (created_by = ? OR EXISTS (SELECT 1 FROM space_members WHERE space_id = spaces.id AND auth_id = ? AND status_id = 2))", slug, authID, authID).
		First(&data).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, helper.TranslateDBError(err)
	}

	return &data, nil
}

func (r *PostgresRepository) isOwner(ctx context.Context, authID uint64, spaceID uint64) (bool, error) {
	var count int64
	if err := r.db.WithContext(ctx).Model(&models.Space{}).
		Where("id = ? AND created_by = ?", spaceID, authID).
		Count(&count).Error; err != nil {
		return false, helper.TranslateDBError(err)
	}

	return count > 0, nil
}

func (r *PostgresRepository) IsMember(ctx context.Context, authID uint64, spaceID uint64) (bool, error) {
	var count int64
	if err := r.db.WithContext(ctx).Model(&models.SpaceMember{}).
		Where("space_id = ? AND auth_id = ? AND status_id = ?", spaceID, authID, 2).
		Count(&count).Error; err != nil {
		return false, helper.TranslateDBError(err)
	}

	return count > 0, nil
}

func (r *PostgresRepository) IsMemberWithRoles(ctx context.Context, authID uint64, spaceID uint64, roleIDs []uint64) (bool, error) {
	var count int64
	if err := r.db.WithContext(ctx).Model(&models.SpaceMember{}).
		Where("space_id = ? AND auth_id = ? AND status_id = ? AND role_id IN ?", spaceID, authID, 2, roleIDs).
		Count(&count).Error; err != nil {
		return false, helper.TranslateDBError(err)
	}

	return count > 0, nil
}

func (r *PostgresRepository) GetMemberRole(ctx context.Context, authID uint64, spaceID uint64) (*MySpaceRole, error) {
	var role MySpaceRole

	err := r.db.WithContext(ctx).Model(&models.SpaceMember{}).
		Select("space_members.role_id, roles.name AS role_name").
		Joins("JOIN roles ON roles.id = space_members.role_id").
		Where("space_members.space_id = ? AND space_members.auth_id = ? AND space_members.status_id = ?", spaceID, authID, 2).
		First(&role).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, helper.TranslateDBError(err)
	}

	return &role, nil
}

func (r *PostgresRepository) CountActiveParticipants(ctx context.Context, spaceID uint64) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Raw(`
		SELECT COUNT(DISTINCT participant_id) FROM (
			SELECT created_by AS participant_id FROM spaces WHERE id = ? AND active = true
			UNION
			SELECT auth_id AS participant_id FROM space_members WHERE space_id = ? AND status_id = 2
		) AS participants
	`, spaceID, spaceID).Scan(&count).Error
	if err != nil {
		return 0, helper.TranslateDBError(err)
	}

	return count, nil
}

func (r *PostgresRepository) ValidateSpaceMembers(ctx context.Context, spaceID uint64, authIDs []uint64) (bool, error) {
	var validCount int64
	err := r.db.WithContext(ctx).Raw(`
		SELECT COUNT(DISTINCT participant_id) FROM (
			SELECT created_by AS participant_id FROM spaces WHERE id = ? AND active = true
			UNION
			SELECT auth_id AS participant_id FROM space_members WHERE space_id = ? AND status_id = 2
		) AS participants
		WHERE participant_id IN ?
	`, spaceID, spaceID, authIDs).Scan(&validCount).Error
	if err != nil {
		return false, helper.TranslateDBError(err)
	}

	return validCount == int64(len(authIDs)), nil
}

func (r *PostgresRepository) IsMemberByEmail(ctx context.Context, authID uint64, spaceID uint64, email string) (bool, error) {
	var count int64
	if err := r.db.WithContext(ctx).Model(&models.SpaceMember{}).
		Joins("JOIN auths ON auths.id = space_members.auth_id").
		Where("space_members.space_id = ? AND auths.email = ? AND space_members.status_id IN ?", spaceID, email, []uint64{1, 2}).
		Count(&count).Error; err != nil {
		return false, helper.TranslateDBError(err)
	}

	return count > 0, nil
}

func (r *PostgresRepository) IsStatusMember(ctx context.Context, authID uint64, spaceID uint64) (uint64, error) {
	var statusID uint64
	err := r.db.WithContext(ctx).Model(&models.SpaceMember{}).
		Select("status_id").
		Where("space_id = ? AND auth_id = ?", spaceID, authID).
		First(&statusID).Error
	if err != nil {
		return 0, helper.TranslateDBError(err)
	}

	return statusID, nil
}

func (r *PostgresRepository) Create(ctx context.Context, space *models.Space) error {
	return helper.TranslateDBError(r.db.WithContext(ctx).Create(space).Error)
}

func (r *PostgresRepository) CreateMember(ctx context.Context, member *models.SpaceMember) error {
	return helper.TranslateDBError(r.db.WithContext(ctx).Create(member).Error)
}

func (r *PostgresRepository) Update(ctx context.Context, authID uint64, spaceID uint64, data map[string]any) error {
	return helper.TranslateDBError(r.db.WithContext(ctx).Model(&models.Space{}).
		Where("id = ? AND created_by = ?", spaceID, authID).
		Updates(data).Error)
}

func (r *PostgresRepository) UpdateMemberRole(ctx context.Context, authID uint64, spaceID uint64, roleID uint64) error {
	return helper.TranslateDBError(r.db.WithContext(ctx).Model(&models.SpaceMember{}).
		Where("space_id = ? AND auth_id = ?", spaceID, authID).
		Update("role_id", roleID).Error)
}

func (r *PostgresRepository) Deactivate(ctx context.Context, authID uint64, spaceID uint64) error {
	return helper.TranslateDBError(r.db.WithContext(ctx).Model(&models.Space{}).
		Where("id = ? AND created_by = ?", spaceID, authID).
		Update("active", false).Error)
}

func (r *PostgresRepository) TogleMemberStatus(ctx context.Context, authID uint64, spaceID uint64, statusID uint64) error {
	return helper.TranslateDBError(r.db.WithContext(ctx).
		Model(&models.SpaceMember{}).
		Where("space_id = ? AND auth_id = ?", spaceID, authID).
		Update("status_id", statusID).Error)
}

func (r *PostgresRepository) GetDashboard(ctx context.Context, spaceID uint64, authID uint64, isManager bool, limit int) (*SpaceDashboard, error) {
	dashboard := &SpaceDashboard{
		ReviewQueue: DashboardReviewQueue{
			Items: []DashboardReviewItem{},
		},
		Sections: DashboardSections{
			Items: []DashboardSectionItem{},
		},
		UpcomingTasks: []DashboardUpcomingTask{},
		Team: DashboardTeam{
			Members: []DashboardTeamMember{},
		},
	}

	applyVisibility := func(q *gorm.DB) *gorm.DB {
		if isManager {
			return q
		}
		return q.Where(
			"(task_submissions.assignee_id = ? OR EXISTS (SELECT 1 FROM submission_members sm WHERE sm.submission_id = task_submissions.id AND sm.auth_id = ?))",
			authID, authID,
		)
	}

	statsQ := applyVisibility(
		r.db.WithContext(ctx).Table("task_submissions").
			Joins("JOIN tasks ON tasks.id = task_submissions.task_id").
			Where("tasks.space_id = ?", spaceID),
	)
	if err := statsQ.Select(`
		COUNT(*) FILTER (WHERE task_submissions.status_id != 9) AS total_tasks,
		COUNT(*) FILTER (WHERE task_submissions.status_id IN (2, 4, 5)) AS in_progress,
		COUNT(*) FILTER (WHERE task_submissions.status_id IN (3, 6, 7)) AS pending_review,
		COUNT(*) FILTER (WHERE task_submissions.status_id = 8) AS done
	`).Scan(&dashboard.Stats).Error; err != nil {
		return nil, helper.TranslateDBError(err)
	}

	dashboard.ReviewQueue.Total = dashboard.Stats.PendingReview
	if dashboard.ReviewQueue.Total > 0 {
		var reviewItems []DashboardReviewItem
		reviewQ := applyVisibility(
			r.db.WithContext(ctx).Table("task_submissions").
				Joins("JOIN tasks ON tasks.id = task_submissions.task_id").
				Joins("LEFT JOIN task_priorities ON task_priorities.id = tasks.priority_id").
				Joins("LEFT JOIN sections ON sections.id = tasks.section_id").
				Joins("LEFT JOIN users ON users.auth_id = task_submissions.assignee_id").
				Joins("LEFT JOIN auths ON auths.id = task_submissions.assignee_id").
				Where("tasks.space_id = ? AND task_submissions.status_id IN ?", spaceID, []uint64{3, 6, 7}),
		)
		if err := reviewQ.Select(`
			tasks.id AS id,
			task_submissions.id AS submission_id,
			tasks.title,
			tasks.section_id,
			COALESCE(sections.slug::text, '') AS section_slug,
			COALESCE(sections.name, '') AS section_name,
			task_submissions.status_id,
			tasks.priority_id,
			COALESCE(task_priorities.name, '') AS priority_name,
			task_submissions.assignee_id,
			CASE
				WHEN tasks.execution_mode_id = 2 OR task_submissions.assignee_id IS NULL THEN 'Colaborativa'
				ELSE COALESCE(NULLIF(TRIM(CONCAT(COALESCE(users.first_name, ''), ' ', COALESCE(users.last_name, ''))), ''), auths.email, '')
			END AS assignee_name,
			tasks.due_date,
			tasks.color
		`).
			Order("task_submissions.updated_at DESC, tasks.due_date ASC NULLS LAST").
			Limit(limit).
			Find(&reviewItems).Error; err != nil {
			return nil, helper.TranslateDBError(err)
		}
		if reviewItems != nil {
			dashboard.ReviewQueue.Items = reviewItems
		}
	}

	var totalSections int64
	if err := r.db.WithContext(ctx).Model(&models.Section{}).
		Where("space_id = ?", spaceID).
		Count(&totalSections).Error; err != nil {
		return nil, helper.TranslateDBError(err)
	}
	dashboard.Sections.Total = totalSections

	if totalSections > 0 {
		var sectionItems []DashboardSectionItem
		if err := r.db.WithContext(ctx).Model(&models.Section{}).
			Select(`
				sections.id,
				sections.slug::text AS slug,
				sections.name,
				sections.color,
				COUNT(DISTINCT tasks.id) AS total_tasks,
				COALESCE(
					ROUND(
						COUNT(DISTINCT CASE WHEN task_submissions.status_id = 8 THEN tasks.id END)::numeric * 100
						/ NULLIF(COUNT(DISTINCT tasks.id), 0)
					)::int,
					0
				) AS progress
			`).
			Joins("LEFT JOIN tasks ON tasks.section_id = sections.id").
			Joins("LEFT JOIN task_submissions ON task_submissions.task_id = tasks.id").
			Where("sections.space_id = ?", spaceID).
			Group("sections.id").
			Order("sections.position ASC, sections.created_at DESC").
			Limit(4).
			Find(&sectionItems).Error; err != nil {
			return nil, helper.TranslateDBError(err)
		}
		if sectionItems != nil {
			dashboard.Sections.Items = sectionItems
		}
	}

	var upcoming []DashboardUpcomingTask
	upcomingQ := applyVisibility(
		r.db.WithContext(ctx).Table("task_submissions").
			Joins("JOIN tasks ON tasks.id = task_submissions.task_id").
			Joins("LEFT JOIN task_priorities ON task_priorities.id = tasks.priority_id").
			Joins("LEFT JOIN sections ON sections.id = tasks.section_id").
			Where("tasks.space_id = ? AND tasks.due_date IS NOT NULL AND tasks.due_date <> '' AND tasks.due_date >= ? AND task_submissions.status_id NOT IN ?", spaceID, utils.AppTodayString(), []uint64{8, 9}),
	)
	if err := upcomingQ.Select(`
		tasks.id AS id,
		task_submissions.id AS submission_id,
		tasks.title,
		tasks.section_id,
		COALESCE(sections.slug::text, '') AS section_slug,
		COALESCE(sections.name, '') AS section_name,
		task_submissions.status_id,
		tasks.priority_id,
		COALESCE(task_priorities.name, '') AS priority_name,
		tasks.due_date,
		tasks.color
	`).
		Order("tasks.due_date ASC, tasks.priority_id DESC, task_submissions.id ASC").
		Limit(limit).
		Find(&upcoming).Error; err != nil {
		return nil, helper.TranslateDBError(err)
	}
	if upcoming != nil {
		dashboard.UpcomingTasks = upcoming
	}

	if isManager {
		var totalMembers int64
		if err := r.db.WithContext(ctx).Model(&models.SpaceMember{}).
			Where("space_id = ? AND status_id = ?", spaceID, 2).
			Count(&totalMembers).Error; err != nil {
			return nil, helper.TranslateDBError(err)
		}
		dashboard.Team.Total = totalMembers

		if totalMembers > 0 {
			var members []DashboardTeamMember
			if err := r.db.WithContext(ctx).Model(&models.SpaceMember{}).
				Select(`
					space_members.auth_id,
					COALESCE(NULLIF(TRIM(CONCAT(COALESCE(users.first_name, ''), ' ', COALESCE(users.last_name, ''))), ''), auths.email, '') AS name,
					auths.email,
					space_members.role_id,
					roles.name AS role_name
				`).
				Joins("JOIN roles ON roles.id = space_members.role_id").
				Joins("JOIN auths ON auths.id = space_members.auth_id").
				Joins("LEFT JOIN users ON users.auth_id = space_members.auth_id").
				Where("space_members.space_id = ? AND space_members.status_id = ?", spaceID, 2).
				Order("space_members.joined_at DESC").
				Limit(limit).
				Find(&members).Error; err != nil {
				return nil, helper.TranslateDBError(err)
			}
			if members != nil {
				dashboard.Team.Members = members
			}
		}
	}

	return dashboard, nil
}
