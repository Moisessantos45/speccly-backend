package section

import (
	"context"
	"errors"
	"speccly/internal/models"
	"speccly/internal/shared/helper"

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

func (r *PostgresRepository) GetAllStatuses(ctx context.Context) ([]models.SpaceSectionStatus, error) {
	var data []models.SpaceSectionStatus
	if err := r.db.WithContext(ctx).Order("id ASC").Find(&data).Error; err != nil {
		return nil, helper.TranslateDBError(err)
	}

	return data, nil
}

func (r *PostgresRepository) GetAll(ctx context.Context, spaceID uint64, statusID uint64, offset int, limit int) ([]Item, int64, error) {
	var totalCount int64

	baseQuery := r.db.WithContext(ctx).Model(&models.Section{}).
		Where("sections.space_id = ?", spaceID)

	if statusID > 0 {
		baseQuery = baseQuery.Where("sections.status_id = ?", statusID)
	}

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
		sections.id,
		sections.slug,
		sections.status_id,
		sections.name,
		sections.description,
		sections.position,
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
		Group("sections.id").
		Order("sections.position ASC, sections.created_at DESC").
		Offset(offset).
		Limit(limit).
		Find(&data).Error; err != nil {
		return nil, 0, helper.TranslateDBError(err)
	}

	return data, totalCount, nil
}

func (r *PostgresRepository) GetByID(ctx context.Context, authID uint64, sectionID uint64) (*models.Section, error) {
	var data models.Section
	err := r.db.WithContext(ctx).
		Where(`sections.id = ? AND EXISTS (
			SELECT 1 FROM spaces
			WHERE spaces.id = sections.space_id
				AND spaces.active = true
				AND (spaces.created_by = ? OR EXISTS (
					SELECT 1 FROM space_members
					WHERE space_members.space_id = spaces.id
						AND space_members.auth_id = ?
						AND space_members.status_id = 2
				))
		)`, sectionID, authID, authID).
		First(&data).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, helper.TranslateDBError(err)
	}

	return &data, nil
}

func (r *PostgresRepository) GetBySlug(ctx context.Context, authID uint64, slug string) (*models.Section, error) {
	var data models.Section
	err := r.db.WithContext(ctx).
		Where(`sections.slug = ? AND EXISTS (
			SELECT 1 FROM spaces
			WHERE spaces.id = sections.space_id
				AND spaces.active = true
				AND (spaces.created_by = ? OR EXISTS (
					SELECT 1 FROM space_members
					WHERE space_members.space_id = spaces.id
						AND space_members.auth_id = ?
						AND space_members.status_id = 2
				))
		)`, slug, authID, authID).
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
	err := r.db.WithContext(ctx).
		Model(&models.Section{}).
		Select("id,space_id").
		Where(`sections.slug = ? AND EXISTS (
			SELECT 1 FROM spaces
			WHERE spaces.id = sections.space_id
				AND spaces.active = true
				AND (spaces.created_by = ? OR EXISTS (
					SELECT 1 FROM space_members
					WHERE space_members.space_id = spaces.id
						AND space_members.auth_id = ?
						AND space_members.status_id = 2
				))
		)`, slug, authID, authID).
		First(&data).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, helper.TranslateDBError(err)
	}

	return &data, nil
}

func (r *PostgresRepository) IsSpaceOwner(ctx context.Context, authID uint64, sectionID uint64) (bool, error) {
	var count int64
	if err := r.db.WithContext(ctx).Model(&models.Section{}).
		Joins("JOIN spaces ON spaces.id = sections.space_id").
		Where("sections.id = ? AND spaces.active = true AND spaces.created_by = ?", sectionID, authID).
		Count(&count).Error; err != nil {
		return false, helper.TranslateDBError(err)
	}

	return count > 0, nil
}

func (r *PostgresRepository) Create(ctx context.Context, section *models.Section) error {
	return helper.TranslateDBError(r.db.WithContext(ctx).Create(section).Error)
}

func (r *PostgresRepository) Update(ctx context.Context, sectionID uint64, data map[string]any) error {
	return helper.TranslateDBError(r.db.WithContext(ctx).
		Model(&models.Section{}).
		Where("id = ?", sectionID).
		Updates(data).Error)
}

func (r *PostgresRepository) TogleStatus(ctx context.Context, sectionID uint64, statusID uint64) error {
	return helper.TranslateDBError(r.db.WithContext(ctx).
		Model(&models.Section{}).
		Where("id = ?", sectionID).
		Update("status_id", statusID).Error)
}
