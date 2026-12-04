package app

import (
	"context"
	"time"

	"github.com/mrOkk/go_routine_bot/internal/domain"
)

type Store interface {
	Read(context.Context, func(StoreReader) error) error
	Transact(context.Context, func(StoreTx) error) error
}

type ReviewSubmission struct {
	ID      string
	Student domain.User
	TaskId  string
}

type Mentor struct {
	User     domain.User
	Disabled bool
	Schedule map[string]string
}

type StoreReader interface {
	Student(id int64) (*domain.Student, error)
	StudentsByMentor(montorID int64) ([]domain.User, error)
	Mentor(id int64) (*Mentor, error)
	InviteOwner(token string) (int64, error)
	Submission(id string) (*domain.Submission, error)
	NextSubmission() (*domain.Submission, error)
	ReviewSubmissions(mentorID, studentID int64) ([]ReviewSubmission, error)
	ReadyToSendNotices(now time.Time) ([]Notice, error)
	Notice(id uint64) (*Notice, error)
}

type StoreTx interface {
	StoreReader
	CreateStudent(*domain.Student) error
	SaveStudent(*domain.Student) error
	DeleteStudent(id int64) error
	SaveMentor(*Mentor) error
	CreateInvite(token string, mentorID int64) error
	DeleteInvite(token string) error
	CreateSubmission(*domain.Submission) error
	UpdateSubmissionStatus(id string, status domain.Status, discardSource bool) error
	AddNotice(Notice) error
	DeleteNotice(id int64) error
	DeleteNoticesTo(recipientID int64) error
}
