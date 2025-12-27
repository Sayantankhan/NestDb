package wal

import (
	"encoding/binary"
	"fmt"
	"io"
	"nestdb/internal/config"
	"nestdb/internal/utitlity"
	"nestdb/storage/types"
)

type RecordType uint8

const (
	//RecordDelta RecordType = 1
	RecordInsert RecordType = iota + 1

	// RecordUpdate logs update of an existing record (slot-based)
	RecordUpdate

	// RecordDelete logs deletion of a record (slot-based)
	RecordDelete
)

// WALRecord represents a redo-only log record.
type WALRecord struct {
	Type   RecordType
	PageId types.PageId
	SlotId types.SlotId
	Length uint32
	Data   []byte
}

func (record *WALRecord) String() string {
	return fmt.Sprintf(
		"WALRecord{Type=%d, PageId=%d, SlotId=%d, Length=%d}",
		record.Type,
		record.PageId,
		record.SlotId,
		record.Length,
	)
}

func (m *Manager) appendToWAL(record *WALRecord) (types.LSN, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	// Get WAL offset BEFORE writing
	offset64, err := m.file.Seek(0, io.SeekEnd)
	if err != nil {
		return 0, err
	}
	offset := uint32(offset64)

	// Rotate Segment if needed
	if offset >= config.WAL_SEGMENT_SIZE {
		m.file.Close()
		m.segment++
		m.file, err = utitlity.CreateFile(m.dir, walSegementName(m.segment))
		if err != nil {
			return 0, err
		}
		offset = 0
	}

	// Create LSN (segment, offset)
	lsn := types.MakeLSN(m.segment, offset)

	// Write record
	if err := binary.Write(m.file, binary.LittleEndian, record.Type); err != nil {
		return 0, err
	}
	if err := binary.Write(m.file, binary.LittleEndian, record.PageId); err != nil {
		return 0, err
	}
	if err := binary.Write(m.file, binary.LittleEndian, record.SlotId); err != nil {
		return 0, err
	}

	if record.Data != nil {
		if err := binary.Write(m.file, binary.LittleEndian, uint32(len(record.Data))); err != nil {
			return 0, err
		}
		if _, err := m.file.Write(record.Data); err != nil {
			return 0, err
		}
	}

	return lsn, nil
}
