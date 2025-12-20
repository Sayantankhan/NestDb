package freelist

import (
	"nestdb/storage/disk"
	"nestdb/storage/page"
	"nestdb/storage/types"
	"sync"
)

type PersistentFreeList struct {
	mu   sync.Mutex
	list []types.PageId
	dm   disk.DiskManager
	meta *page.MetaPage
}

func LoadFreeList(dm disk.DiskManager) (*PersistentFreeList, error) {
	raw, err := dm.ReadPage(page.MetaPageId)
	meta := page.NewMetaPage()

	if err == nil {
		_ = meta.Deserialize(raw)
	}

	fl := &PersistentFreeList{
		dm:   dm,
		meta: meta,
		list: meta.FreePages,
	}

	return fl, nil
}

func (f *PersistentFreeList) Pop() (types.PageId, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()

	n := len(f.list)
	if n == 0 {
		return 0, false
	}

	id := f.list[n-1]
	f.list = f.list[:n-1]
	f.flush()
	return id, true
}

func (f *PersistentFreeList) Push(id types.PageId) {
	f.mu.Lock()
	defer f.mu.Unlock()

	f.list = append(f.list, id)
	f.flush()
}

func (f *PersistentFreeList) flush() {
	f.meta.FreePages = f.list
	f.meta.FreeListCount = uint32(len(f.list))
	_ = f.dm.WritePage(page.MetaPageId, f.meta.Serialize())
}
