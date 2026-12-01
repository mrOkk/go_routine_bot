package domain

import "time"

type User struct {
	ID       int64
	Name     string
	Username string
}

type Student struct {
	User
	MentorId      int64
	CurrentTopic  string
	OpenTopics    int
	TaskSelection map[string]string
	TaskStatuses  map[string]Status
	TheorySeen    map[string]bool
	BestScpres    map[string]int
	Quiz          *Attempt
	LastHelp      time.Time
}

func NewStudent(user User, mentorID int64, course Course) *Student {
	return &Student{
		User:          user,
		MentorId:      mentorID,
		CurrentTopic:  "",
		OpenTopics:    1,
		TaskSelection: make(map[string]string),
		TaskStatuses:  make(map[string]Status),
		TheorySeen:    make(map[string]bool),
		BestScpres:    make(map[string]int),
		Quiz:          nil,
		LastHelp:      time.Time{},
	}
}

type Status string

const (
	Unsolved Status = ""
	Testing  Status = "testing"
	InReview Status = "in_review"
	Solved   Status = "solved"
)

func (s Status) MeetsUnlockRequirement() bool {
	return s == InReview || s == Solved
}

type Submission struct {
	ID        string
	StudentId int64
	TaskID    string
	Filename  string
	Source    []byte
	Status    Status
	CreatedAt time.Time
}

func (s *Submission) FinishCheck(passed bool) error {
	if s.Status != Testing {
		return ErrSubmissionState
	}
	s.Status = Unsolved
	if passed {
		s.Status = InReview
	}
	return nil
}

func (s *Submission) Review(accept bool, comment string) error {
	if s.Status != InReview {
		return ErrSubmissionState
	}
	if !accept && comment == "" {
		return ErrReviewComment
	}
	s.Status = Unsolved
	if accept {
		s.Status = Solved
	}
	return nil
}

type BlockerKind string

const (
	TaskRequired   BlockerKind = "task"
	QuizRequired   BlockerKind = "quiz"
	TheoryRequired BlockerKind = "theory"
)

type Blocker struct {
	Kind    BlockerKind
	TopicID string
	TaskID  string
}

func (c Course) GetBlockers(s *Student) []Blocker {
	var blocker []Blocker
	// TODO

	return blocker
}

type Attempt struct {
	ID      string
	TopicID string
	Answers []int
}

type QuizResult struct {
	Percent int
	Correct []bool
}
