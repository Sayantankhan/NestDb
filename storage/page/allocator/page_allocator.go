package allocator

import (
	"fmt"
	"nestdb/storage/disk"
	"nestdb/storage/page"
	"nestdb/storage/page/freelist"
	"nestdb/storage/types"
	"sync"
)

type SimplePageAllocator struct {
	dm       disk.DiskManager
	freeList freelist.FreeList
	mu       sync.Mutex
}

// func NewPageAllocator(dm DiskManager, freelist FreeList) *SimplePageAllocator {
// 	return &SimplePageAllocator{
// 		dm:       dm,
// 		freeList: freelist,
// 	}
// }

func NewPageAllocator(dm disk.DiskManager) (*SimplePageAllocator, error) {
	freelist, err := freelist.LoadFreeList(dm)
	if err != nil {
		return nil, err
	}

	return &SimplePageAllocator{
		dm:       dm,
		freeList: freelist,
	}, nil
}

func (pagealloc *SimplePageAllocator) AllocatePage() (types.PageId, error) {
	pagealloc.mu.Lock()
	defer pagealloc.mu.Unlock()

	if id, ok := pagealloc.freeList.Pop(); ok {
		return id, nil
	}

	id := pagealloc.dm.AllocatePageId()
	if id == page.MetaPageId {
		id = pagealloc.dm.AllocatePageId()
	}
	return id, nil
}

func (pagealloc *SimplePageAllocator) AllocatePageForFile(fileId types.FileID) (types.PageId, error) {
	pagealloc.mu.Lock()
	defer pagealloc.mu.Unlock()

	if id, ok := pagealloc.freeList.Pop(); ok {
		return id, nil
	}

	id := pagealloc.dm.AllocatePageId()
	if id == page.MetaPageId {
		id = pagealloc.dm.AllocatePageId()
	}
	return id, nil
}

func (pagealloc *SimplePageAllocator) FreePage(id types.PageId) error {
	pagealloc.mu.Lock()
	defer pagealloc.mu.Unlock()

	pagealloc.freeList.Push(id)
	return nil
}

func (pagealloc *SimplePageAllocator) GetPage(id types.PageId) (page.Page, error) {
	raw, err := pagealloc.dm.ReadPage(id)
	if err != nil {
		return nil, err
	}

	page := &page.SlottedPage{}
	if err := page.Deserialize(raw); err != nil {
		return nil, err
	}

	return page, nil
}

func (pagealloc *SimplePageAllocator) GetOrCreatePage(id types.PageId) (page.Page, error) {
	existing_page, err := pagealloc.GetPage(id)
	if err == nil {
		return existing_page, nil
	}

	new_page := page.NewSlottedPage(id)

	if err := pagealloc.WritePage(new_page); err != nil {
		return nil, err
	}

	return new_page, nil
}

func (pagealloc *SimplePageAllocator) WritePage(page page.Page) error {
	data := page.Serialize()
	return pagealloc.dm.WritePage(page.ID(), data)
}

func (pagealloc *SimplePageAllocator) String() string {
	return fmt.Sprintf("PageAllocator(dm=%T)", pagealloc.dm)
}
