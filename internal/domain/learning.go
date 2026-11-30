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

type Attempt struct {
	ID      string
	TopicID string
	Answers []int
}

type QuizResult struct {
	Percent int
	Correct []bool
}
