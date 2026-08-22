package service

import "sync"

type keyedLocks struct {
	mu sync.Mutex
	m  map[string]*sync.Mutex
}

func (k *keyedLocks) lock(key string) func() {
	k.mu.Lock()
	if k.m == nil {
		k.m = map[string]*sync.Mutex{}
	}
	item := k.m[key]
	if item == nil {
		item = &sync.Mutex{}
		k.m[key] = item
	}
	k.mu.Unlock()
	item.Lock()
	return item.Unlock
}
