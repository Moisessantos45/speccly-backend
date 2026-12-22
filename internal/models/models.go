package models

import (
	"mime/multipart"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Role struct {
	ID   uint64 `json:"id" gorm:"primaryKey"`
	Name string `json:"name" gorm:"size:100;not null"`

	CreatedAt time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}

type Auth struct {
	ID               uint64 `json:"id" gorm:"primaryKey"`
	Email            string `json:"email" gorm:"size:150;uniqueIndex;not null"`
	PasswordHash     string `json:"-" gorm:"size:255;not null"`
	TwoFactorSecret  string `json:"-" gorm:"size:26"`
	TwoFactorEnabled bool   `json:"two_factor_enabled" gorm:"default:false"`
	FirstSession     bool   `json:"first_session" gorm:"default:true"`
	FullProfile      bool   `json:"full_profile" gorm:"default:false"`
	EmailConfirmed   bool   `json:"email_confirmed" gorm:"default:false"`
	Active           bool   `json:"active" gorm:"default:true"`
	Token            string `json:"token" gorm:"-"`

	CreatedAt time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}

type File struct {
	ID       uint64 `json:"id" gorm:"primaryKey"`
	Slug     string `json:"slug" gorm:"unique;index"`
	Path     string `json:"-" gorm:"type:text;not null"`
	MimeType string `json:"mime_type" gorm:"not null"` // "image/jpeg",
	Size     int64  `json:"size" gorm:"not null"`      // en bytes}
	AuthorID uint64 `json:"author_id" gorm:"not null;index"`

	Url string `json:"url" gorm:"-"`

	CreatedAt time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt time.Time `json:"updated_at" gorm:"autoUpdateTime"`

	Author Auth `json:"-" gorm:"foreignKey:AuthorID"`
}

type UploadedFile struct {
	File     *multipart.FileHeader
	Size     int64
	MimeType string
}

type User struct {
	ID        uint64  `json:"id" gorm:"primaryKey"`
	AuthID    uint64  `json:"auth_id" gorm:"not null;uniqueIndex"`
	FirstName string  `json:"first_name" gorm:"size:100;not null"`
	LastName  string  `json:"last_name" gorm:"size:100;not null"`
	AvatarID  *uint64 `json:"avatar_id" gorm:"index"`

	CreatedAt time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt time.Time `json:"updated_at" gorm:"autoUpdateTime"`

	Auth   Auth  `json:"-" gorm:"foreignKey:AuthID"`
	Avatar *File `json:"avatar,omitempty" gorm:"foreignKey:AvatarID"`
}

type SpaceType struct {
	ID   uint64 `json:"id" gorm:"primaryKey"`
	Name string `json:"name" gorm:"size:30;not null;unique"`

	CreatedAt time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}

type Space struct {
	ID          uint64    `json:"id" gorm:"primaryKey"`
	Slug        uuid.UUID `json:"slug" gorm:"type:uuid;uniqueIndex;not null"`
	CreatedBy   uint64    `json:"created_by" gorm:"not null;index"`
	Name        string    `json:"name" gorm:"size:120;not null"`
	Description string    `json:"description" gorm:"type:text"`
	SpaceTypeID uint64    `json:"space_type_id" gorm:"not null;index"`
	Color       string    `json:"color" gorm:"size:20;not null;default:'#000000'"`
	Active      bool      `json:"active" gorm:"not null;default:true"`

	CreatedAt time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt time.Time `json:"updated_at" gorm:"autoUpdateTime"`

	CreatedByAuth Auth      `json:"-" gorm:"foreignKey:CreatedBy"`
	SpaceType     SpaceType `json:"-" gorm:"foreignKey:SpaceTypeID"`
}

type SpaceMemberStatus struct {
	ID   uint64 `json:"id" gorm:"primaryKey"`
	Name string `json:"name" gorm:"size:30;not null;unique"`

	CreatedAt time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}

type SpaceMember struct {
	ID       uint64 `json:"id" gorm:"primaryKey"`
	SpaceID  uint64 `json:"space_id" gorm:"not null;uniqueIndex:idx_space_member"`
	AuthID   uint64 `json:"auth_id" gorm:"not null;uniqueIndex:idx_space_member"`
	RoleID   uint64 `json:"role_id" gorm:"not null;index"`
	StatusID uint64 `json:"status_id" gorm:"not null;index"`

	JoinedAt time.Time `json:"joined_at" gorm:"autoCreateTime"`

	Space Space `json:"-" gorm:"foreignKey:SpaceID"`
	Auth  Auth  `json:"-" gorm:"foreignKey:AuthID"`
	Role  Role  `json:"-" gorm:"foreignKey:RoleID"`
}

type SpaceSectionStatus struct {
	ID   uint64 `json:"id" gorm:"primaryKey"`
	Name string `json:"name" gorm:"size:30;not null;unique"`

	CreatedAt time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}

type Section struct {
	ID          uint64    `json:"id" gorm:"primaryKey"`
	Slug        uuid.UUID `json:"slug" gorm:"type:uuid;uniqueIndex;not null"`
	SpaceID     uint64    `json:"space_id" gorm:"not null;index"`
	StatusID    uint64    `json:"status_id" gorm:"not null;index"`
	Name        string    `json:"name" gorm:"size:120;not null"`
	Description string    `json:"description" gorm:"type:text"`
	Position    int       `json:"position" gorm:"not null;default:0"`
	Color       string    `json:"color" gorm:"size:20;not null;default:'#000000'"`

	CreatedAt time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt time.Time `json:"updated_at" gorm:"autoUpdateTime"`

	Space              Space              `json:"-" gorm:"foreignKey:SpaceID"`
	SpaceSectionStatus SpaceSectionStatus `json:"-" gorm:"foreignKey:StatusID"`
}

type ExecutionMode struct {
	ID   uint64 `json:"id" gorm:"primaryKey"`
	Name string `json:"name" gorm:"size:20;not null;unique"`

	CreatedAt time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}

type TaskPriority struct {
	ID   uint64 `json:"id" gorm:"primaryKey"`
	Name string `json:"name" gorm:"size:20;not null;unique"`

	CreatedAt time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}

type Task struct {
	ID              uint64  `json:"id" gorm:"primaryKey"`
	SpaceID         uint64  `json:"space_id" gorm:"not null;index"`
	SectionID       *uint64 `json:"section_id" gorm:"index"`
	CreatedBy       uint64  `json:"created_by" gorm:"not null;index"`
	ExecutionModeID uint64  `json:"execution_mode_id" gorm:"not null;index"`

	Title       string `json:"title" gorm:"size:200;not null"`
	Description string `json:"description" gorm:"type:text;not null;default:''"`

	RequiresReview bool    `json:"requires_review" gorm:"not null;default:true"`
	PriorityID     uint64  `json:"priority_id" gorm:"not null;default:2;index"`
	DueDate        *string `json:"due_date" gorm:"size:20"`
	Color          string  `json:"color" gorm:"size:20;not null;default:'#000000'"`

	CreatedAt time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt time.Time `json:"updated_at" gorm:"autoUpdateTime"`

	Space         Space         `json:"-" gorm:"foreignKey:SpaceID"`
	Section       *Section      `json:"section,omitempty" gorm:"foreignKey:SectionID"`
	CreatedByAuth Auth          `json:"-" gorm:"foreignKey:CreatedBy"`
	ExecutionMode ExecutionMode `json:"execution_mode" gorm:"foreignKey:ExecutionModeID"`
	Priority      TaskPriority  `json:"priority" gorm:"foreignKey:PriorityID"`
}

type SubmissionStatus struct {
	ID   uint64 `json:"id" gorm:"primaryKey"`
	Name string `json:"name" gorm:"size:30;not null;unique"`

	CreatedAt time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}

type TaskSubmission struct {
	ID         uint64  `json:"id" gorm:"primaryKey"`
	TaskID     uint64  `json:"task_id" gorm:"not null;uniqueIndex:idx_task_assignee"`
	AssigneeID *uint64 `json:"assignee_id" gorm:"uniqueIndex:idx_task_assignee"`
	StatusID   uint64  `json:"status_id" gorm:"not null;index"`

	Content     string     `json:"content" gorm:"type:text;not null;default:''"`
	SubmittedAt *time.Time `json:"submitted_at"`
	ReviewedAt  *time.Time `json:"reviewed_at"`

	CreatedAt time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt time.Time `json:"updated_at" gorm:"autoUpdateTime"`

	Task     Task             `json:"-" gorm:"foreignKey:TaskID"`
	Assignee *Auth            `json:"-" gorm:"foreignKey:AssigneeID"`
	Status   SubmissionStatus `json:"status" gorm:"foreignKey:StatusID"`
}

type SubmissionMember struct {
	ID           uint64 `json:"id" gorm:"primaryKey"`
	SubmissionID uint64 `json:"submission_id" gorm:"not null;uniqueIndex:idx_submission_member"`
	AuthID       uint64 `json:"auth_id" gorm:"not null;uniqueIndex:idx_submission_member"`

	Submission TaskSubmission `json:"-" gorm:"foreignKey:SubmissionID"`
	Auth       Auth           `json:"-" gorm:"foreignKey:AuthID"`
}

type SubmissionComment struct {
	ID           uint64    `json:"id" gorm:"primaryKey"`
	SubmissionID uint64    `json:"submission_id" gorm:"not null;index"`
	AuthorID     uint64    `json:"author_id" gorm:"not null;index"`
	Content      string    `json:"content" gorm:"type:text;not null"`
	CreatedAt    time.Time `json:"created_at" gorm:"autoCreateTime"`

	Submission TaskSubmission `json:"-" gorm:"foreignKey:SubmissionID"`
	Author     Auth           `json:"-" gorm:"foreignKey:AuthorID"`
}

type SubmissionEvent struct {
	ID           uint64    `json:"id" gorm:"primaryKey"`
	SubmissionID uint64    `json:"submission_id" gorm:"not null;index"`
	ActorID      uint64    `json:"actor_id" gorm:"not null;index"`
	FromStatusID uint64    `json:"from_status_id" gorm:"not null;index"`
	ToStatusID   uint64    `json:"to_status_id" gorm:"not null;index"`
	CreatedAt    time.Time `json:"created_at" gorm:"autoCreateTime"`

	Submission TaskSubmission   `json:"-" gorm:"foreignKey:SubmissionID"`
	Actor      Auth             `json:"-" gorm:"foreignKey:ActorID"`
	FromStatus SubmissionStatus `json:"-" gorm:"foreignKey:FromStatusID"`
	ToStatus   SubmissionStatus `json:"-" gorm:"foreignKey:ToStatusID"`
}

func (s *Space) BeforeCreate(tx *gorm.DB) (err error) {
	newUUID, err := uuid.NewV7()
	if err != nil {
		return err
	}
	s.Slug = newUUID
	return nil
}

func (s *Section) BeforeCreate(tx *gorm.DB) (err error) {
	newUUID, err := uuid.NewV7()
	if err != nil {
		return err
	}
	s.Slug = newUUID
	return nil
}

var Models = []any{
	&Role{},
	&Auth{},
	&File{},
	&User{},
	&SpaceType{},
	&Space{},
	&SpaceMemberStatus{},
	&SpaceMember{},
	&Section{},
	&ExecutionMode{},
	&TaskPriority{},
	&Task{},
	&SubmissionStatus{},
	&TaskSubmission{},
	&SubmissionMember{},
	&SubmissionComment{},
	&SubmissionEvent{},
}
