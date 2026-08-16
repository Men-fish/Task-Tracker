package task

import "time"

var loc = time.FixedZone("UTC+3", 3*60*60)

type Task struct {
	id          int
	description string
	status      string
	createdAt   time.Time
	updatedAt   time.Time
}

func (a *Task) SetId(n int) {
	a.id = n
}

func (t Task) GetID() int {
	return t.id
}

func (a *Task) SetDesc(n string) {
	a.description = n
}

func (t Task) GetDesc() string {
	return t.description
}

func (a *Task) SetStatus(n string) {
	a.status = n
}

func (t Task) GetStatus() string {
	return t.status
}

func (a *Task) SetCreateTime() {
	now := time.Now().In(loc)
	a.createdAt = now
}

func (t Task) GetCreatedAt() time.Time {
	return t.createdAt
}

func (a *Task) SetUpdateTime() {
	now := time.Now().In(loc)
	a.updatedAt = now
}

func (t Task) GetUpdatedAt() time.Time {
	return t.updatedAt
}

func NewTask(id int, description, status string) Task {
	return Task{
		id:          id,
		description: description,
		status:      status,
		createdAt:   time.Now().In(loc),
		updatedAt:   time.Now().In(loc),
	}
}
