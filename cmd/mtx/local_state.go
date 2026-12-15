package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"

	"mtx/internal/core"
	"mtx/internal/ui"
)

type localState struct {
	mu     sync.Mutex
	path   string
	Themes map[string]string              `json:"themes,omitempty"`
	Marks  map[string]map[string]ui.Mark  `json:"marks,omitempty"`
	Rules  map[string][]core.SuppressRule `json:"suppress,omitempty"`
}

func loadLocalState(path string) *localState {
	s := &localState{path: path, Themes: map[string]string{}, Marks: map[string]map[string]ui.Mark{}, Rules: map[string][]core.SuppressRule{}}
	b, err := os.ReadFile(path)
	if err != nil || len(b) == 0 {
		return s
	}
	_ = json.Unmarshal(b, s)
	if s.Themes == nil {
		s.Themes = map[string]string{}
	}
	if s.Marks == nil {
		s.Marks = map[string]map[string]ui.Mark{}
	}
	if s.Rules == nil {
		s.Rules = map[string][]core.SuppressRule{}
	}
	return s
}

func (s *localState) saveLocked() error {
	if err := os.MkdirAll(filepath.Dir(s.path), 0o700); err != nil {
		return err
	}
	b, err := json.Marshal(s)
	if err != nil {
		return err
	}
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, s.path)
}

func (s *localState) Theme(teamID string) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.Themes[teamID]
}

func (s *localState) SetTheme(teamID, name string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if name == "" {
		delete(s.Themes, teamID)
	} else {
		s.Themes[teamID] = name
	}
	_ = s.saveLocked()
}

func (s *localState) Suppression(teamID string) *core.Suppression {
	s.mu.Lock()
	defer s.mu.Unlock()
	return core.NewSuppression(append([]core.SuppressRule(nil), s.Rules[teamID]...))
}

func (s *localState) AddSuppression(teamID string, rule core.SuppressRule) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	rules := s.Rules[teamID]
	for _, r := range rules {
		if r == rule {
			return nil
		}
	}
	s.Rules[teamID] = append(rules, rule)
	return s.saveLocked()
}

func (s *localState) RemoveSuppression(teamID string, rule core.SuppressRule) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	rules := s.Rules[teamID]
	out := rules[:0]
	for _, r := range rules {
		if r != rule {
			out = append(out, r)
		}
	}
	if len(out) == 0 {
		delete(s.Rules, teamID)
	} else {
		s.Rules[teamID] = out
	}
	return s.saveLocked()
}

func (s *localState) UpsertMark(teamID, letter string, m ui.Mark) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	mm := s.Marks[teamID]
	if mm == nil {
		mm = map[string]ui.Mark{}
		s.Marks[teamID] = mm
	}
	mm[letter] = m
	return s.saveLocked()
}

func (s *localState) ListMarks(teamID string) ([]ui.Mark, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	mm := s.Marks[teamID]
	out := make([]ui.Mark, 0, len(mm))
	for _, m := range mm {
		out = append(out, m)
	}
	return out, nil
}

func (s *localState) DeleteMark(teamID, letter string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if mm := s.Marks[teamID]; mm != nil {
		delete(mm, letter)
		if len(mm) == 0 {
			delete(s.Marks, teamID)
		}
	}
	return s.saveLocked()
}

func (s *localState) MarksPersistStore() ui.MarksPersistStore {
	return ui.NewMarksPersistStore(ui.MarksPersistStoreFuncs{
		Upsert: s.UpsertMark,
		List:   s.ListMarks,
		Delete: s.DeleteMark,
	})
}

func (s *localState) SuppressionService() core.SuppressionService {
	return core.NewSuppressionService(s.Suppression, s.AddSuppression, s.RemoveSuppression)
}
