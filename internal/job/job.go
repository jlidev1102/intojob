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
	Salary      string    `json:"salary"`
	Status      Status    `json:"status" gorm:"not null;default:active;index"`
	CreatedAt   time.Time `json:"createdAt"`

	// Skills are what the posting requires. YearsExperience on each skill is
	// the years required for that skill; a general "N years of ..." requirement
	// is stored as its own skill.
	Skills []JobSkill `json:"skills" gorm:"constraint:OnDelete:CASCADE"`
}

// JobSkill is one requirement of a job.
type JobSkill struct {
	ID              uint   `json:"id" gorm:"primaryKey"`
	JobID           uint   `json:"-" gorm:"not null;index"`
	Name            string `json:"name" gorm:"not null"`
	YearsExperience *int   `json:"yearsExperience"` // nil = not stated
}

// SkillInput is a skill the user supplies when creating a job.
type SkillInput struct {
	Name            string `json:"name"`
	YearsExperience *int   `json:"yearsExperience"`
}

const (
	// MaxSkills is the most skills kept per job; extras are dropped.
	MaxSkills = 30
	maxYears  = 60
)

// CreateInput is the data the user supplies when creating a job.
type CreateInput struct {
	Title       string       `json:"title"`
	Employer    string       `json:"employer"`
	Description string       `json:"description"`
	Salary      string       `json:"salary"`
	Skills      []SkillInput `json:"skills"`
}

var (
	ErrTitleRequired    = errors.New("job title is required")
	ErrEmployerRequired = errors.New("employer name is required")
	ErrInvalidYears     = errors.New("years of experience must be between 0 and 60")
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
		Salary:      strings.TrimSpace(in.Salary),
		Status:      StatusActive,
	}
	if j.Title == "" {
		return Job{}, ErrTitleRequired
	}
	if j.Employer == "" {
		return Job{}, ErrEmployerRequired
	}
	skills, err := cleanSkills(in.Skills)
	if err != nil {
		return Job{}, err
	}
	j.Skills = skills
	// GORM saves the job and its skills in one transaction.
	if err := s.db.Create(&j).Error; err != nil {
		return Job{}, err
	}
	return j, nil
}

// cleanSkills trims names, drops blanks and case-insensitive duplicates (the
// first wins), validates years, and keeps at most MaxSkills.
func cleanSkills(in []SkillInput) ([]JobSkill, error) {
	out := []JobSkill{}
	seen := map[string]bool{}
	for _, sk := range in {
		name := strings.TrimSpace(sk.Name)
		if name == "" {
			continue
		}
		if y := sk.YearsExperience; y != nil && (*y < 0 || *y > maxYears) {
			return nil, ErrInvalidYears
		}
		key := strings.ToLower(name)
		if seen[key] || len(out) >= MaxSkills {
			continue
		}
		seen[key] = true
		out = append(out, JobSkill{Name: name, YearsExperience: sk.YearsExperience})
	}
	return out, nil
}

// withSkills loads each job's skills in insertion order.
func withSkills(db *gorm.DB) *gorm.DB {
	return db.Preload("Skills", func(db *gorm.DB) *gorm.DB { return db.Order("id") })
}

// List returns jobs whose employer name contains query (case-insensitive),
// newest first. An empty query returns everything.
func (s *Service) List(query string) ([]Job, error) {
	jobs := []Job{}
	q := withSkills(s.db).Order("created_at DESC, id DESC")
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
	if err := withSkills(s.db).First(&j, id).Error; err != nil {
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
