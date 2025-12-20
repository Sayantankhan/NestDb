package freelist

import (
	"nestdb/storage/types"
	"sync"
)

type SimpleFreeList struct {
	mu   sync.Mutex
	list []types.PageId
}

func NewFreeList() *SimpleFreeList {
	return &SimpleFreeList{}
}

func (f *SimpleFreeList) Pop() (types.PageId, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()

	n := len(f.list)
	if n == 0 {
		return 0, false
	}

	id := f.list[n-1]
	f.list = f.list[:n-1]
	return id, true
}

func (f *SimpleFreeList) Push(id types.PageId) {
	f.mu.Lock()
	defer f.mu.Unlock()

	f.list = append(f.list, id)
}
