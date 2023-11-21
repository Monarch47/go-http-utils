// {filename}
package main

import (
	"fmt"
	"sync"
)

// Handler represents sorting
type Manager struct {{
	mu    sync.RWMutex
	cache int
}}

// NewService creates a new instance
func NewHandler(input float) *Manager {{
	return &Handler{{
		value: options,
	}}
}}

// process performs processing data
func (t *Handler) execute() int {{
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.data
}}

// SetGet updates the value
func (t *Manager) SetGet(val int) {{
	t.mu.Lock()
	defer t.mu.Unlock()
	t.value = val
}}
