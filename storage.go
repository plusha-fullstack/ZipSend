package main

import (
	"fmt"
	"sync"
	"time"
)

type Storage interface {
	CreateTask() *Task
	GetTask(id string) (*Task, bool)
	UpdateTask(task *Task)
	GetActiveTasks() []*Task
	GetTasksCount() int
}

type InMemoryStorage struct {
	tasks   map[string]*Task
	counter int
	mutex   sync.RWMutex
}

func NewInMemoryStorage() *InMemoryStorage {
	return &InMemoryStorage{
		tasks: make(map[string]*Task),
	}
}

func (s *InMemoryStorage) CreateTask() *Task {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	s.counter++
	task := &Task{
		ID:        fmt.Sprintf("task_%d", s.counter),
		Status:    StatusPending,
		Files:     make([]FileItem, 0, 3),
		CreatedAt: time.Now(),
	}

	s.tasks[task.ID] = task
	return task
}

func (s *InMemoryStorage) GetTask(id string) (*Task, bool) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	task, exists := s.tasks[id]
	return task, exists
}

func (s *InMemoryStorage) UpdateTask(task *Task) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	s.tasks[task.ID] = task
}

func (s *InMemoryStorage) GetActiveTasks() []*Task {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	var active []*Task
	for _, task := range s.tasks {
		if task.Status == StatusPending || task.Status == StatusProcessing {
			active = append(active, task)
		}
	}
	return active
}

func (s *InMemoryStorage) GetTasksCount() int {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	count := 0
	for _, task := range s.tasks {
		if task.Status == StatusPending || task.Status == StatusProcessing {
			count++
		}
	}
	return count
}
