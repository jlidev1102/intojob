// Package job stores the job opportunities the user is tracking.
package job

import (
	"errors"
	"fmt"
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

	// InterviewSteps are the stages of the interview, in order.
	InterviewSteps []InterviewStep `json:"interviewSteps" gorm:"constraint:OnDelete:CASCADE"`
}

// InterviewStep is one stage of a job's interview process.
type InterviewStep struct {
	ID       uint   `json:"id" gorm:"primaryKey"`
	JobID    uint   `json:"-" gorm:"not null;index"`
	Position int    `json:"position" gorm:"not null"`
	Name     string `json:"name" gorm:"not null"`
	Details  string `json:"details"`
	Done     bool   `json:"done" gorm:"not null;default:false"`
}

// StepInput is an interview step the user supplies.
type StepInput struct {
	Name    string `json:"name"`
	Details string `json:"details"`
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
	// MaxSteps is the most interview steps kept per job; extras are dropped.
	MaxSteps = 10
	maxYears = 60
)

// CreateInput is the data the user supplies when creating a job.
type CreateInput struct {
	Title       string       `json:"title"`
	Employer    string       `json:"employer"`
	Description string       `json:"description"`
	Salary      string       `json:"salary"`
	Skills      []SkillInput `json:"skills"`

	InterviewSteps []StepInput `json:"interviewSteps"`
}

var (
	ErrTitleRequired    = errors.New("job title is required")
	ErrEmployerRequired = errors.New("employer name is required")
	ErrInvalidYears     = errors.New("years of experience must be between 0 and 60")
	ErrNotFound         = errors.New("job not found")

	ErrStepNameRequired = errors.New("step name is required")
	ErrTooManySteps     = fmt.Errorf("a job can have at most %d interview steps", MaxSteps)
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
	j.InterviewSteps = cleanSteps(in.InterviewSteps)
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

// cleanSteps trims text, drops steps with a blank name, keeps the given order
// (duplicate names are allowed: two rounds can share one), keeps at most
// MaxSteps, and numbers the positions from 0.
func cleanSteps(in []StepInput) []InterviewStep {
	out := []InterviewStep{}
	for _, st := range in {
		name := strings.TrimSpace(st.Name)
		if name == "" {
			continue
		}
		if len(out) >= MaxSteps {
			break
		}
		out = append(out, InterviewStep{Position: len(out), Name: name, Details: strings.TrimSpace(st.Details)})
	}
	return out
}

// withChildren loads each job's skills in insertion order and its interview
// steps in position order.
func withChildren(db *gorm.DB) *gorm.DB {
	return db.
		Preload("Skills", func(db *gorm.DB) *gorm.DB { return db.Order("id") }).
		Preload("InterviewSteps", func(db *gorm.DB) *gorm.DB { return db.Order("position, id") })
}

// List returns jobs whose employer name contains query (case-insensitive),
// newest first. An empty query returns everything.
func (s *Service) List(query string) ([]Job, error) {
	jobs := []Job{}
	q := withChildren(s.db).Order("created_at DESC, id DESC")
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
	if err := withChildren(s.db).First(&j, id).Error; err != nil {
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

// load returns one job with its skills and interview steps.
func (s *Service) load(id uint) (Job, error) {
	var j Job
	if err := withChildren(s.db).First(&j, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return Job{}, ErrNotFound
		}
		return Job{}, err
	}
	return j, nil
}

// findStep returns one interview step, or ErrNotFound.
func (s *Service) findStep(id uint) (InterviewStep, error) {
	var st InterviewStep
	if err := s.db.First(&st, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return InterviewStep{}, ErrNotFound
		}
		return InterviewStep{}, err
	}
	return st, nil
}

// SetStepDone ticks or unticks one interview step, in any order, and returns
// the step's job.
func (s *Service) SetStepDone(stepID uint, done bool) (Job, error) {
	st, err := s.findStep(stepID)
	if err != nil {
		return Job{}, err
	}
	// Update by column name so that false is written, not skipped as a zero value.
	if err := s.db.Model(&st).Update("done", done).Error; err != nil {
		return Job{}, err
	}
	return s.load(st.JobID)
}

// AddStep appends a not-done interview step after the job's last one and
// returns the updated job.
func (s *Service) AddStep(jobID uint, in StepInput) (Job, error) {
	name := strings.TrimSpace(in.Name)
	if name == "" {
		return Job{}, ErrStepNameRequired
	}
	err := s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Select("id").First(&Job{}, jobID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrNotFound
			}
			return err
		}
		var count int64
		var maxPos *int
		if err := tx.Model(&InterviewStep{}).Where("job_id = ?", jobID).Count(&count).Error; err != nil {
			return err
		}
		if count >= MaxSteps {
			return ErrTooManySteps
		}
		if err := tx.Model(&InterviewStep{}).Where("job_id = ?", jobID).Select("MAX(position)").Scan(&maxPos).Error; err != nil {
			return err
		}
		next := 0
		if maxPos != nil {
			next = *maxPos + 1
		}
		return tx.Create(&InterviewStep{JobID: jobID, Position: next, Name: name, Details: strings.TrimSpace(in.Details)}).Error
	})
	if err != nil {
		return Job{}, err
	}
	return s.load(jobID)
}

// UpdateStep changes a step's name and details. Whether it is done and where it
// sits in the order are left alone. It returns the step's job.
func (s *Service) UpdateStep(stepID uint, in StepInput) (Job, error) {
	name := strings.TrimSpace(in.Name)
	if name == "" {
		return Job{}, ErrStepNameRequired
	}
	st, err := s.findStep(stepID)
	if err != nil {
		return Job{}, err
	}
	// A map writes every listed column, including an emptied details field.
	if err := s.db.Model(&st).Updates(map[string]any{"name": name, "details": strings.TrimSpace(in.Details)}).Error; err != nil {
		return Job{}, err
	}
	return s.load(st.JobID)
}

// DeleteStep removes one interview step and returns its job. The other steps
// keep their order; the gap in positions is harmless because reads sort by
// position and AddStep goes after the highest one.
func (s *Service) DeleteStep(stepID uint) (Job, error) {
	st, err := s.findStep(stepID)
	if err != nil {
		return Job{}, err
	}
	if err := s.db.Delete(&st).Error; err != nil {
		return Job{}, err
	}
	return s.load(st.JobID)
}
