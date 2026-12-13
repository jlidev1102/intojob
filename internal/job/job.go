// Package job stores the job opportunities the user is tracking.
package job

import (
	"errors"
	"strings"
	"time"

	"gorm.io/gorm"
)

type Status string

const (
	StatusActive   Status = "active"
	StatusInactive Status = "inactive"
)

// Job is one job opportunity.
type Job struct {
	ID          uint      `json:"id" gorm:"primaryKey"`
	Title       string    `json:"title" gorm:"not null"`
	Employer    string    `json:"employer" gorm:"not null;index"`
	Description string    `json:"description"`
	Status      Status    `json:"status" gorm:"not null;default:active;index"`
	CreatedAt   time.Time `json:"createdAt"`
}

// CreateInput is the data the user supplies when creating a job.
type CreateInput struct {
	Title       string `json:"title"`
	Employer    string `json:"employer"`
	Description string `json:"description"`
}

var (
	ErrTitleRequired    = errors.New("job title is required")
	ErrEmployerRequired = errors.New("employer name is required")
	ErrNotFound         = errors.New("job not found")
)

// Service holds the job operations.
type Service struct{ db *gorm.DB }

func NewService(db *gorm.DB) *Service { return &Service{db: db} }

// Create validates and stores a new active job.
func (s *Service) Create(in CreateInput) (Job, error) {
	j := Job{
		Title:       strings.TrimSpace(in.Title),
		Employer:    strings.TrimSpace(in.Employer),
		Description: strings.TrimSpace(in.Description),
		Status:      StatusActive,
	}
	if j.Title == "" {
		return Job{}, ErrTitleRequired
	}
	if j.Employer == "" {
		return Job{}, ErrEmployerRequired
	}
	if err := s.db.Create(&j).Error; err != nil {
		return Job{}, err
	}
	return j, nil
}

// List returns jobs whose employer name contains query (case-insensitive),
// newest first. An empty query returns everything.
func (s *Service) List(query string) ([]Job, error) {
	jobs := []Job{}
	q := s.db.Order("created_at DESC, id DESC")
	if query = strings.TrimSpace(query); query != "" {
		esc := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(strings.ToLower(query))
		q = q.Where(`LOWER(employer) LIKE ? ESCAPE '\'`, "%"+esc+"%")
	}
	if err := q.Find(&jobs).Error; err != nil {
		return nil, err
	}
	return jobs, nil
}

// Archive marks a job inactive. Archiving an inactive job is a no-op.
func (s *Service) Archive(id uint) (Job, error) {
	var j Job
	if err := s.db.First(&j, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return Job{}, ErrNotFound
		}
		return Job{}, err
	}
	if j.Status != StatusInactive {
		j.Status = StatusInactive
		if err := s.db.Model(&j).Update("status", StatusInactive).Error; err != nil {
			return Job{}, err
		}
	}
	return j, nil
}
