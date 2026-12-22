package tasks

import (
	"context"
	"encoding/json"
	"errors"
	"speccly/internal/models"
	"speccly/internal/shared/helper"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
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

func (r *PostgresRepository) GetAllExecutionModes(ctx context.Context) ([]models.ExecutionMode, error) {
	var data []models.ExecutionMode
	if err := r.db.WithContext(ctx).Order("id ASC").Find(&data).Error; err != nil {
		return nil, helper.TranslateDBError(err)
	}
	return data, nil
}

func (r *PostgresRepository) GetAllSubmissionStatus(ctx context.Context) ([]models.SubmissionStatus, error) {
	var data []models.SubmissionStatus
	if err := r.db.WithContext(ctx).Order("id ASC").Find(&data).Error; err != nil {
		return nil, helper.TranslateDBError(err)
	}
	return data, nil
}

func (r *PostgresRepository) GetAllPriorities(ctx context.Context) ([]models.TaskPriority, error) {
	var data []models.TaskPriority
	if err := r.db.WithContext(ctx).Order("id ASC").Find(&data).Error; err != nil {
		return nil, helper.TranslateDBError(err)
	}
	return data, nil
}

func queryTaskSubmissionItems(baseQuery *gorm.DB, offset int, limit int) ([]Item, int64, error) {
	var totalCount int64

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
		tasks.id AS id,
		COALESCE(sections.slug::text, '') AS section_slug,
		task_submissions.id AS submission_id,
		execution_modes.name AS execution_mode_name,
		task_submissions.assignee_id,
		task_submissions.status_id,
		submission_statuses.name AS status_name,
		tasks.title,
		tasks.description,
		tasks.priority_id,
		COALESCE(task_priorities.name, '') AS priority_name,
		CASE
			WHEN tasks.execution_mode_id = 1 THEN COALESCE(u_assignee.first_name, a_assignee.email, '')
			ELSE COALESCE(STRING_AGG(DISTINCT COALESCE(u_mem.first_name, a_mem.email), ', '), '')
		END AS assignee_name,
		tasks.due_date
	`).
		Joins("JOIN execution_modes ON execution_modes.id = tasks.execution_mode_id").
		Joins("LEFT JOIN task_priorities ON task_priorities.id = tasks.priority_id").
		Joins("LEFT JOIN sections ON sections.id = tasks.section_id").
		Joins("LEFT JOIN submission_statuses ON submission_statuses.id = task_submissions.status_id").
		Joins("LEFT JOIN users u_assignee ON u_assignee.auth_id = task_submissions.assignee_id").
		Joins("LEFT JOIN auths a_assignee ON a_assignee.id = task_submissions.assignee_id").
		Joins("LEFT JOIN submission_members sm ON sm.submission_id = task_submissions.id").
		Joins("LEFT JOIN users u_mem ON u_mem.auth_id = sm.auth_id").
		Joins("LEFT JOIN auths a_mem ON a_mem.id = sm.auth_id").
		Group("task_submissions.id, tasks.id, u_assignee.first_name, a_assignee.email,sections.slug,execution_modes.name,submission_statuses.name,task_priorities.name").
		Order("tasks.created_at DESC, task_submissions.id ASC").
		Offset(offset).
		Limit(limit).
		Find(&data).Error; err != nil {
		return nil, 0, helper.TranslateDBError(err)
	}

	return data, totalCount, nil
}

func (r *PostgresRepository) GetAll(ctx context.Context, spaceID uint64, offset int, limit int, sectionID uint64, memberAuthID uint64, statusID uint64, priorityID uint64) ([]Item, int64, error) {
	baseQuery := r.db.WithContext(ctx).Model(&models.TaskSubmission{}).
		Joins("JOIN tasks ON tasks.id = task_submissions.task_id").
		Where("tasks.space_id = ?", spaceID)

	if sectionID > 0 {
		baseQuery = baseQuery.Where("tasks.section_id = ?", sectionID)
	}
	if statusID > 0 {
		baseQuery = baseQuery.Where("task_submissions.status_id = ?", statusID)
	}
	if priorityID > 0 {
		baseQuery = baseQuery.Where("tasks.priority_id = ?", priorityID)
	}
	if memberAuthID > 0 {
		baseQuery = baseQuery.Where(
			"(task_submissions.assignee_id = ? OR EXISTS (SELECT 1 FROM submission_members sm_f WHERE sm_f.submission_id = task_submissions.id AND sm_f.auth_id = ?))",
			memberAuthID, memberAuthID,
		)
	}

	return queryTaskSubmissionItems(baseQuery, offset, limit)
}

func (r *PostgresRepository) GetAllBySectionID(ctx context.Context, sectionID uint64, authID uint64, isManager bool, offset int, limit int, memberAuthID uint64, statusID uint64, priorityID uint64) ([]Item, int64, error) {
	baseQuery := r.db.WithContext(ctx).Model(&models.TaskSubmission{}).
		Joins("JOIN tasks ON tasks.id = task_submissions.task_id").
		Where("tasks.section_id = ?", sectionID)

	if statusID > 0 {
		baseQuery = baseQuery.Where("task_submissions.status_id = ?", statusID)
	}
	if priorityID > 0 {
		baseQuery = baseQuery.Where("tasks.priority_id = ?", priorityID)
	}

	if isManager {
		if memberAuthID > 0 {
			baseQuery = baseQuery.Where(
				"(task_submissions.assignee_id = ? OR EXISTS (SELECT 1 FROM submission_members sm_f WHERE sm_f.submission_id = task_submissions.id AND sm_f.auth_id = ?))",
				memberAuthID, memberAuthID,
			)
		}
	} else {
		baseQuery = baseQuery.Where(
			"(task_submissions.assignee_id = ? OR EXISTS (SELECT 1 FROM submission_members sm_f WHERE sm_f.submission_id = task_submissions.id AND sm_f.auth_id = ?))",
			authID, authID,
		)
		baseQuery = baseQuery.Where(
			"(task_submissions.status_id != ? OR (tasks.requires_review = false AND tasks.created_by = ?))",
			StatusCancelled, authID,
		)
	}

	return queryTaskSubmissionItems(baseQuery, offset, limit)
}

func (r *PostgresRepository) GetTaskByID(ctx context.Context, authID uint64, taskID uint64) (*models.Task, error) {
	var task models.Task
	err := r.db.WithContext(ctx).
		Model(&models.Task{}).
		Preload("ExecutionMode").
		Preload("Priority").
		Preload("Section").
		Joins("JOIN spaces s ON s.id = tasks.space_id").
		Where("tasks.id = ? AND s.active = TRUE AND (s.created_by = ? OR EXISTS (SELECT 1 FROM space_members WHERE space_id = s.id AND auth_id = ? AND status_id = 2))", taskID, authID, authID).
		First(&task).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, helper.TranslateDBError(err)
	}
	return &task, nil
}

func (r *PostgresRepository) GetSummaryTaskByID(ctx context.Context, authID uint64, taskID uint64) (*Summary, error) {
	var task Summary
	err := r.db.WithContext(ctx).
		Model(&models.Task{}).
		Select("tasks.id, tasks.space_id, tasks.execution_mode_id").
		Joins("JOIN spaces s ON s.id = tasks.space_id").
		Where("tasks.id = ? AND s.active = TRUE AND (s.created_by = ? OR EXISTS (SELECT 1 FROM space_members WHERE space_id = s.id AND auth_id = ? AND status_id = 2))", taskID, authID, authID).
		First(&task).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, helper.TranslateDBError(err)
	}
	return &task, nil
}

func (r *PostgresRepository) SectionBelongsToSpace(ctx context.Context, sectionID uint64, spaceID uint64) (bool, error) {
	var count int64
	if err := r.db.WithContext(ctx).Model(&models.Section{}).
		Where("id = ? AND space_id = ?", sectionID, spaceID).
		Count(&count).Error; err != nil {
		return false, helper.TranslateDBError(err)
	}
	return count > 0, nil
}

func (r *PostgresRepository) CreateTask(ctx context.Context, task *models.Task) error {
	return helper.TranslateDBError(r.db.WithContext(ctx).Create(task).Error)
}

func (r *PostgresRepository) UpdateTask(ctx context.Context, taskID uint64, data map[string]any) error {
	return helper.TranslateDBError(r.db.WithContext(ctx).
		Model(&models.Task{}).
		Where("id = ?", taskID).
		Updates(data).Error)
}

func (r *PostgresRepository) CreateSubmission(ctx context.Context, sub *models.TaskSubmission) error {
	return helper.TranslateDBError(r.db.WithContext(ctx).Create(sub).Error)
}

func (r *PostgresRepository) GetTaskSubmissions(ctx context.Context, taskID uint64, authID uint64, isManager bool) ([]SubmissionDetail, error) {
	q := r.db.WithContext(ctx).Table("task_submissions").
		Select(`
			task_submissions.id,
			task_submissions.task_id,
			task_submissions.assignee_id,
			task_submissions.status_id,
			task_submissions.content,
			task_submissions.submitted_at,
			task_submissions.reviewed_at,
			COALESCE(
				(
					SELECT jsonb_agg(sm.auth_id ORDER BY sm.id ASC)
					FROM submission_members sm
					WHERE sm.submission_id = task_submissions.id
				),
				'[]'::jsonb
			) AS member_ids_raw
		`).
		Joins("JOIN tasks ON tasks.id = task_submissions.task_id").
		Where("task_submissions.task_id = ?", taskID)

	if !isManager {
		q = q.Where(
			"(task_submissions.assignee_id = ? OR EXISTS (SELECT 1 FROM submission_members sm_f WHERE sm_f.submission_id = task_submissions.id AND sm_f.auth_id = ?))",
			authID, authID,
		).Where(
			"(task_submissions.status_id != ? OR (tasks.requires_review = false AND tasks.created_by = ?))",
			StatusCancelled, authID,
		)
	}

	var subs []SubmissionDetail
	if err := q.Order("task_submissions.id ASC").Find(&subs).Error; err != nil {
		return nil, helper.TranslateDBError(err)
	}

	for i := range subs {
		if len(subs[i].MemberIDsRaw) > 0 {
			if err := json.Unmarshal(subs[i].MemberIDsRaw, &subs[i].MemberIDs); err != nil {
				return nil, err
			}
		}
	}

	return subs, nil
}

func (r *PostgresRepository) GetSubmissionByTaskAndAssignee(ctx context.Context, taskID uint64, assigneeID uint64) (*SubmissionStatusSummary, error) {
	var sub SubmissionStatusSummary
	err := r.db.WithContext(ctx).
		Model(&models.TaskSubmission{}).
		Select("id, status_id").
		Where("task_id = ? AND assignee_id = ?", taskID, assigneeID).
		First(&sub).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, helper.TranslateDBError(err)
	}
	return &sub, nil
}

func (r *PostgresRepository) GetCollaborativeSubmissionByTaskID(ctx context.Context, taskID uint64) (uint64, error) {
	var id uint64
	err := r.db.WithContext(ctx).
		Model(&models.TaskSubmission{}).
		Select("id").
		Where("task_id = ? AND assignee_id IS NULL", taskID).
		Take(&id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return 0, nil
		}
		return 0, helper.TranslateDBError(err)
	}
	return id, nil
}

func (r *PostgresRepository) GetSubmissionWithTask(ctx context.Context, submissionID uint64) (*SubmissionSummary, error) {
	var sub SubmissionSummary
	err := r.db.WithContext(ctx).
		Model(&models.TaskSubmission{}).
		Select("task_submissions.id,task_submissions.assignee_id,tasks.space_id,tasks.execution_mode_id,task_submissions.status_id,tasks.requires_review").
		Joins("JOIN tasks ON tasks.id = task_submissions.task_id").
		Joins("JOIN spaces s ON s.id = tasks.space_id").
		Where("task_submissions.id = ? AND s.active = TRUE", submissionID).
		First(&sub).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, helper.TranslateDBError(err)
	}
	return &sub, nil
}

func (r *PostgresRepository) UpdateSubmissionStatus(ctx context.Context, submissionID uint64, statusID uint64, submittedAt *time.Time, reviewedAt *time.Time) error {
	updates := map[string]any{
		"status_id": statusID,
	}
	if submittedAt != nil {
		updates["submitted_at"] = submittedAt
	}
	if reviewedAt != nil {
		updates["reviewed_at"] = reviewedAt
	}

	return helper.TranslateDBError(r.db.WithContext(ctx).
		Model(&models.TaskSubmission{}).
		Where("id = ?", submissionID).
		Updates(updates).Error)
}

func (r *PostgresRepository) UpdateSubmissionContent(ctx context.Context, submissionID uint64, content string) error {
	return helper.TranslateDBError(r.db.WithContext(ctx).
		Model(&models.TaskSubmission{}).
		Where("id = ?", submissionID).
		Update("content", content).Error)
}

func (r *PostgresRepository) CancelIndividualSubmissions(ctx context.Context, taskID uint64, assigneeIDs []uint64) error {
	return helper.TranslateDBError(r.db.WithContext(ctx).
		Model(&models.TaskSubmission{}).
		Where("task_id = ? AND assignee_id IN ?", taskID, assigneeIDs).
		Update("status_id", StatusCancelled).Error)
}

func (r *PostgresRepository) AddSubmissionMembers(ctx context.Context, submissionID uint64, authIDs []uint64) error {
	rows := make([]models.SubmissionMember, 0, len(authIDs))
	for _, id := range authIDs {
		rows = append(rows, models.SubmissionMember{
			SubmissionID: submissionID,
			AuthID:       id,
		})
	}
	return helper.TranslateDBError(r.db.WithContext(ctx).
		Clauses(clause.OnConflict{DoNothing: true}).
		Create(&rows).Error)
}

func (r *PostgresRepository) RemoveSubmissionMembers(ctx context.Context, submissionID uint64, authIDs []uint64) error {
	return helper.TranslateDBError(r.db.WithContext(ctx).
		Where("submission_id = ? AND auth_id IN ?", submissionID, authIDs).
		Delete(&models.SubmissionMember{}).Error)
}

func (r *PostgresRepository) IsSubmissionMember(ctx context.Context, submissionID uint64, authID uint64) (bool, error) {
	var count int64
	if err := r.db.WithContext(ctx).Model(&models.SubmissionMember{}).
		Where("submission_id = ? AND auth_id = ?", submissionID, authID).
		Count(&count).Error; err != nil {
		return false, helper.TranslateDBError(err)
	}
	return count > 0, nil
}

func (r *PostgresRepository) CreateComment(ctx context.Context, comment *models.SubmissionComment) error {
	return helper.TranslateDBError(r.db.WithContext(ctx).Create(comment).Error)
}

func (r *PostgresRepository) GetCommentsBySubmissionID(ctx context.Context, submissionID uint64) ([]CommentItem, error) {
	var items []CommentItem
	if err := r.db.WithContext(ctx).Model(&models.SubmissionComment{}).
		Select(`
			submission_comments.id,
			submission_comments.submission_id,
			submission_comments.author_id,
			COALESCE(users.first_name, auths.email, '') AS author_name,
			submission_comments.content,
			submission_comments.created_at
		`).
		Joins("LEFT JOIN users ON users.auth_id = submission_comments.author_id").
		Joins("LEFT JOIN auths ON auths.id = submission_comments.author_id").
		Where("submission_comments.submission_id = ?", submissionID).
		Order("submission_comments.created_at ASC, submission_comments.id ASC").
		Find(&items).Error; err != nil {
		return nil, helper.TranslateDBError(err)
	}

	return items, nil
}

func (r *PostgresRepository) CreateSubmissionEvent(ctx context.Context, event *models.SubmissionEvent) error {
	return helper.TranslateDBError(r.db.WithContext(ctx).Create(event).Error)
}

func (r *PostgresRepository) GetSubmissionEvents(ctx context.Context, submissionID uint64) ([]SubmissionEventItem, error) {
	var items []SubmissionEventItem
	if err := r.db.WithContext(ctx).Model(&models.SubmissionEvent{}).
		Select(`
			submission_events.id,
			submission_events.submission_id,
			submission_events.actor_id,
			COALESCE(users.first_name, auths.email, '') AS actor_name,
			submission_events.from_status_id,
			COALESCE(fs.name, '') AS from_status_name,
			submission_events.to_status_id,
			COALESCE(ts.name, '') AS to_status_name,
			submission_events.created_at
		`).
		Joins("LEFT JOIN users ON users.auth_id = submission_events.actor_id").
		Joins("LEFT JOIN auths ON auths.id = submission_events.actor_id").
		Joins("LEFT JOIN submission_statuses fs ON fs.id = submission_events.from_status_id").
		Joins("LEFT JOIN submission_statuses ts ON ts.id = submission_events.to_status_id").
		Where("submission_events.submission_id = ?", submissionID).
		Order("submission_events.created_at ASC, submission_events.id ASC").
		Find(&items).Error; err != nil {
		return nil, helper.TranslateDBError(err)
	}

	return items, nil
}

func (r *PostgresRepository) GetCalendar(ctx context.Context, spaceID uint64, authID uint64, isManager bool, filter CalendarFilter) ([]CalendarItem, error) {
	q := r.db.WithContext(ctx).Table("task_submissions").
		Select(`
			tasks.id AS id,
			task_submissions.id AS submission_id,
			tasks.section_id,
			COALESCE(sections.slug::text, '') AS section_slug,
			COALESCE(sections.name, '') AS section_name,
			tasks.execution_mode_id,
			task_submissions.status_id,
			tasks.title,
			tasks.priority_id,
			COALESCE(task_priorities.name, '') AS priority_name,
			tasks.color,
			tasks.due_date,
			CASE
				WHEN tasks.execution_mode_id = 1 THEN task_submissions.assignee_id
				ELSE NULL
			END AS assignee_id,
			CASE
				WHEN tasks.execution_mode_id = 1 AND task_submissions.assignee_id IS NOT NULL
				THEN COALESCE(NULLIF(TRIM(CONCAT(COALESCE(u_assignee.first_name, ''), ' ', COALESCE(u_assignee.last_name, ''))), ''), a_assignee.email, '')
				ELSE NULL
			END AS assignee_name,
			CASE
				WHEN tasks.execution_mode_id = 1 AND task_submissions.assignee_id IS NOT NULL
				THEN jsonb_build_array(
					jsonb_build_object(
						'auth_id', task_submissions.assignee_id,
						'name', COALESCE(NULLIF(TRIM(CONCAT(COALESCE(u_assignee.first_name, ''), ' ', COALESCE(u_assignee.last_name, ''))), ''), a_assignee.email, '')
					)
				)
				ELSE COALESCE(
					(
						SELECT jsonb_agg(
							jsonb_build_object(
								'auth_id', sm.auth_id,
								'name', COALESCE(NULLIF(TRIM(CONCAT(COALESCE(u_m.first_name, ''), ' ', COALESCE(u_m.last_name, ''))), ''), a_m.email, '')
							)
							ORDER BY sm.id ASC
						)
						FROM submission_members sm
						LEFT JOIN users u_m ON u_m.auth_id = sm.auth_id
						LEFT JOIN auths a_m ON a_m.id = sm.auth_id
						WHERE sm.submission_id = task_submissions.id
					),
					'[]'::jsonb
				)
			END AS members_raw
		`).
		Joins("JOIN tasks ON tasks.id = task_submissions.task_id").
		Joins("LEFT JOIN task_priorities ON task_priorities.id = tasks.priority_id").
		Joins("LEFT JOIN sections ON sections.id = tasks.section_id").
		Joins("LEFT JOIN users u_assignee ON u_assignee.auth_id = task_submissions.assignee_id").
		Joins("LEFT JOIN auths a_assignee ON a_assignee.id = task_submissions.assignee_id").
		Where("tasks.space_id = ? AND tasks.due_date IS NOT NULL AND tasks.due_date <> '' AND tasks.due_date >= ? AND tasks.due_date <= ?", spaceID, filter.StartDate, filter.EndDate)

	if filter.SectionID > 0 {
		q = q.Where("tasks.section_id = ?", filter.SectionID)
	}

	if filter.PriorityID > 0 {
		q = q.Where("tasks.priority_id = ?", filter.PriorityID)
	}

	if filter.Search != "" {
		q = q.Where("tasks.title ILIKE ?", "%"+filter.Search+"%")
	}

	if filter.StatusID > 0 {
		q = q.Where("task_submissions.status_id = ?", filter.StatusID)
	} else {
		q = q.Where("task_submissions.status_id != ?", StatusCancelled)
	}

	if isManager {
		if filter.AssigneeID > 0 {
			q = q.Where(
				"(task_submissions.assignee_id = ? OR EXISTS (SELECT 1 FROM submission_members sm_f WHERE sm_f.submission_id = task_submissions.id AND sm_f.auth_id = ?))",
				filter.AssigneeID, filter.AssigneeID,
			)
		}
	} else {
		q = q.Where(
			"(task_submissions.assignee_id = ? OR EXISTS (SELECT 1 FROM submission_members sm_f WHERE sm_f.submission_id = task_submissions.id AND sm_f.auth_id = ?))",
			authID, authID,
		)
		if filter.StatusID == StatusCancelled {
			q = q.Where("tasks.requires_review = false AND tasks.created_by = ?", authID)
		}
	}

	var items []CalendarItem
	if err := q.Order("tasks.due_date ASC, task_submissions.id ASC").Find(&items).Error; err != nil {
		return nil, helper.TranslateDBError(err)
	}

	for i := range items {
		if len(items[i].MembersRaw) == 0 {
			items[i].Members = []CalendarMember{}
			continue
		}
		if err := json.Unmarshal(items[i].MembersRaw, &items[i].Members); err != nil {
			return nil, err
		}
	}

	return items, nil
}
