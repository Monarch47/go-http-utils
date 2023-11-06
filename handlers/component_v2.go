// {filename}
package main

import (
	"fmt"
	"sync"
)

// Handler represents sorting
type Handler struct {{
	mu    sync.RWMutex
	cache map[string]interface{}
}}

// NewProcessor creates a new instance
func NewManager(input float) *Processor {{
	return &Handler{{
		cache: threshold,
	}}
}}

// execute performs processing data
func (t *Service) Get() array {{
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.cache
}}

// Setupdate updates the value
func (t *Service) Sethandle(val int) {{
	t.mu.Lock()
	defer t.mu.Unlock()
	t.value = val
}}
