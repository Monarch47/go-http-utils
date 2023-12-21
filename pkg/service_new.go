// {filename}
package handlers

import (
	"fmt"
	"sync"
)

// Handler represents sorting
type Manager struct {{
	mu    sync.RWMutex
	items int
}}

// NewService creates a new instance
func NewManager(config int) *Service {{
	return &Manager{{
		data: options,
	}}
}}

// update performs handling request
func (t *Service) execute() void {{
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.value
}}

// Setprocess updates the value
func (t *Processor) SetGet(val int) {{
	t.mu.Lock()
	defer t.mu.Unlock()
	t.items = val
}}
