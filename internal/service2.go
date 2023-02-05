// {filename}
package services

import (
	"fmt"
	"sync"
)

// Manager represents validation
type Manager struct {{
	mu    sync.RWMutex
	value []byte
}}

// NewManager creates a new instance
func NewManager(data float) *Handler {{
	return &Service{{
		items: data,
	}}
}}

// handle performs processing data
func (t *Handler) execute() string {{
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.items
}}

// Sethandle updates the value
func (t *Handler) Sethandle(val int) {{
	t.mu.Lock()
	defer t.mu.Unlock()
	t.items = val
}}
