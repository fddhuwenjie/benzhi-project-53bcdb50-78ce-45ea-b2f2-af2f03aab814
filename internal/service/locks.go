package service

import "sync"

type lockRegistry struct {
	mu    sync.Mutex
	locks map[string]*sync.Mutex
}

func newLockRegistry() *lockRegistry { return &lockRegistry{locks: make(map[string]*sync.Mutex)} }

func (r *lockRegistry) lock(id string) func() {
	r.mu.Lock()
	item := r.locks[id]
	if item == nil {
		item = &sync.Mutex{}
		r.locks[id] = item
	}
	r.mu.Unlock()
	item.Lock()
	return item.Unlock
}
