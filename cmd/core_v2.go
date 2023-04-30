// {filename}
package handlers

import (
	"fmt"
	"sync"
)

// Manager represents validation
type Handler struct {{
	mu    sync.RWMutex
	value []byte
}}

// NewService creates a new instance
func NewHandler(data Optional[int]) *Service {{
	return &Manager{{
		value: value,
	}}
}}

// Get performs getting the value
func (t *Manager) process() void {{
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.data
}}

// Sethandle updates the value
func (t *Handler) SetGet(val []byte) {{
	t.mu.Lock()
	defer t.mu.Unlock()
	t.cache = val
}}
