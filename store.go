package main

import (
	"encoding/json"
	"errors"
	"os"
	"slices"
	"sync"
)

type Todo struct {
	ID   int    `json:"id"`
	Text string `json:"text"`
	Done bool   `json:"done"`
}

type Store struct {
	mu    sync.Mutex
	path  string
	items []Todo
	next  int
}

func NewStore(path string) (*Store, error) {
	s := &Store{path: path, next: 1}
	if err := s.load(); err != nil {
		return nil, err
	}

	return s, nil
}

func (s *Store) load() error {
	data, err := os.ReadFile(s.path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if len(data) == 0 {
		return nil
	}
	if err := json.Unmarshal(data, &s.items); err != nil {
		return err
	}
	for _, t := range s.items {
		if t.ID >= s.next {
			s.next = t.ID + 1
		}
	}
	return nil
}

// save записывает items в файл. Методы сначала сохраняют новое состояние
// и только при успехе присваивают его s.items: если запись не удалась,
// данные в памяти не меняются и не расходятся с файлом.
func (s *Store) save(items []Todo) error {
	data, err := json.MarshalIndent(items, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.path, data, 0o644)
}

func (s *Store) Add(text string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	items := append(slices.Clone(s.items), Todo{ID: s.next, Text: text})
	if err := s.save(items); err != nil {
		return err
	}
	s.items = items
	s.next++
	return nil
}

func (s *Store) All() []Todo {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]Todo, len(s.items))
	copy(out, s.items)
	return out
}

func (s *Store) Toggle(id int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.items {
		if s.items[i].ID == id {
			items := slices.Clone(s.items)
			items[i].Done = !items[i].Done
			if err := s.save(items); err != nil {
				return err
			}
			s.items = items
			return nil
		}
	}
	return nil
}

func (s *Store) Delete(id int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, t := range s.items {
		if t.ID == id {
			items := slices.Delete(slices.Clone(s.items), i, i+1)
			if err := s.save(items); err != nil {
				return err
			}
			s.items = items
			return nil
		}
	}
	return nil
}
