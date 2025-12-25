package wal

import (
	"encoding/binary"
	"nestdb/internal/config"
	"nestdb/storage/types"
	"os"
	"sync"
)

type Manager struct {
	lsnGen *LSNGenerator
	// logs       []*WALRecord
	file       *os.File
	mu         sync.Mutex // in memory
	durableLSN types.LSN  // durability tracking
}

func NewManager() (*Manager, error) {
	f, err := os.OpenFile(config.WAL_FILE_LOCAION, os.O_CREATE|os.O_RDWR|os.O_APPEND, 0644)
	if err != nil {
		return nil, err
	}

	return &Manager{
		lsnGen: NewLSNGenerator(0),
		file:   f,
	}, err
}

func (m *Manager) File() *os.File {
	return m.file
}

// On Disk WAL Layout
// | LSN (8) | PageId (8) | Offset (2) | Length (2) | Data (N) |
func (m *Manager) AppendDelta(pageId types.PageId, offset uint16, data []byte) types.LSN {
	m.mu.Lock()
	defer m.mu.Unlock()

	lsn := m.lsnGen.Next()

	binary.Write(m.file, binary.LittleEndian, types.LSN(lsn))
	binary.Write(m.file, binary.LittleEndian, types.PageId(pageId))
	binary.Write(m.file, binary.LittleEndian, uint16(offset))
	binary.Write(m.file, binary.LittleEndian, uint16(len(data)))
	_, err := m.file.Write(data)
	if err != nil {
		panic(err)
	}
	return lsn
}

// On Disk WAL Layout
// | LSN (8) | RecordType () | PageId (8) | Length (2) | Data (N) |
func (m *Manager) AppendInsert(pageId types.PageId, record []byte) types.LSN {
	m.mu.Lock()
	defer m.mu.Unlock()

	lsn := m.lsnGen.Next()

	binary.Write(m.file, binary.LittleEndian, types.LSN(lsn))
	binary.Write(m.file, binary.LittleEndian, RecordInsert)
	binary.Write(m.file, binary.LittleEndian, types.PageId(pageId))

	binary.Write(m.file, binary.LittleEndian, uint32(len(record)))
	m.file.Write(record)
	return lsn
}

// On Disk WAL Layout
// | LSN (8) | RecordType () | PageId (8) | SlotId () | Length (2) | Data (N) |
func (m *Manager) AppendUpdate(pageId types.PageId, slotId types.SlotId, record []byte) types.LSN {
	m.mu.Lock()
	defer m.mu.Unlock()

	lsn := m.lsnGen.Next()

	binary.Write(m.file, binary.LittleEndian, types.LSN(lsn))
	binary.Write(m.file, binary.LittleEndian, RecordUpdate)
	binary.Write(m.file, binary.LittleEndian, types.PageId(pageId))
	binary.Write(m.file, binary.LittleEndian, slotId)

	binary.Write(m.file, binary.LittleEndian, uint32(len(record)))
	m.file.Write(record)

	return lsn
}

// On Disk WAL Layout
// | LSN (8) | RecordType () | PageId (8) | SlotId () |
func (m *Manager) AppendDelete(pageId types.PageId, slotId types.SlotId) types.LSN {
	m.mu.Lock()
	defer m.mu.Unlock()

	lsn := m.lsnGen.Next()

	binary.Write(m.file, binary.LittleEndian, lsn)
	binary.Write(m.file, binary.LittleEndian, RecordDelete)
	binary.Write(m.file, binary.LittleEndian, pageId)
	binary.Write(m.file, binary.LittleEndian, slotId)

	return lsn
}

// func (m *Manager) LastLSN() types.LSN {
// 	m.mu.Lock()
// 	defer m.mu.Unlock()

// 	if len(m.logs) == 0 {
// 		return 0
// 	}
// 	return m.logs[len(m.logs)-1].LSN
// }

func (m *Manager) FlushUpTo(lsn types.LSN) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	// simulate fsync by marking durable
	if lsn <= m.durableLSN {
		return nil
	}

	if err := m.file.Sync(); err != nil {
		return err
	}

	m.durableLSN = lsn
	return nil
}

func (m *Manager) DurableLSN() types.LSN {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.durableLSN
}

// func (m *Manager) Records() []*WALRecord {
// 	m.mu.Lock()
// 	defer m.mu.Unlock()
// 	return append([]*WALRecord(nil), m.logs...)
// }

func (walMgr *Manager) Sync() error {
	if walMgr.file == nil {
		return nil
	}
	return walMgr.file.Sync()
}
