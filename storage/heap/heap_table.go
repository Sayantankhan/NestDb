package heap

import (
	"context"
	"nestdb/storage/bufferpool"
	"nestdb/storage/catalog"
	"nestdb/storage/types"
	"sync"
)

type HeapTable struct {
	mu sync.Mutex

	tableId types.TableId
	name    string

	file *HeapFile
	bp   *bufferpool.BufferPool
}

func NewHeapTable(meta *catalog.TableMeta, bp *bufferpool.BufferPool) *HeapTable {
	return &HeapTable{
		tableId: meta.TableId,
		name:    meta.Name,
		file:    &HeapFile{FileId: meta.FileId},
		bp:      bp,
	}
}

func (t *HeapTable) Insert(ctx context.Context, record []byte) (types.PageId, types.SlotId, error) {
	t.mu.Lock()
	defer t.mu.Unlock()

	pid, page, err := t.bp.AllocateAndFetchPage(ctx, t.file.FileId)
	if err != nil {
		return types.PageId(0), 0, err
	}

	slot, err := page.Insert(record)
	if err != nil {
		return types.PageId(0), 0, err
	}

	if err := t.bp.UnpinPage(pid, true); err != nil {
		return types.PageId(0), 0, err
	}

	return pid, slot, nil
}
