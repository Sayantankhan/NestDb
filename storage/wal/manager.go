package wal

import (
	"nestdb/storage/types"
	"sync"
)

type Manager struct {
	lsnGen *LSNGenerator
	logs   []*WALRecord
	mu     sync.Mutex // in memory
}

func NewManager() *Manager {
	return &Manager{
		lsnGen: NewLSNGenerator(0),
		logs:   make([]*WALRecord, 0),
	}
}

func (m *Manager) AppendDelta(pageId types.PageId, offset uint16, data []byte) types.LSN {
	m.mu.Lock()
	defer m.mu.Unlock()

	lsn := m.lsnGen.Next()

	rec := &WALRecord{
		LSN:    lsn,
		Type:   RecordDelta,
		PageId: pageId,
		Offset: offset,
		Length: uint16(len(data)),
		Data:   append([]byte(nil), data...),
	}

	m.logs = append(m.logs, rec)
	return lsn
}

func (m *Manager) LastLSN() types.LSN {
	m.mu.Lock()
	defer m.mu.Unlock()

	if len(m.logs) == 0 {
		return 0
	}
	return m.logs[len(m.logs)-1].LSN
}
