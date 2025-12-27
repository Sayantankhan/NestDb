package test

import (
	"context"
	"nestdb/internal/logger"
	"nestdb/storage/bufferpool"
	"nestdb/storage/disk"
	"nestdb/storage/page/allocator"
	"os"
	"path/filepath"
	"testing"
)

// TestWAL_CreateWriteRecover validates:
// 1. WAL file creation
// 2. WAL append on page modification
// 3. REDO recovery after crash
func TestWAL_CreateWriteRecover(t *testing.T) {
	// Phase 1: Normal execution (before crash)
	ctx := context.Background()

	log := logger.NewLogger(logger.INFO)
	baseDir := filepath.Join("data", "wal_e2e_test")

	_ = os.RemoveAll(baseDir)
	assertNoError(t, os.MkdirAll(baseDir, 0755))
	defer os.RemoveAll(baseDir)
	defer os.RemoveAll("data")

	log.Info("Creating Multi-File Disk Manager %s", baseDir)
	dm, err := disk.NewMultiFileDiskManager(
		baseDir,
		disk.PagesPerFile,
	)
	assertNoError(t, err)

	log.Info("Creating Page Allocator ")
	pa, err := allocator.NewPageAllocator(dm)
	assertNoError(t, err)

	log.Info("Creating Buffer Pool of Size 5")
	bp := bufferpool.NewBufferPool(
		5, pa, bufferpool.NewLRUPolicy(),
	)

	log.Info("Extracting WAL Manager from buffer pool")
	walMgr := bp.WalManager()
	walFile := walMgr.File()

	log.Info("Reading Wal File ")
	info, err := walFile.Stat()
	assertNoError(t, err)
	assertTrue(t, info.Size() == 0, "wal file is empty, expected data")

	log.Info("Creating new pages via BufferPool")
	pageAId, p1, err := bp.NewPage(ctx)
	assertNoError(t, err)

	pageBId, p2, err := bp.NewPage(ctx)
	assertNoError(t, err)

	log.Info("Writing records under WAL control")
	_, err = bp.InsertRecord(ctx, pageAId, []byte("Page-A"))
	assertNoError(t, err)
	slotB, err := bp.InsertRecord(ctx, pageBId, []byte("Page-B"))
	assertNoError(t, err)

	rec, err := p1.Get(0)
	assertNoError(t, err)
	assertEqual(t, string(rec), "Page-A")
	rec, err = p2.Get(0)
	assertNoError(t, err)
	assertEqual(t, string(rec), "Page-B")

	// WAL must contain data
	log.Info("Reading Wal File ")
	info, err = walFile.Stat()
	assertNoError(t, err)
	assertTrue(t, info.Size() > 0, "wal file is empty, expected data")

	// =================================================
	// Simulate crash (drop all in-memory state)
	// Restart + REDO recovery
	// =================================================
	log.Info("======== Simulating crash ========")
	bp = nil
	pa = nil
	dm = nil
	walMgr = nil

	log.Info("Restarting Disk Manager")
	dm2, err := disk.NewMultiFileDiskManager(baseDir, disk.PagesPerFile)
	assertNoError(t, err)

	log.Info("Restarting Page Allocator")
	pa2, err := allocator.NewPageAllocator(dm2)
	assertNoError(t, err)

	log.Info("Creating Buffer Pool of Size 5")
	bp2 := bufferpool.NewBufferPool(
		5, pa2, bufferpool.NewLRUPolicy(),
	)

	log.Info("Running WAL REDO recovery")
	assertNoError(t, bp2.WalManager().RecoverStateFromCheckpoint(0, pa2))

	pgA, err := pa2.GetPage(pageAId)
	assertNoError(t, err)

	pgB, err := pa2.GetPage(pageBId)
	assertNoError(t, err)

	rec, err = pgA.Get(0)
	assertNoError(t, err)
	assertEqual(t, "Page-A", string(rec))

	rec, err = pgB.Get(0)
	assertNoError(t, err)
	assertEqual(t, "Page-B", string(rec))

	log.Info("Removing Page-B")
	err = bp2.DeleteRecord(ctx, pgB.ID(), slotB)
	log.Info("Removing Page-B Error %s", err)
	pgB2, err := bp2.FetchPage(ctx, pgB.ID())
	assertNoError(t, err)

	_, err = pgB2.Get(0)
	assertError(t, err)

	// =================================================
	// Simulate crash (drop all in-memory state)
	// Restart + REDO recovery
	// =================================================
	log.Info("======== Simulating crash ========")
	bp2 = nil
	pa2 = nil
	dm2 = nil

	log.Info("Restarting Disk Manager")
	dm3, err := disk.NewMultiFileDiskManager(baseDir, disk.PagesPerFile)
	assertNoError(t, err)

	log.Info("Restarting Page Allocator")
	pa3, err := allocator.NewPageAllocator(dm3)
	assertNoError(t, err)

	log.Info("Creating Buffer Pool of Size 5")
	bp3 := bufferpool.NewBufferPool(
		5, pa3, bufferpool.NewLRUPolicy(),
	)

	log.Info("Running WAL REDO recovery")
	assertNoError(t, bp3.WalManager().RecoverStateFromCheckpoint(0, pa3))

	pgA1, err := pa3.GetPage(pageAId)
	assertNoError(t, err)

	rec, err = pgA1.Get(0)
	assertNoError(t, err)
	assertEqual(t, "Page-A", string(rec))

	pgB1, err := pa3.GetPage(pageBId)
	assertNoError(t, err)

	rec, err = pgB1.Get(0)
	assertError(t, err)

}
