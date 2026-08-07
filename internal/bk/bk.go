package bk

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"
)

type Bookmark struct {
	ID    int64     `json:"id"`
	URL   string    `json:"url"`
	Title string    `json:"title"`
	Tags  []string  `json:"tags"`
	Added time.Time `json:"added"`
}

type Store struct {
	path string
	list []Bookmark
	next int64
}

func Load(path string) (*Store, error) {
	s := &Store{path: path, next: 1}
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return s, nil
		}
		return nil, err
	}
	if len(data) == 0 {
		return s, nil
	}
	if err := json.Unmarshal(data, &s.list); err != nil {
		return nil, err
	}
	for _, b := range s.list {
		if b.ID >= s.next {
			s.next = b.ID + 1
		}
	}
	return s, nil
}

func (s *Store) Save() error {
	data, err := json.MarshalIndent(s.list, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.path, data, 0o644)
}

func (s *Store) Add(url, title string, tags []string) (Bookmark, error) {
	b := Bookmark{
		ID:    s.next,
		URL:   strings.TrimSpace(url),
		Title: strings.TrimSpace(title),
		Tags:  tags,
		Added: time.Now().Truncate(time.Second),
	}
	if b.URL == "" {
		return Bookmark{}, fmt.Errorf("URL 不能为空")
	}
	s.next++
	s.list = append(s.list, b)
	return b, nil
}

func (s *Store) List(tag string) []Bookmark {
	if tag == "" {
		out := make([]Bookmark, len(s.list))
		copy(out, s.list)
		return out
	}
	var out []Bookmark
	for _, b := range s.list {
		for _, t := range b.Tags {
			if strings.EqualFold(t, tag) {
				out = append(out, b)
				break
			}
		}
	}
	return out
}

func (s *Store) Search(q string) []Bookmark {
	q = strings.ToLower(q)
	var out []Bookmark
	for _, b := range s.list {
		if strings.Contains(strings.ToLower(b.URL), q) || strings.Contains(strings.ToLower(b.Title), q) {
			out = append(out, b)
		}
	}
	return out
}

func (s *Store) Delete(id int64) bool {
	for i, b := range s.list {
		if b.ID == id {
			s.list = append(s.list[:i], s.list[i+1:]...)
			return true
		}
	}
	return false
}

func (s *Store) Tags() []string {
	seen := map[string]bool{}
	for _, b := range s.list {
		for _, t := range b.Tags {
			seen[t] = true
		}
	}
	var out []string
	for t := range seen {
		out = append(out, t)
	}
	return out
}

func SortedTags(tags []string) []string {
	sorted := make([]string, len(tags))
	copy(sorted, tags)
	// 简单排序，不引入 sort 包依赖（调用方可以自己排）
	for i := 0; i < len(sorted); i++ {
		for j := i + 1; j < len(sorted); j++ {
			if sorted[i] > sorted[j] {
				sorted[i], sorted[j] = sorted[j], sorted[i]
			}
		}
	}
	return sorted
}
