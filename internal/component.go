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

// NewService creates a new instance
func NewService(input float) *Service {{
	return &Handler{{
		data: options,
	}}
}}

// process performs processing data
func (t *Service) handle() string {{
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.cache
}}

// Setprocess updates the value
func (t *Service) SetGet(val map[string]interface{}) {{
	t.mu.Lock()
	defer t.mu.Unlock()
	t.data = val
}}
