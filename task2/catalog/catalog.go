package catalog

import (
	"errors"
	"fmt"
	"sort"
	"strings"
)

var ErrNotFound = errors.New("book not found")

type Book struct {
	ID        int
	Title     string
	Author    string
	Year      int
	Tags      []string
	Available bool
}

type Store interface {
	Add(b Book) (int, error)
	Get(id int) (Book, error)
	List() []Book // sorted by ID
	Update(b Book) error
	Delete(id int) error
}

type MemoryStore struct {
	books  map[int]Book
	nextID int
}

var _ Store = (*MemoryStore)(nil)

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		books:  make(map[int]Book),
		nextID: 1,
	}
}

func cloneBook(b Book) Book {
	if b.Tags != nil {
		tagsCopy := make([]string, len(b.Tags))
		copy(tagsCopy, b.Tags)
		b.Tags = tagsCopy
	}
	return b
}

func (m *MemoryStore) Add(b Book) (int, error) {
	if strings.TrimSpace(b.Title) == "" {
		return 0, errors.New("add: title must not be empty")
	}
	if strings.TrimSpace(b.Author) == "" {
		return 0, errors.New("add: author must not be empty")
	}
	if b.Year < 1450 || b.Year > 2026 {
		return 0, fmt.Errorf("add: invalid year %d", b.Year)
	}

	b.ID = m.nextID
	m.nextID++
	b.Available = true

	m.books[b.ID] = cloneBook(b)
	return b.ID, nil
}

func (m *MemoryStore) Get(id int) (Book, error) {
	b, ok := m.books[id]
	if !ok {
		return Book{}, fmt.Errorf("get %d: %w", id, ErrNotFound)
	}
	return cloneBook(b), nil
}

func (m *MemoryStore) List() []Book {
	result := make([]Book, 0, len(m.books))
	for _, b := range m.books {
		result = append(result, cloneBook(b))
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i].ID < result[j].ID
	})
	return result
}

func (m *MemoryStore) Update(b Book) error {
	if _, ok := m.books[b.ID]; !ok {
		return fmt.Errorf("update %d: %w", b.ID, ErrNotFound)
	}
	m.books[b.ID] = cloneBook(b)
	return nil
}

func (m *MemoryStore) Delete(id int) error {
	if _, ok := m.books[id]; !ok {
		return fmt.Errorf("delete %d: %w", id, ErrNotFound)
	}
	delete(m.books, id)
	return nil
}

func Search(s Store, query string) []Book {
	q := strings.ToLower(strings.TrimSpace(query))
	var results []Book
	for _, b := range s.List() {
		if strings.Contains(strings.ToLower(b.Title), q) ||
			strings.Contains(strings.ToLower(b.Author), q) {
			results = append(results, b)
		}
	}
	return results
}

func TagIndex(s Store) map[string][]int {
	idx := make(map[string][]int)
	for _, b := range s.List() {
		for _, tag := range b.Tags {
			idx[tag] = append(idx[tag], b.ID)
		}
	}
	return idx
}

func Borrow(s Store, id int) error {
	b, err := s.Get(id)
	if err != nil {
		return fmt.Errorf("borrow: %w", err)
	}
	if !b.Available {
		return fmt.Errorf("borrow: book %d is already borrowed", id)
	}
	b.Available = false
	return s.Update(b)
}

func Return(s Store, id int) error {
	b, err := s.Get(id)
	if err != nil {
		return fmt.Errorf("return: %w", err)
	}
	if b.Available {
		return fmt.Errorf("return: book %d is already available", id)
	}
	b.Available = true
	return s.Update(b)
}
