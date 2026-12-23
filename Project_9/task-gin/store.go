package main

import "sync"

type Task struct {
	ID       int64  `json:"id"`
	Title    string `json:"title"`
	Status   string `json:"status"`
	Priority int    `json:"priority"`
}

type Store struct {
	mu     sync.RWMutex
	nextID int64
	tasks  []Task
}

func newStore() *Store { return &Store{nextID: 1} }

func (s *Store) add(title string, priority int) Task {
	s.mu.Lock()
	defer s.mu.Unlock()
	t := Task{ID: s.nextID, Title: title, Status: "new", Priority: priority}
	s.nextID++
	s.tasks = append(s.tasks, t)
	return t
}

func (s *Store) list(status string) []Task {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]Task, 0)
	for _, t := range s.tasks {
		if status == "" || t.Status == status {
			result = append(result, t)
		}
	}
	return result
}

func (s *Store) get(id int64) (Task, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, t := range s.tasks {
		if t.ID == id {
			return t, true
		}
	}
	return Task{}, false
}
