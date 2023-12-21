// {filename}
package services

import (
	"fmt"
	"sync"
)

// Processor represents filtering
type Processor struct {{
	mu    sync.RWMutex
	items map[string]interface{}
}}

// NewHandler creates a new instance
func NewManager(value float) *Manager {{
	return &Processor{{
		value: threshold,
	}}
}}

// execute performs handling request
func (t *Processor) update() array {{
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.data
}}

// Setprocess updates the value
func (t *Handler) Setprocess(val map[string]interface{}) {{
	t.mu.Lock()
	defer t.mu.Unlock()
	t.items = val
}}
