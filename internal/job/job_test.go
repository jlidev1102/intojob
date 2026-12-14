package job

import (
	"errors"
	"fmt"
	"path/filepath"
	"testing"

	"github.com/injob/app/internal/database"
	"gorm.io/gorm"
)

func newService(t *testing.T) *Service {
	t.Helper()
	db, err := database.Open(filepath.Join(t.TempDir(), "t.db"), &Job{}, &JobSkill{}, &InterviewStep{})
	if err != nil {
		t.Fatal(err)
	}
	return NewService(db)
}

func TestCreateValidatesAndDefaultsActive(t *testing.T) {
	s := newService(t)
	if _, err := s.Create(CreateInput{Employer: "Acme"}); err != ErrTitleRequired {
		t.Fatalf("got %v", err)
	}
	if _, err := s.Create(CreateInput{Title: "Dev", Employer: "  "}); err != ErrEmployerRequired {
		t.Fatalf("got %v", err)
	}
	j, err := s.Create(CreateInput{Title: " Dev ", Employer: " Acme "})
	if err != nil {
		t.Fatal(err)
	}
	if j.Status != StatusActive || j.Title != "Dev" || j.Employer != "Acme" || j.CreatedAt.IsZero() {
		t.Fatalf("unexpected job %+v", j)
	}
}

func TestArchive(t *testing.T) {
	s := newService(t)
	j, _ := s.Create(CreateInput{Title: "Dev", Employer: "Acme"})
	got, err := s.Archive(j.ID)
	if err != nil || got.Status != StatusInactive {
		t.Fatalf("got %+v, %v", got, err)
	}
	if _, err := s.Archive(j.ID); err != nil { // idempotent
		t.Fatal(err)
	}
	if _, err := s.Archive(999); err != ErrNotFound {
		t.Fatalf("got %v", err)
	}
}

func TestListSearchesEmployer(t *testing.T) {
	s := newService(t)
	s.Create(CreateInput{Title: "A", Employer: "Acme Corp"})
	s.Create(CreateInput{Title: "B", Employer: "Globex"})
	s.Create(CreateInput{Title: "C", Employer: "100%_Real"})

	all, _ := s.List("")
	if len(all) != 3 || all[0].Title != "C" {
		t.Fatalf("expected 3 newest-first, got %+v", all)
	}
	got, _ := s.List("ACME")
	if len(got) != 1 || got[0].Employer != "Acme Corp" {
		t.Fatalf("got %+v", got)
	}
	if got, _ := s.List("%"); len(got) != 1 { // wildcard is literal
		t.Fatalf("got %+v", got)
	}
}

func intp(n int) *int { return &n }

func TestCreateStoresSalaryAndSkills(t *testing.T) {
	s := newService(t)
	j, err := s.Create(CreateInput{
		Title: "Dev", Employer: "Acme", Salary: " $150k ",
		Skills: []SkillInput{
			{Name: " Go ", YearsExperience: intp(5)},
			{Name: "Kubernetes"},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if j.Salary != "$150k" || len(j.Skills) != 2 {
		t.Fatalf("unexpected job %+v", j)
	}
	if j.Skills[0].Name != "Go" || j.Skills[0].YearsExperience == nil || *j.Skills[0].YearsExperience != 5 {
		t.Fatalf("unexpected skill %+v", j.Skills[0])
	}
	if j.Skills[1].YearsExperience != nil {
		t.Fatalf("years should be nil, got %v", *j.Skills[1].YearsExperience)
	}
}

func TestSkillsAreCleaned(t *testing.T) {
	s := newService(t)
	in := []SkillInput{{Name: "  "}, {Name: "Go", YearsExperience: intp(3)}, {Name: "GO", YearsExperience: intp(9)}}
	for i := 0; i < 40; i++ {
		in = append(in, SkillInput{Name: fmt.Sprintf("skill-%d", i)})
	}
	j, err := s.Create(CreateInput{Title: "Dev", Employer: "Acme", Skills: in})
	if err != nil {
		t.Fatal(err)
	}
	if len(j.Skills) != MaxSkills {
		t.Fatalf("want %d skills, got %d", MaxSkills, len(j.Skills))
	}
	if j.Skills[0].Name != "Go" || *j.Skills[0].YearsExperience != 3 { // blank dropped, duplicate: first wins
		t.Fatalf("unexpected first skill %+v", j.Skills[0])
	}
}

func TestSkillYearsRange(t *testing.T) {
	s := newService(t)
	for _, y := range []int{-1, 61} {
		_, err := s.Create(CreateInput{Title: "Dev", Employer: "Acme", Skills: []SkillInput{{Name: "Go", YearsExperience: intp(y)}}})
		if err != ErrInvalidYears {
			t.Fatalf("years %d: got %v", y, err)
		}
	}
	for _, y := range []int{0, 60} {
		if _, err := s.Create(CreateInput{Title: "Dev", Employer: "Acme", Skills: []SkillInput{{Name: "Go", YearsExperience: intp(y)}}}); err != nil {
			t.Fatalf("years %d: %v", y, err)
		}
	}
}

func TestReadPathsReturnSkills(t *testing.T) {
	s := newService(t)
	j, _ := s.Create(CreateInput{Title: "Dev", Employer: "Acme", Skills: []SkillInput{{Name: "Go"}, {Name: "SQL"}}})
	list, _ := s.List("")
	if len(list) != 1 || len(list[0].Skills) != 2 || list[0].Skills[0].Name != "Go" {
		t.Fatalf("list: %+v", list)
	}
	got, err := s.Archive(j.ID)
	if err != nil || len(got.Skills) != 2 {
		t.Fatalf("archive: %+v, %v", got, err)
	}
}

func TestFailedSkillInsertRollsBackJob(t *testing.T) {
	s := newService(t)
	boom := errors.New("boom")
	s.db.Callback().Create().Before("gorm:create").Register("fail-skills", func(tx *gorm.DB) {
		if tx.Statement.Table == "job_skills" {
			tx.AddError(boom)
		}
	})
	if _, err := s.Create(CreateInput{Title: "Dev", Employer: "Acme", Skills: []SkillInput{{Name: "Go"}}}); err == nil {
		t.Fatal("expected error")
	}
	var n int64
	s.db.Model(&Job{}).Count(&n)
	if n != 0 {
		t.Fatalf("job was not rolled back, %d rows", n)
	}
}

func TestJobWithoutSkillsLists(t *testing.T) {
	s := newService(t)
	s.db.Exec("INSERT INTO jobs (title, employer, status) VALUES ('Old', 'Legacy', 'active')")
	list, err := s.List("")
	if err != nil || len(list) != 1 || len(list[0].Skills) != 0 || list[0].Salary != "" {
		t.Fatalf("got %+v, %v", list, err)
	}
}

func TestCreateStoresInterviewStepsInOrder(t *testing.T) {
	s := newService(t)
	j, err := s.Create(CreateInput{
		Title: "Dev", Employer: "Acme",
		InterviewSteps: []StepInput{
			{Name: " Recruiter intro ", Details: "  30 min call "},
			{Name: "Onsite"},
			{Name: "Offer", Details: "With the CEO"},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(j.InterviewSteps) != 3 {
		t.Fatalf("want 3 steps, got %+v", j.InterviewSteps)
	}
	want := []InterviewStep{
		{Position: 0, Name: "Recruiter intro", Details: "30 min call"},
		{Position: 1, Name: "Onsite"},
		{Position: 2, Name: "Offer", Details: "With the CEO"},
	}
	for i, w := range want {
		g := j.InterviewSteps[i]
		if g.Position != w.Position || g.Name != w.Name || g.Details != w.Details || g.Done {
			t.Errorf("step %d = %+v, want %+v (not done)", i, g, w)
		}
	}
}

func TestInterviewStepsAreCleaned(t *testing.T) {
	s := newService(t)
	in := []StepInput{{Name: "  ", Details: "orphan"}, {Name: "Round"}, {Name: "round"}}
	for i := 0; i < 20; i++ {
		in = append(in, StepInput{Name: fmt.Sprintf("step-%d", i)})
	}
	j, err := s.Create(CreateInput{Title: "Dev", Employer: "Acme", InterviewSteps: in})
	if err != nil {
		t.Fatal(err)
	}
	if len(j.InterviewSteps) != MaxSteps {
		t.Fatalf("want %d steps, got %d", MaxSteps, len(j.InterviewSteps))
	}
	// Blank dropped; two rounds with the same name are both kept; positions are contiguous.
	if j.InterviewSteps[0].Name != "Round" || j.InterviewSteps[1].Name != "round" {
		t.Fatalf("unexpected first steps %+v", j.InterviewSteps[:2])
	}
	for i, st := range j.InterviewSteps {
		if st.Position != i {
			t.Fatalf("step %d has position %d", i, st.Position)
		}
	}
}

func TestReadPathsReturnStepsOrderedByPosition(t *testing.T) {
	s := newService(t)
	j, _ := s.Create(CreateInput{Title: "Dev", Employer: "Acme", InterviewSteps: []StepInput{{Name: "A"}, {Name: "B"}}})
	// Swap positions so insertion order and position order disagree.
	s.db.Exec("UPDATE interview_steps SET position = 1 WHERE name = 'A' AND job_id = ?", j.ID)
	s.db.Exec("UPDATE interview_steps SET position = 0 WHERE name = 'B' AND job_id = ?", j.ID)
	list, _ := s.List("")
	if len(list) != 1 || len(list[0].InterviewSteps) != 2 || list[0].InterviewSteps[0].Name != "B" {
		t.Fatalf("list: %+v", list)
	}
	got, err := s.Archive(j.ID)
	if err != nil || len(got.InterviewSteps) != 2 || got.InterviewSteps[0].Name != "B" {
		t.Fatalf("archive: %+v, %v", got, err)
	}
}

func TestFailedStepInsertRollsBackJob(t *testing.T) {
	s := newService(t)
	boom := errors.New("boom")
	s.db.Callback().Create().Before("gorm:create").Register("fail-steps", func(tx *gorm.DB) {
		if tx.Statement.Table == "interview_steps" {
			tx.AddError(boom)
		}
	})
	if _, err := s.Create(CreateInput{Title: "Dev", Employer: "Acme", InterviewSteps: []StepInput{{Name: "Intro"}}}); err == nil {
		t.Fatal("expected error")
	}
	var n int64
	s.db.Model(&Job{}).Count(&n)
	if n != 0 {
		t.Fatalf("job was not rolled back, %d rows", n)
	}
}

func TestJobWithoutStepsLists(t *testing.T) {
	s := newService(t)
	s.db.Exec("INSERT INTO jobs (title, employer, status) VALUES ('Old', 'Legacy', 'active')")
	list, err := s.List("")
	if err != nil || len(list) != 1 || len(list[0].InterviewSteps) != 0 {
		t.Fatalf("got %+v, %v", list, err)
	}
}

func newJobWithSteps(t *testing.T, s *Service, names ...string) Job {
	t.Helper()
	in := []StepInput{}
	for _, n := range names {
		in = append(in, StepInput{Name: n})
	}
	j, err := s.Create(CreateInput{Title: "Dev", Employer: "Acme", InterviewSteps: in})
	if err != nil {
		t.Fatal(err)
	}
	return j
}

func TestSetStepDoneTicksAndUnticks(t *testing.T) {
	s := newService(t)
	j := newJobWithSteps(t, s, "Intro", "Technical", "Onsite")

	// Tick out of order: the last step first.
	got, err := s.SetStepDone(j.InterviewSteps[2].ID, true)
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != j.ID || len(got.InterviewSteps) != 3 {
		t.Fatalf("unexpected job %+v", got)
	}
	done := []bool{got.InterviewSteps[0].Done, got.InterviewSteps[1].Done, got.InterviewSteps[2].Done}
	if done[0] || done[1] || !done[2] {
		t.Fatalf("done flags = %v, want [false false true]", done)
	}

	got, err = s.SetStepDone(j.InterviewSteps[2].ID, false)
	if err != nil || got.InterviewSteps[2].Done {
		t.Fatalf("untick: %+v, %v", got.InterviewSteps, err)
	}
}

func TestSetStepDoneKeepsOrderAndPersists(t *testing.T) {
	s := newService(t)
	j := newJobWithSteps(t, s, "Intro", "Technical")
	if _, err := s.SetStepDone(j.InterviewSteps[1].ID, true); err != nil {
		t.Fatal(err)
	}
	list, _ := s.List("")
	if len(list) != 1 || list[0].InterviewSteps[0].Name != "Intro" || list[0].InterviewSteps[0].Done ||
		list[0].InterviewSteps[1].Name != "Technical" || !list[0].InterviewSteps[1].Done {
		t.Fatalf("list: %+v", list[0].InterviewSteps)
	}
}

func TestSetStepDoneOnlyTouchesThatStep(t *testing.T) {
	s := newService(t)
	a := newJobWithSteps(t, s, "A1")
	b := newJobWithSteps(t, s, "B1")
	if _, err := s.SetStepDone(a.InterviewSteps[0].ID, true); err != nil {
		t.Fatal(err)
	}
	list, _ := s.List("")
	for _, j := range list {
		if j.ID == b.ID && j.InterviewSteps[0].Done {
			t.Fatal("another job's step was ticked")
		}
	}
}

func TestSetStepDoneUnknownStep(t *testing.T) {
	s := newService(t)
	if _, err := s.SetStepDone(999, true); err != ErrNotFound {
		t.Fatalf("got %v", err)
	}
}

func TestAddStepAppendsAtTheEnd(t *testing.T) {
	s := newService(t)
	j := newJobWithSteps(t, s, "Intro", "Onsite")
	got, err := s.AddStep(j.ID, StepInput{Name: "  Offer call ", Details: " with the CEO "})
	if err != nil {
		t.Fatal(err)
	}
	if len(got.InterviewSteps) != 3 {
		t.Fatalf("steps %+v", got.InterviewSteps)
	}
	last := got.InterviewSteps[2]
	if last.Name != "Offer call" || last.Details != "with the CEO" || last.Done || last.Position != 2 {
		t.Fatalf("new step %+v", last)
	}
	if got.InterviewSteps[0].Name != "Intro" || got.InterviewSteps[1].Name != "Onsite" {
		t.Fatalf("existing steps moved: %+v", got.InterviewSteps)
	}
}

func TestAddStepToJobWithoutSteps(t *testing.T) {
	s := newService(t)
	j := newJobWithSteps(t, s)
	got, err := s.AddStep(j.ID, StepInput{Name: "Phone screen"})
	if err != nil || len(got.InterviewSteps) != 1 || got.InterviewSteps[0].Position != 0 {
		t.Fatalf("got %+v, %v", got.InterviewSteps, err)
	}
}

func TestAddStepAfterGapGoesLast(t *testing.T) {
	s := newService(t)
	j := newJobWithSteps(t, s, "A", "B", "C")
	// Simulate a deleted middle step: positions 0 and 2 remain.
	s.db.Exec("DELETE FROM interview_steps WHERE name = 'B' AND job_id = ?", j.ID)
	got, err := s.AddStep(j.ID, StepInput{Name: "D"})
	if err != nil {
		t.Fatal(err)
	}
	names := []string{}
	for _, st := range got.InterviewSteps {
		names = append(names, st.Name)
	}
	if fmt.Sprint(names) != "[A C D]" {
		t.Fatalf("order = %v", names)
	}
}

func TestAddStepRejectsBlankName(t *testing.T) {
	s := newService(t)
	j := newJobWithSteps(t, s, "Intro")
	if _, err := s.AddStep(j.ID, StepInput{Name: "   ", Details: "x"}); err != ErrStepNameRequired {
		t.Fatalf("got %v", err)
	}
	list, _ := s.List("")
	if len(list[0].InterviewSteps) != 1 {
		t.Fatal("a rejected step was saved")
	}
}

func TestAddStepRefusesAnEleventhStep(t *testing.T) {
	s := newService(t)
	names := []string{}
	for i := 0; i < MaxSteps; i++ {
		names = append(names, fmt.Sprintf("s%d", i))
	}
	j := newJobWithSteps(t, s, names...)
	if _, err := s.AddStep(j.ID, StepInput{Name: "one too many"}); err != ErrTooManySteps {
		t.Fatalf("got %v", err)
	}
}

func TestAddStepUnknownJob(t *testing.T) {
	s := newService(t)
	if _, err := s.AddStep(999, StepInput{Name: "x"}); err != ErrNotFound {
		t.Fatalf("got %v", err)
	}
}

func TestUpdateStepChangesNameAndDetails(t *testing.T) {
	s := newService(t)
	j := newJobWithSteps(t, s, "Intro", "Onsite")
	got, err := s.UpdateStep(j.InterviewSteps[1].ID, StepInput{Name: "  Virtual onsite ", Details: " 4 hours "})
	if err != nil {
		t.Fatal(err)
	}
	st := got.InterviewSteps[1]
	if st.Name != "Virtual onsite" || st.Details != "4 hours" {
		t.Fatalf("step %+v", st)
	}
	if got.InterviewSteps[0].Name != "Intro" {
		t.Fatalf("another step changed: %+v", got.InterviewSteps)
	}
}

func TestUpdateStepKeepsDoneAndPosition(t *testing.T) {
	s := newService(t)
	j := newJobWithSteps(t, s, "A", "B", "C")
	id := j.InterviewSteps[1].ID
	if _, err := s.SetStepDone(id, true); err != nil {
		t.Fatal(err)
	}
	got, err := s.UpdateStep(id, StepInput{Name: "B2"})
	if err != nil {
		t.Fatal(err)
	}
	st := got.InterviewSteps[1]
	if st.ID != id || st.Name != "B2" || !st.Done || st.Position != 1 {
		t.Fatalf("step %+v", st)
	}
}

func TestUpdateStepCanClearDetails(t *testing.T) {
	s := newService(t)
	j, _ := s.Create(CreateInput{Title: "Dev", Employer: "Acme", InterviewSteps: []StepInput{{Name: "A", Details: "old"}}})
	got, err := s.UpdateStep(j.InterviewSteps[0].ID, StepInput{Name: "A"})
	if err != nil || got.InterviewSteps[0].Details != "" {
		t.Fatalf("got %+v, %v", got.InterviewSteps, err)
	}
}

func TestUpdateStepRejectsBlankName(t *testing.T) {
	s := newService(t)
	j := newJobWithSteps(t, s, "Intro")
	if _, err := s.UpdateStep(j.InterviewSteps[0].ID, StepInput{Name: "  ", Details: "x"}); err != ErrStepNameRequired {
		t.Fatalf("got %v", err)
	}
	list, _ := s.List("")
	if list[0].InterviewSteps[0].Name != "Intro" || list[0].InterviewSteps[0].Details != "" {
		t.Fatalf("a rejected edit was saved: %+v", list[0].InterviewSteps[0])
	}
}

func TestUpdateStepUnknownStep(t *testing.T) {
	s := newService(t)
	if _, err := s.UpdateStep(999, StepInput{Name: "x"}); err != ErrNotFound {
		t.Fatalf("got %v", err)
	}
}

func TestDeleteStepRemovesItAndKeepsOrder(t *testing.T) {
	s := newService(t)
	j := newJobWithSteps(t, s, "A", "B", "C")
	got, err := s.DeleteStep(j.InterviewSteps[1].ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != j.ID || len(got.InterviewSteps) != 2 ||
		got.InterviewSteps[0].Name != "A" || got.InterviewSteps[1].Name != "C" {
		t.Fatalf("steps %+v", got.InterviewSteps)
	}
}

func TestDeleteStepThenAddGoesLast(t *testing.T) {
	s := newService(t)
	j := newJobWithSteps(t, s, "A", "B", "C")
	if _, err := s.DeleteStep(j.InterviewSteps[1].ID); err != nil {
		t.Fatal(err)
	}
	got, err := s.AddStep(j.ID, StepInput{Name: "D"})
	if err != nil {
		t.Fatal(err)
	}
	names := []string{}
	for _, st := range got.InterviewSteps {
		names = append(names, st.Name)
	}
	if fmt.Sprint(names) != "[A C D]" {
		t.Fatalf("order = %v", names)
	}
}

func TestDeleteLastStepLeavesNone(t *testing.T) {
	s := newService(t)
	j := newJobWithSteps(t, s, "Only")
	got, err := s.DeleteStep(j.InterviewSteps[0].ID)
	if err != nil || len(got.InterviewSteps) != 0 {
		t.Fatalf("got %+v, %v", got.InterviewSteps, err)
	}
}

func TestDeleteStepOnlyTouchesThatStep(t *testing.T) {
	s := newService(t)
	a := newJobWithSteps(t, s, "A1", "A2")
	b := newJobWithSteps(t, s, "B1")
	if _, err := s.DeleteStep(a.InterviewSteps[0].ID); err != nil {
		t.Fatal(err)
	}
	list, _ := s.List("")
	for _, j := range list {
		if j.ID == b.ID && len(j.InterviewSteps) != 1 {
			t.Fatalf("another job lost a step: %+v", j.InterviewSteps)
		}
	}
}

func TestDeleteStepUnknownStep(t *testing.T) {
	s := newService(t)
	if _, err := s.DeleteStep(999); err != ErrNotFound {
		t.Fatalf("got %v", err)
	}
}
