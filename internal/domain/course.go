package domain

type Course struct {
	Topics []Topic
}

type Topic struct {
	ID          string
	Title       string
	Description string
	Tasks       []Task
	Quiz        []Question
}

type Task struct {
	ID          string
	Title       string
	Description string
	Cases       []Case
}

type Case struct {
	Input  string
	Output string
}

type Question struct {
	Text    string
	Options []string
	Correct int
}

func (c Course) Validate() error {
	// TODO
	return nil
}

func (t Topic) TheoryOnly() bool {
	return len(t.Tasks) == 0 && len(t.Quiz) == 0
}

func (c Course) TopicIndex(id string) int {
	// TODO
	return -1
}

func (c Course) FindTask(id string) (int, Task, bool) {
	// TODO
	return 0, Task{}, false
}
