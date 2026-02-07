package bufferpool

import (
	"context"
	"fmt"
	"nestdb/internal/errors"
	"nestdb/storage/page"
	"nestdb/storage/page/allocator"
	"nestdb/storage/types"
	"nestdb/storage/wal"
	"sync"
)

// BufferPool manages in-memory cached pages (frames).
type BufferPool struct {
	size      int
	frames    []Frame
	pageTable map[types.PageId]int // PageID -> frameID
	freeList  []int

	policy    EvictionPolicy
	allocator *allocator.SimplePageAllocator

	wal *wal.Manager
	mu  sync.Mutex
}

// NewBufferPool creates a buffer pool with fixed number of frames.
func NewBufferPool(
	size int,
	allocator *allocator.SimplePageAllocator,
	policy EvictionPolicy,
) *BufferPool {

	free := make([]int, size)
	for i := 0; i < size; i++ {
		free[i] = i
	}

	walMgr, err := wal.NewManager()
	if err != nil {
		fmt.Printf("error %s", err)
		panic(err)
	}

	return &BufferPool{
		size:      size,
		frames:    make([]Frame, size),
		pageTable: make(map[types.PageId]int),
		freeList:  free,
		policy:    policy,
		allocator: allocator,
		wal:       walMgr,
	}
}

func (bp *BufferPool) WalManager() *wal.Manager {
	return bp.wal
}

// getFreeFrame returns a free frame ID, evicting if necessary.
func (bp *BufferPool) getFreeFrame() (int, error) {
	// Check :: Free frame available
	if len(bp.freeList) > 0 {
		frameid := bp.freeList[len(bp.freeList)-1]
		bp.freeList = bp.freeList[:len(bp.freeList)-1]
		return frameid, nil
	}

	// else Evict via policy
	victim, ok := bp.policy.Victim()
	if !ok {
		return 0, errors.ErrNoFreeFrame
	}

	frame := &bp.frames[victim]

	// Flush dirty page
	fmt.Print("Ensuring WAL Durablility \n")
	if frame.Dirty && frame.Page != nil {

		if err := bp.allocator.WritePage(frame.Page); err != nil {
			return 0, err
		}
	}

	delete(bp.pageTable, frame.PageId)
	bp.frames[victim] = Frame{}
	return victim, nil

}

// FetchPage returns a pinned page from the buffer pool. If the page is not present, it is loaded from disk.
func (bp *BufferPool) FetchPage(
	ctx context.Context,
	pageId types.PageId,
) (page.Page, error) {

	bp.mu.Lock()
	defer bp.mu.Unlock()

	// Page is already cached
	if frameid, ok := bp.pageTable[pageId]; ok {
		frame := &bp.frames[frameid]
		frame.PinCount++
		bp.policy.Pin(frameid)
		return frame.Page, nil
	}

	// else need a new Frame
	frameid, err := bp.getFreeFrame()
	if err != nil {
		return nil, err
	}

	// Load Page from the Disk
	page, err := bp.allocator.GetPage(pageId)
	if err != nil {
		return nil, err
	}

	bp.frames[frameid] = Frame{
		PageId:   pageId,
		Page:     page,
		PinCount: 1,
		Dirty:    false,
	}

	bp.pageTable[pageId] = frameid
	bp.policy.Pin(frameid)

	return page, nil
}

func (bp *BufferPool) NewPage(
	ctx context.Context,
) (types.PageId, page.Page, error) {
	bp.mu.Lock()
	defer bp.mu.Unlock()
	// Allocate page id from allocator
	pageId, err := bp.allocator.AllocatePage()
	if err != nil {
		return 0, nil, err
	}

	frameId, err := bp.getFreeFrame()
	if err != nil {
		return 0, nil, err
	}

	// Create new empty page
	pg := page.NewSlottedPage(pageId)

	bp.frames[frameId] = Frame{
		PageId:   pageId,
		Page:     pg,
		PinCount: 1,
		Dirty:    true, // new page is dirty
	}

	bp.pageTable[pageId] = frameId
	bp.policy.Pin(frameId)

	return pageId, pg, nil
}

func (bp *BufferPool) AllocateAndFetchPage(
	ctx context.Context,
	fileID types.FileID,
) (types.PageId, page.Page, error) {

	pid, err := bp.allocator.AllocatePageForFile(fileID)
	pg, err := bp.FetchPage(ctx, 0)
	return pid, pg, err
}

func (bp *BufferPool) InsertRecord(
	ctx context.Context,
	pageId types.PageId,
	record []byte,
) (types.SlotId, error) {

	pg, err := bp.FetchPage(ctx, pageId)
	if err != nil {
		return 0, err
	}

	lsn := bp.wal.AppendInsert(pageId, record)

	slot, err := pg.Insert(record)
	if err != nil {
		return 0, err
	}

	pg.SetPageLSN(lsn)

	if err := bp.UnpinPage(pageId, true); err != nil {
		return 0, err
	}

	return slot, nil
}

func (bp *BufferPool) DeleteRecord(
	ctx context.Context,
	pageId types.PageId,
	slotId types.SlotId,
) error {
	pg, err := bp.FetchPage(ctx, pageId)
	if err != nil {
		return err
	}

	lsn := bp.wal.AppendDelete(pageId, slotId)

	if err := pg.Delete(slotId); err != nil {
		return err
	}

	pg.SetPageLSN(lsn)

	if err := bp.UnpinPage(pageId, true); err != nil {
		return err
	}

	return nil
}

// UnpinPage decreases the pin count of a page. If dirty is true, the page is marked dirty.
func (bp *BufferPool) UnpinPage(pageId types.PageId, dirty bool) error {
	bp.mu.Lock()
	defer bp.mu.Unlock()

	frameId, ok := bp.pageTable[pageId]
	if !ok {
		return errors.ErrPageBufferNotFound
	}

	frame := &bp.frames[frameId]
	if frame.PinCount == 0 {
		return errors.ErrInvalidUnpin
	}

	frame.PinCount--
	if dirty {
		frame.Dirty = true
	}

	if frame.PinCount == 0 {
		bp.policy.UnPin(frameId)
	}

	return nil
}

// FlushPage flushes a single page to disk, enforcing WAL-before-flush.
func (bp *BufferPool) FlushPage(pageId types.PageId) error {
	bp.mu.Lock()
	defer bp.mu.Unlock()

	frameid, ok := bp.pageTable[pageId]
	if !ok {
		return nil
	}

	frame := &bp.frames[frameid]
	if !frame.Dirty || frame.Page == nil {
		return nil
	}

	if err := bp.allocator.WritePage(frame.Page); err != nil {
		return err
	}

	frame.Dirty = false
	return nil
}

func (bp *BufferPool) FlushAll() error {
	bp.mu.Lock()
	defer bp.mu.Unlock()

	for _, frame := range bp.frames {
		if frame.Page != nil && frame.Dirty {
			if err := bp.allocator.WritePage(frame.Page); err != nil {
				return err
			}
			frame.Dirty = false
		}
	}

	return nil
}

func (bp *BufferPool) FlushAllAndGetLastLSN() (types.LSN, error) {
	bp.mu.Lock()
	defer bp.mu.Unlock()

	var maxLSN types.LSN

	for _, frame := range bp.frames {
		if frame.IsEmpty() || !frame.IsDirty() {
			continue
		}

		pageLSN := frame.Page.PageLSN()

		// WAL-before-data
		if err := bp.wal.WaitForLSN(pageLSN); err != nil {
			return 0, err
		}

		if err := bp.allocator.WritePage(frame.Page); err != nil {
			return 0, err
		}

		frame.Dirty = false

		if pageLSN > maxLSN {
			maxLSN = pageLSN
		}
	}

	return maxLSN, nil
}
