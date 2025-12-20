package test

import (
	"context"
	"nestdb/internal/logger"
	"nestdb/storage/bufferpool"
	"nestdb/storage/disk"
	"nestdb/storage/page"
	"nestdb/storage/page/allocator"
	"os"
	"path/filepath"
	"testing"
)

func create_page(t *testing.T, pa allocator.PageAllocator, msg string) (page.Page, error) {
	pageId, err := pa.AllocatePage()
	assertNoError(t, err)

	page := page.NewSlottedPage(pageId)
	_, err = page.Insert([]byte(msg))
	assertNoError(t, err)
	err = pa.WritePage(page)
	return page, err
}

func TestBufferPool_FetchAndUnpin(t *testing.T) {
	ctx := context.Background()

	log := logger.NewLogger(logger.INFO)
	baseDir := filepath.Join("data", "bufferpool_e2e_test")

	_ = os.RemoveAll(baseDir)
	assertNoError(t, os.MkdirAll(baseDir, 0755))
	defer os.RemoveAll(baseDir)

	log.Info("Creating Multi-File Disk Manager ")
	dm, err := disk.NewMultiFileDiskManager(
		baseDir,
		disk.PagesPerFile,
	)
	assertNoError(t, err)
	defer dm.Close()

	pa, err := allocator.NewPageAllocator(dm)
	assertNoError(t, err)

	log.Info("Creating New BufferPool With LRU Policy")
	bp := bufferpool.NewBufferPool(2, pa, bufferpool.NewLRUPolicy())

	// create a page on disk
	pageA, err := create_page(t, pa, "Inserting Dummy record for BP testing")
	log.Info("Page %s created; error %s", pageA, err)
	pA, err := bp.FetchPage(ctx, pageA.ID())
	assertNoError(t, err)
	rec, err := pA.Get(0)
	assertNoError(t, err)
	assertEqual(t, string(rec), "Inserting Dummy record for BP testing")

	pageB, err := create_page(t, pa, "Inserting Dummy record for BP testing-2")
	log.Info("Page %s created; error %s", pageB, err)
	pB, err := bp.FetchPage(ctx, pageB.ID())
	assertNoError(t, err)
	rec, err = pB.Get(0)
	assertNoError(t, err)
	assertEqual(t, string(rec), "Inserting Dummy record for BP testing-2")

	// UnPin
	assertNoError(t, bp.UnpinPage(pageA.ID(), false))
}

func TestBufferPool_PinnedNotEvicted(t *testing.T) {
	ctx := context.Background()

	log := logger.NewLogger(logger.INFO)
	baseDir := filepath.Join("data", "bufferpool_e2e_test")

	_ = os.RemoveAll(baseDir)
	assertNoError(t, os.MkdirAll(baseDir, 0755))
	defer os.RemoveAll(baseDir)

	log.Info("Creating Multi-File Disk Manager ")
	dm, err := disk.NewMultiFileDiskManager(
		baseDir,
		disk.PagesPerFile,
	)
	assertNoError(t, err)
	defer dm.Close()

	pa, err := allocator.NewPageAllocator(dm)
	assertNoError(t, err)

	log.Info("Creating New BufferPool With LRU Policy; PoolSize: 1")
	bp := bufferpool.NewBufferPool(1, pa, bufferpool.NewLRUPolicy())

	// Page A
	pageIdA, _ := pa.AllocatePage()
	pageA := page.NewSlottedPage(pageIdA)
	pageA.Insert([]byte("A record"))
	pa.WritePage(pageA)

	// Page B
	pageIdB, _ := pa.AllocatePage()
	pageB := page.NewSlottedPage(pageIdB)
	pageB.Insert([]byte("B record"))
	pa.WritePage(pageB)

	// Fetch A and DO NOT unpin
	log.Info("Fetching BufferPool for PageA")
	bp.FetchPage(ctx, pageIdA)
	assertNoError(t, err)

	// Try Fetching B, as Buffer size is 1 and no evictable frame, it should fail
	log.Info("Fetching BufferPool for PageB")
	_, err = bp.FetchPage(ctx, pageIdB)
	log.Info("Trying to remove PageB while not unpining PageA - %s", err)
	assertError(t, err)

	log.Info("UnPinning PageA")
	bp.UnpinPage(pageIdA, true)
	_, err = bp.FetchPage(ctx, pageIdB)
	assertNoError(t, err)
}

func TestBufferPool_DirtyEvictionFlush(t *testing.T) {
	ctx := context.Background()

	log := logger.NewLogger(logger.INFO)
	baseDir := filepath.Join("data", "bufferpool_e2e_test")
	_ = os.RemoveAll(baseDir)
	assertNoError(t, os.MkdirAll(baseDir, 0755))
	defer os.RemoveAll(baseDir)

	dm, err := disk.NewMultiFileDiskManager(baseDir, 10)
	assertNoError(t, err)
	defer dm.Close()

	pa, err := allocator.NewPageAllocator(dm)
	assertNoError(t, err)

	log.Info("Creating New BufferPool With LRU Policy; PoolSize: 1")
	bp := bufferpool.NewBufferPool(1, pa, bufferpool.NewLRUPolicy())

	// Page A
	pageA, err := create_page(t, pa, "Page A")
	assertNoError(t, err)
	// Page B
	pageB, err := create_page(t, pa, "Page B")
	assertNoError(t, err)

	// Fetch A
	pA, err := bp.FetchPage(ctx, pageA.ID())
	assertNoError(t, err)
	// Modify PageA
	pA.Insert([]byte("Page A 0-2"))
	assertNoError(t, bp.UnpinPage(pageA.ID(), true)) // mark dirty

	// Fetch B → must evict A and flush it
	_, err = bp.FetchPage(ctx, pageB.ID())
	assertNoError(t, err)
	assertNoError(t, bp.UnpinPage(pageB.ID(), false))

	// Reload A from disk and verify flush worked
	pA, err = bp.FetchPage(ctx, pageA.ID())
	assertNoError(t, err)

	rec, err := pA.Get(0)
	assertNoError(t, err)
	assertEqual(t, string(rec), "Page A")
	rec, err = pA.Get(1)
	assertNoError(t, err)
	assertEqual(t, string(rec), "Page A 0-2")
}
