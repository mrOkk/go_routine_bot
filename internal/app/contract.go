package app

import (
	"time"

	"github.com/mrOkk/go_routine_bot/internal/domain"
)

type Role int

const (
	StudentRole Role = iota + 1
	MentorRole
)

type Session struct {
	Role       Role
	Mentor     domain.User
	NewStudent bool
}

type StudentTopic struct {
	ID        string
	Title     string
	Theory    string
	HasQuiz   bool
	TaskCount int
	Open      bool
	Current   bool
	Complete  bool
	BestScore int
	HasScore  bool
}

type StudentTask struct {
	ID          string
	Title       string
	Description string
	Status      domain.Status
	Current     bool
}

type QuizPrompt struct {
	AttemptID string
	TopicID   string
	Number    int
	Total     int
	Text      string
	Options   []string
}

type QuizAnswer struct {
	Next   *QuizPrompt
	Result *domain.QuizResult
}

type Attachment struct {
	Filename string
	Source   []byte
}

type SubmitResult struct {
	ID     string
	Task   StudentTask
	Reason string
}

type Work struct {
	ID        string
	Student   domain.User
	TaskID    string
	TaskTitle string
}

type OpenWork struct {
	Work
	Source []byte
}

type Progress struct {
	Student domain.User
	Topics  []StudentTopic
	Works   []Work
}

type NoticeKind string

const (
	TopicOpened    NoticeKind = "topic_opened"
	CheckFinished  NoticeKind = "check_finished"
	ReviewFinished NoticeKind = "review_finished"
	HelpRequested  NoticeKind = "help_requested"
	StudentRemoved NoticeKind = "student_removed"
	DigestReady    NoticeKind = "digest_ready"
)

type Notice struct {
	ID          uint64
	To          int64
	StudentId   int64
	Kind        NoticeKind
	TopicID     string
	Title       string
	Status      domain.Status
	Comment     string
	Student     domain.User
	Works       []Work
	NextAttempt time.Time
	Failures    int
}
