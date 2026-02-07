package wal

import (
	"fmt"
	"nestdb/internal/config"
	"nestdb/internal/utitlity"
	"nestdb/storage/types"
	"os"
	"path/filepath"
	"sync"
	"time"
)

type Manager struct {
	file    *os.File
	dir     string
	segment uint32

	mu sync.Mutex // in memory

	// adding group commit
	waiters []Waiter
	flushCh chan struct{}
}

func NewManager() (*Manager, error) {
	if err := utitlity.CreateDirectory(config.WAL_DIRECTORY); err != nil {
		return nil, err
	}

	seg := uint32(1)
	entries, _ := os.ReadDir(config.WAL_DIRECTORY)
	for _, e := range entries {
		var s uint32
		if _, err := fmt.Sscanf(e.Name(), "wal_%06d.log", &s); err == nil {
			if s >= seg {
				seg = s
			}
		}
	}

	m := &Manager{
		dir:     config.WAL_DIRECTORY,
		flushCh: make(chan struct{}, 1),
	}

	if err := m.openSegment(seg); err != nil {
		return nil, err
	}

	go m.flushBg()
	return m, nil
}

func (m *Manager) File() *os.File {
	return m.file
}

// On Disk WAL Layout
// | RecordType () | PageId (8) | Data (N) |
func (m *Manager) AppendInsert(pageId types.PageId, record []byte) types.LSN {

	lsn, _ := m.appendToWAL(&WALRecord{
		Type:   RecordInsert,
		PageId: types.PageId(pageId),
		Data:   record,
	})

	return lsn
}

// On Disk WAL Layout
// | RecordType () | PageId (8) | SlotId () | Data (N) |
func (m *Manager) AppendUpdate(pageId types.PageId, slotId types.SlotId, record []byte) types.LSN {

	lsn, _ := m.appendToWAL(&WALRecord{
		Type:   RecordUpdate,
		PageId: types.PageId(pageId),
		SlotId: types.SlotId(slotId),
		Data:   record,
	})

	return lsn
}

// On Disk WAL Layout
// | RecordType () | PageId (8) | SlotId () |
func (m *Manager) AppendDelete(pageId types.PageId, slotId types.SlotId) types.LSN {

	lsn, _ := m.appendToWAL(&WALRecord{
		Type:   RecordDelete,
		PageId: types.PageId(pageId),
		SlotId: types.SlotId(slotId),
	})

	return lsn
}

func (m *Manager) Truncate(checkpointLSN types.LSN) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	fmt.Printf("Truncate Called for lsn %v", checkpointLSN)
	ckptSeg := checkpointLSN.Segment()

	segs, err := m.listSegements()
	if err != nil {
		return err
	}

	for _, seg := range segs {
		// delete only segments strictly before checkpoint segment
		if seg < ckptSeg {
			path := filepath.Join(m.dir, walSegementName(seg))
			if err := os.Remove(path); err != nil {
				return err
			}
		}
	}

	return nil
}

func (m *Manager) FlushToDisk(lsn types.LSN) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	return m.Sync()
}

func (walMgr *Manager) WaitForLSN(lsn types.LSN) error {
	done := make(chan struct{})

	walMgr.mu.Lock()
	walMgr.waiters = append(walMgr.waiters, Waiter{lsn: lsn, done: done})
	walMgr.mu.Unlock()

	select {
	case walMgr.flushCh <- struct{}{}:
	default:
	}

	<-done
	return nil
}

func (walMgr *Manager) Sync() error {
	if walMgr.file == nil {
		return nil
	}
	return walMgr.file.Sync()
}

func (walMgr *Manager) flushBg() {
	ticker := time.NewTicker(200 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-walMgr.flushCh:
			walMgr.doSync()
		case <-ticker.C:
			walMgr.doSync()
		}
	}
}

func (walMgr *Manager) doSync() {
	walMgr.mu.Lock()
	defer walMgr.mu.Unlock()

	if err := walMgr.Sync(); err != nil {
		panic(err)
	}

	for _, w := range walMgr.waiters {
		close(w.done)
	}

	walMgr.waiters = nil
}
