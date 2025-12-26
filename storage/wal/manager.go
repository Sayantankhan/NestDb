package wal

import (
	"fmt"
	"nestdb/internal/config"
	"nestdb/internal/utitlity"
	"nestdb/storage/types"
	"os"
	"sync"
)

type Manager struct {
	file    *os.File
	dir     string
	segment uint32
	mu      sync.Mutex // in memory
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
		dir: config.WAL_DIRECTORY,
	}

	if err := m.openSegment(seg); err != nil {
		return nil, err
	}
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

func (m *Manager) FlushToDisk(lsn types.LSN) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	return m.Sync()
}

// func (m *Manager) Truncate(lsn types.LSN) error {
// 	m.mu.Lock()
// 	defer m.mu.Unlock()

// 	// rotate to new segment
// 	if err := m.file.Close(); err != nil {
// 		return err
// 	}

// 	m.currentSegment++
// 	if err := m.openSegment(m.currentSegment); err != nil {
// 		return err
// 	}

// 	// delete older segments
// 	files, err := os.ReadDir(m.dir)
// 	if err != nil {
// 		return err
// 	}

// 	for _, f := range files {
// 		var seg uint64
// 		if _, err := fmt.Sscanf(f.Name(), "wal_%06d.log", &seg); err == nil {
// 			if seg < m.currentSegment {
// 				_ = os.Remove(filepath.Join(m.dir, f.Name()))
// 			}
// 		}
// 	}

// 	return nil
// }

func (walMgr *Manager) Sync() error {
	if walMgr.file == nil {
		return nil
	}
	return walMgr.file.Sync()
}
