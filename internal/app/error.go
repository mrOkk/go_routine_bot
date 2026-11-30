package app

import "github.com/mrOkk/go_routine_bot/internal/domain"

type ErrorCode string

const (
	Denied            ErrorCode = "denied"
	InviteInvalid     ErrorCode = "invite_invalid"
	AlreadyRegistered ErrorCode = "already_registered"
	EmptyCourse       ErrorCode = "empty_course"
	TopicMissing      ErrorCode = "topic_missing"
	TopicLocked       ErrorCode = "topic_locked"
	NoCurrentTopic    ErrorCode = "no_current_topic"
	NoTheory          ErrorCode = "no_theory"
	NoPractice        ErrorCode = "no_practice"
	NoCurrentTask     ErrorCode = "no_current_task"
	TaskBoundary      ErrorCode = "task_boundary"
	TaskMissing       ErrorCode = "task_missing"
	TaskBusy          ErrorCode = "task_busy"
	NoQuiz            ErrorCode = "no_quiz"
	QuizPassed        ErrorCode = "quiz_passed"
	NoAttempt         ErrorCode = "no_attempt"
	WrongQuestion     ErrorCode = "wrong_question"
	InvalidAnswer     ErrorCode = "invalid_answer"
	HelpLimited       ErrorCode = "help_limited"
	StudentMissing    ErrorCode = "student_missing"
	WorkMissing       ErrorCode = "work_missing"
	WorkHandled       ErrorCode = "work_handled"
	CommentRequired   ErrorCode = "comment_required"
	InvalidTime       ErrorCode = "invalid_time"
	TimeExists        ErrorCode = "time_exists"
	TimeMissing       ErrorCode = "time_missing"
)

type RuleError struct {
	Code     ErrorCode
	UserID   int64
	Blockers []domain.Blocker
}

func (e *RuleError) Error() string {
	return string(e.Code)
}

func rule(code ErrorCode) error {
	return &RuleError{
		Code: code,
	}
}

func denied(id int64) error {
	return &RuleError{
		Code:   Denied,
		UserID: id,
	}
}
