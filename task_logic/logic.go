package tasklogic

import (
	"errors"
	"fmt"
	"strings"
	"sync"
	task "tasktracker/taskstruct"
)

type TaskStorage struct {
	mu     sync.Mutex
	task   map[int]task.Task
	nextId int
}

func NewTaskStorage() *TaskStorage {
	return &TaskStorage{task: make(map[int]task.Task), nextId: 0}
}

func (a *TaskStorage) NewTask(description, status string) (int, error) {
	switch status {
	case "todo", "in-progress", "done":
	default:
		return 0, errors.New("Некорректный статус")
	}
	a.mu.Lock()
	defer a.mu.Unlock()

	id := a.nextId
	t := task.NewTask(id, description, status)
	a.task[id] = t
	a.nextId++
	return id, nil
}

func (a *TaskStorage) GetTask(id int) (task.Task, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	t, ok := a.task[id]
	if !ok {
		return task.Task{}, errors.New("Некоректный Id")
	}
	return t, nil
}

func (a *TaskStorage) UpdateTask(id int, desc string) error {
	a.mu.Lock()

	defer a.mu.Unlock()

	t, ok := a.task[id]
	if !ok {
		return errors.New("Некоректный Id")
	}
	t.SetUpdateTime()
	t.SetDesc(desc)
	a.task[id] = t
	return nil
}

func (a *TaskStorage) UpdateStatus(id int, st string) error {
	switch st {
	case "todo", "in-progress", "done":
	default:
		return errors.New("Некорректный статус")
	}
	a.mu.Lock()

	defer a.mu.Unlock()

	t, ok := a.task[id]
	if !ok {
		return errors.New("Некоректный Id")
	}
	t.SetStatus(st)
	a.task[id] = t
	return nil
}

func (a *TaskStorage) DeleteTask(id int) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	_, ok := a.task[id]
	if !ok {
		return errors.New("Некоректный Id")
	}
	delete(a.task, id)
	return nil
}

func (a *TaskStorage) ListTask() []task.Task {
	a.mu.Lock()

	defer a.mu.Unlock()

	list := make([]task.Task, 0, len(a.task))
	for _, t := range a.task {
		list = append(list, t)
	}
	return list
}

func (a *TaskStorage) ListTaskFilter(st string) ([]task.Task, error) {
	switch st {
	case "todo", "in-progress", "done":
	default:
		return nil, errors.New("Некорректный статус")
	}
	a.mu.Lock()

	defer a.mu.Unlock()

	list := make([]task.Task, 0, len(a.task))
	for _, t := range a.task {
		if t.GetStatus() == st {
			list = append(list, t)
		}
	}
	return list, nil
}

func (a *TaskStorage) FormatTasks(status string) (string, error) {
	var tasks []task.Task
	var err error

	if status == "" {
		tasks = a.ListTask()
	} else {
		tasks, err = a.ListTaskFilter(status)
		if err != nil {
			return "", err
		}
	}

	if len(tasks) == 0 {
		return "Задачи не найдены", nil
	}

	var sb strings.Builder
	sb.WriteString("Список задач:\n")
	for _, t := range tasks {
		// Используем геттеры (они уже есть в вашем коде, например t.GetStatus())
		sb.WriteString(fmt.Sprintf(
			"ID: %d | Описание: %s | Статус: %s | Создана: %s | Обновлена: %s\n",
			t.GetID(),
			t.GetDesc(),
			t.GetStatus(),
			t.GetCreatedAt().Format("2006-01-02 15:04:05"),
			t.GetUpdatedAt().Format("2006-01-02 15:04:05"),
		))
	}
	return sb.String(), nil
}
