package domain

import "time"

type User struct {
	ID       int64
	Name     string
	Username string
}

const (
	QuizPassPercent = 100
	HelpInterval    = time.Hour
	MaxSourceBytes  = 64 << 10
)

type Student struct {
	User
	MentorId      int64
	CurrentTopic  string
	OpenTopics    int
	TaskSelection map[string]string
	TaskStatuses  map[string]Status
	TheorySeen    map[string]bool
	BestScores    map[string]int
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
		BestScores:    make(map[string]int),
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
	for _, topic := range c.Topics[:s.OpenTopics] {
		for _, task := range topic.Tasks {
			if s.TaskStatuses[task.ID].MeetsUnlockRequirement() {
				blocker = append(blocker, Blocker{
					Kind:    TaskRequired,
					TopicID: topic.ID,
					TaskID:  task.ID,
				})
			}
		}
	}

	if s.OpenTopics > 0 {
		last := c.Topics[s.OpenTopics-1]
		if len(last.Quiz) > 0 && s.BestScores[last.ID] < QuizPassPercent {
			blocker = append(blocker, Blocker{
				Kind:    QuizRequired,
				TopicID: last.ID,
			})
		}
		if last.TheoryOnly() && !s.TheorySeen[last.ID] {
			blocker = append(blocker, Blocker{
				Kind:    TheoryRequired,
				TopicID: last.ID,
			})
		}
	}

	return blocker
}

func (c Course) UnlockNext(s *Student) (Topic, bool) {
	if s.OpenTopics >= len(c.Topics) || len(c.GetBlockers(s)) > 0 {
		return Topic{}, false
	}
	next := c.Topics[s.OpenTopics]
	s.OpenTopics++
	return next, true
}

func (s *Student) SelectTopic(t Topic) {
	s.CurrentTopic = t.ID
	delete(s.TaskSelection, t.ID)
	for _, task := range t.Tasks {
		if s.TaskStatuses[task.ID] == Unsolved {
			s.TaskSelection[t.ID] = task.ID
			break
		}
	}
}

func (s *Student) CanOpenCurrentTask(t Topic) bool {
	for _, task := range t.Tasks {
		if s.TaskStatuses[task.ID] == Unsolved {
			return true
		}
	}
	return false
}

func (s *Student) CurrentTaskIndex(t Topic) int {
	if selection := s.TaskSelection[t.ID]; selection != "" {
		for i, task := range t.Tasks {
			if task.ID == selection {
				return i
			}
		}
	}
	for i, task := range t.Tasks {
		if s.TaskStatuses[task.ID] == Unsolved {
			return i
		}
	}
	return -1
}

func (s *Student) TopicComplete(t Topic) bool {
	for _, task := range t.Tasks {
		if !s.TaskStatuses[task.ID].MeetsUnlockRequirement() {
			return false
		}
	}
	return (len(t.Quiz) == 0 || s.BestScores[t.ID] >= QuizPassPercent &&
		(!t.TheoryOnly() || s.TheorySeen[t.ID]))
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

func (a Attempt) Result(t Topic) QuizResult {
	result := QuizResult{Correct: make([]bool, len(a.Answers))}
	count := 0
	for i, answer := range a.Answers {
		result.Correct[i] = answer == t.Quiz[i].Correct
		if result.Correct[i] {
			count++
		}
	}
	result.Percent = count * 100 / len(t.Quiz)
	return result
}
