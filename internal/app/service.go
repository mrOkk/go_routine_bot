package app

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"fmt"

	"github.com/mrOkk/go_routine_bot/internal/domain"
)

type Service struct {
	course  domain.Course
	store   Store
	mentors map[int64]bool
}

func New(
	course domain.Course,
	store Store,
	mentorIDs []int64,
) *Service {
	mentors := make(map[int64]bool, len(mentorIDs))
	for _, id := range mentorIDs {
		mentors[id] = true
	}
	return &Service{
		course:  course,
		store:   store,
		mentors: mentors,
	}
}

func (s *Service) Start(ctx context.Context, user domain.User, token string) (Session, error) {
	var result Session
	err := s.store.Transact(ctx, func(tx StoreTx) error {
		if len(s.mentors) == 0 {
			return denied(user.ID)
		}
		if s.mentors[user.ID] {
			mentor, err := tx.Mentor(user.ID)
			if err != nil {
				return err
			}
			if mentor == nil {
				mentor = &Mentor{}
			}
			mentor.User, mentor.Disabled = user, false
			result.Role = MentorRole
			return tx.SaveMentor(mentor)
		}
		existing, err := tx.Student(user.ID)
		if err != nil {
			return err
		}
		owner, err := tx.InviteOwner(token)
		if err != nil {
			return err
		}
		if existing != nil {
			if owner != 0 && owner != existing.MentorId && s.mentors[owner] {
				return rule(AlreadyRegistered)
			}
			existing.User = user
			result.Role = StudentRole
			return tx.SaveStudent(existing)
		}
		if token == "" {
			return denied(user.ID)
		}
		if owner == 0 || !s.mentors[owner] {
			return rule(InviteInvalid)
		}
		mentor, err := tx.Mentor(owner)
		if err != nil {
			return err
		}
		if mentor == nil {
			return rule(InviteInvalid)
		}
		if err := tx.CreateStudent(domain.NewStudent(user, owner, s.course)); err != nil {
			return err
		}
		if err := tx.DeleteInvite(token); err != nil {
			return err
		}
		result = Session{Role: StudentRole, Mentor: mentor.User, NewStudent: true}
		return nil
	})
	return result, err
}

func (s *Service) Disconnect(ctx context.Context, userID int64) error {
	return s.store.Transact(ctx, func(tx StoreTx) error {
		if s.mentors[userID] {
			mentor, err := tx.Mentor(userID)
			if err != nil {
				return err
			}
			mentor.Disabled = true
			if err := tx.SaveMentor(mentor); err != nil {
				return err
			}
			return tx.DeleteNoticesTo(userID)
		}
		if _, err := tx.Student(userID); err != nil {
			return err
		}
		return tx.DeleteStudent(userID)
	})
}

func (s *Service) NewInvite(ctx context.Context, mentorID int64) (string, error) {
	var token string
	err := s.store.Transact(ctx, func(tx StoreTx) error {
		if mentor, err := s.mentor(tx, mentorID); err != nil {
			return err
		} else if mentor == nil {
			return denied(mentorID)
		}
		token, err := randomID()
		if err != nil {
			return err
		}
		return tx.CreateInvite(token, mentorID)
	})
	return token, err
}

func (s *Service) mentor(r StoreReader, mentorID int64) (*Mentor, error) {
	if !s.mentors[mentorID] {
		return nil, denied(mentorID)
	}
	mentor, err := r.Mentor(mentorID)
	if err != nil {
		return nil, err
	}
	if mentor == nil {
		return nil, denied(mentorID)
	}
	return mentor, nil
}

func randomID() (string, error) {
	var random [18]byte
	if _, err := rand.Read(random[:]); err != nil {
		return "", fmt.Errorf("generate ID: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(random[:]), nil
}
