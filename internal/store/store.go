// Package store provides an in-memory task store. It is the seed "small
// store" the Factory demos against: endpoints add behavior, tests pin it.
package store

import (
	"errors"
	"sort"
	"sync"
	"time"
)

// ErrNotFound is returned when a task ID does not exist.
var ErrNotFound = errors.New("task not found")

// Task is a single todo item.
type Task struct {
	ID        int64     `json:"id"`
	Title     string    `json:"title"`
	Done      bool      `json:"done"`
	CreatedAt time.Time `json:"created_at"`
}

// Store is an in-memory task store safe for concurrent use.
type Store struct {
	mu    sync.RWMutex
	tasks map[int64]Task
	next  int64
}

// New returns an empty store.
func New() *Store {
	return &Store{tasks: make(map[int64]Task)}
}

// Create adds a task with the given title and returns it.
func (s *Store) Create(title string) Task {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.next++
	t := Task{ID: s.next, Title: title, CreatedAt: time.Now().UTC()}
	s.tasks[t.ID] = t
	return t
}

// Get returns the task with the given ID, or ErrNotFound.
func (s *Store) Get(id int64) (Task, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	t, ok := s.tasks[id]
	if !ok {
		return Task{}, ErrNotFound
	}
	return t, nil
}

// List returns all tasks ordered by ID.
func (s *Store) List() []Task {
	s.mu.RLock()
	defer s.mu.RUnlock()
	tasks := make([]Task, 0, len(s.tasks))
	for _, t := range s.tasks {
		tasks = append(tasks, t)
	}
	sort.Slice(tasks, func(i, j int) bool { return tasks[i].ID < tasks[j].ID })
	return tasks
}

// Update replaces the title and done flag of the task with the given ID and
// returns the updated task, or ErrNotFound.
func (s *Store) Update(id int64, title string, done bool) (Task, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	t, ok := s.tasks[id]
	if !ok {
		return Task{}, ErrNotFound
	}
	t.Title = title
	t.Done = done
	s.tasks[id] = t
	return t, nil
}

// Delete removes the task with the given ID, or returns ErrNotFound.
func (s *Store) Delete(id int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.tasks[id]; !ok {
		return ErrNotFound
	}
	delete(s.tasks, id)
	return nil
}
