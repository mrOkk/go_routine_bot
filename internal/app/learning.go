package app

import (
	"context"
)

func (s *Service) Plan(ctx context.Context, userID int64) ([]StudentTopic, error) {
	return nil, nil
}

func (s *Service) OpenTopic(ctx context.Context, studentID int64, topicID string) (StudentTopic, error) {
	return StudentTopic{}, nil
}

func (s *Service) Theory(ctx context.Context, studentID int64, topicID string) (string, error) {
	return "", nil
}

func (s *Service) Tasks(ctx context.Context, studentID int64, topicID string) ([]StudentTask, error) {
	var result []StudentTask
	return result, nil
}

func (s *Service) Task(ctx context.Context, studentID int64, taskID string) (StudentTask, error) {
	return StudentTask{}, nil
}

func (s *Service) MoveTask(ctx context.Context, studentID int64, delta int) (StudentTask, error) {
	return StudentTask{}, nil
}

func (s *Service) StartQuiz(ctx context.Context, studentID int64, topicID string) (QuizPrompt, error) {
	return QuizPrompt{}, nil
}

func (s *Service) Answer(ctx context.Context, studentID int64, attemptID string, number, option int) (QuizAnswer, error) {
	return QuizAnswer{}, nil
}

func (s *Service) CancelQuiz(ctx context.Context, studentID int64) error {
	return nil
}

func (s *Service) Help(ctx context.Context, studentID int64, comment string) error {
	return nil
}
