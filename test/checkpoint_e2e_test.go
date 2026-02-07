package test

import (
	"context"
	"nestdb/internal/logger"
	"nestdb/storage/bufferpool"
	"nestdb/storage/checkpoint"
	"nestdb/storage/disk"
	"nestdb/storage/page/allocator"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"
)

func TestCheckpoint_e2e(t *testing.T) {
	ctx := context.Background()

	log := logger.NewLogger(logger.INFO)
	baseDir := filepath.Join("data", "chkpoint_e2e_test")
	checkpointDir := filepath.Join("data", "checkpoint")

	_ = os.RemoveAll(baseDir)
	assertNoError(t, os.MkdirAll(baseDir, 0755))
	assertNoError(t, os.MkdirAll(checkpointDir, 0755))
	defer os.RemoveAll("data")

	log.Info("Creating DiskManager, PageAllocator, BufferPool")
	dm, _ := disk.NewMultiFileDiskManager(baseDir, disk.PagesPerFile)
	pa, _ := allocator.NewPageAllocator(dm)
	bp := bufferpool.NewBufferPool(5, pa, bufferpool.NewLRUPolicy())

	log.Info("Creating New Checkpoint Manager")
	ckptMgr := checkpoint.NewManager(5 * time.Second)
	ckptMgr.Start(bp)

	log.Info("Creating a new Page")
	pageId, _, err := bp.NewPage(ctx)
	assertNoError(t, err)

	log.Info("Extracting WAL Manager from buffer pool")
	walMgr := bp.WalManager()
	walFile := walMgr.File()

	log.Info("Reading Wal File ")
	info, err := walFile.Stat()
	assertNoError(t, err)
	assertTrue(t, info.Size() == 0, "Expeected: WAL File should be empty")

	// Create Page
	log.Info("Inserting New Record - A")
	_, err = bp.InsertRecord(ctx, pageId, []byte("A record"))
	assertNoError(t, err)

	log.Info("Inserting New Record - B")
	_, err = bp.InsertRecord(ctx, pageId, []byte("B record"))
	assertNoError(t, err)

	log.Info("Reading Wal File ")
	info, err = walFile.Stat()
	assertNoError(t, err)
	assertTrue(t, info.Size() > 0, "Expeected: WAL File should not be empty")

	// Checkpoint
	log.Info("Creating Checkpoint")
	err = ckptMgr.CheckPoint()
	assertNoError(t, err)

	log.Info("Getting Checkpoint LSN")
	checkpointLSN := ckptMgr.CheckPointLSN()
	assertTrue(t, checkpointLSN > 0, "Expected: Checkpoint LSN greater than 0")

	log.Info("Inserting New Record - C")
	slotc, err := bp.InsertRecord(ctx, pageId, []byte("C record"))
	assertNoError(t, err)

	// Crash
	log.Info("Simulating Crashes")
	bp = nil
	pa = nil
	dm = nil
	ckptMgr = nil

	log.Info("Creating new DiskManager, PageAllocator, BufferPool")
	dm2, _ := disk.NewMultiFileDiskManager(baseDir, disk.PagesPerFile)
	pa2, _ := allocator.NewPageAllocator(dm2)
	bp2 := bufferpool.NewBufferPool(5, pa2, bufferpool.NewLRUPolicy())

	ckptMgr2 := checkpoint.NewManager(2 * time.Second)
	startlSN2, err := ckptMgr2.LoadCheckPoint()
	log.Info("Loaded Checkpoint to recover upto %s", startlSN2)
	assertNoError(t, err)

	pg2, err := pa2.GetPage(pageId)
	assertNoError(t, err)

	r0, _ := pg2.Get(0)
	r1, _ := pg2.Get(1)

	assertEqual(t, string(r0), "A record")
	assertEqual(t, string(r1), "B record")

	log.Info("Doing WAL Recovery %s", startlSN2)
	err = bp2.WalManager().Truncate(startlSN2)
	assertNoError(t, err)
	err = bp2.WalManager().RecoverStateFromCheckpoint(startlSN2, pa2)
	assertNoError(t, err)

	pg2, err = pa2.GetPage(pageId)
	assertNoError(t, err)
	r2, err := pg2.Get(slotc)
	assertNoError(t, err)
	assertEqual(t, string(r2), "C record")
}

func TestCheckpointMultipleWAL_e2e(t *testing.T) {
	ctx := context.Background()

	log := logger.NewLogger(logger.INFO)
	baseDir := filepath.Join("data", "chkpoint_e2e_test")
	checkpointDir := filepath.Join("data", "checkpoint")

	_ = os.RemoveAll(baseDir)
	assertNoError(t, os.MkdirAll(baseDir, 0755))
	assertNoError(t, os.MkdirAll(checkpointDir, 0755))
	defer os.RemoveAll("data")

	log.Info("Creating DiskManager, PageAllocator, BufferPool")
	dm, _ := disk.NewMultiFileDiskManager(baseDir, disk.PagesPerFile)
	pa, _ := allocator.NewPageAllocator(dm)
	bp := bufferpool.NewBufferPool(5, pa, bufferpool.NewLRUPolicy())

	log.Info("Creating New Checkpoint Manager")
	ckptMgr := checkpoint.NewManager(5 * time.Second)
	ckptMgr.Start(bp)

	log.Info("Creating a new Page")
	pageId, _, err := bp.NewPage(ctx)
	assertNoError(t, err)

	log.Info("Extracting WAL Manager from buffer pool")
	walMgr := bp.WalManager()
	walFile := walMgr.File()

	log.Info("Reading Wal File ")
	info, err := walFile.Stat()
	assertNoError(t, err)
	assertTrue(t, info.Size() == 0, "Expeected: WAL File should be empty")

	// Create Page
	log.Info("Inserting New Records ")

	for i := 0; i < 100; i++ {
		_, err = bp.InsertRecord(ctx, pageId, []byte("Record "+strconv.Itoa(i)))
		assertNoError(t, err)
	}

	// Checkpoint
	log.Info("Creating Checkpoint")
	err = ckptMgr.CheckPoint()
	assertNoError(t, err)

	lsn := ckptMgr.CheckPointLSN()

	for i := 101; i < 200; i++ {
		_, err = bp.InsertRecord(ctx, pageId, []byte("Record "+strconv.Itoa(i)))
		assertNoError(t, err)
	}

	assertTrue(t, lsn > 0, "Expected: LSN should be greater than 0")
}
