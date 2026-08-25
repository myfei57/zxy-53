package ns

import (
	"errors"
	"strings"
	"sync"
)

type Scope struct {
	Name     string
	Region   string
	Owner    string
	Capacity int
}

type Registry struct {
	mu    sync.RWMutex
	items map[string]Scope
	order []string
}

func NewRegistry() *Registry {
	return &Registry{items: make(map[string]Scope)}
}

func (r *Registry) Register(scope Scope) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	name := strings.TrimSpace(scope.Name)
	if name == "" {
		return errors.New("namespace name is required")
	}
	if _, exists := r.items[name]; exists {
		return errors.New("namespace already registered")
	}
	r.items[name] = scope
	r.order = append(r.order, name)
	return nil
}

func (r *Registry) Lookup(name string) (Scope, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	scope, ok := r.items[name]
	return scope, ok
}

func (r *Registry) Remove(name string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.items[name]; !ok {
		return errors.New("namespace not found")
	}
	delete(r.items, name)
	for i, item := range r.order {
		if item == name {
			r.order = append(r.order[:i], r.order[i+1:]...)
			break
		}
	}
	return nil
}

func (r *Registry) List() []Scope {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]Scope, 0, len(r.order))
	for _, name := range r.order {
		out = append(out, r.items[name])
	}
	return out
}

func (r *Registry) Count() int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return len(r.items)
}
