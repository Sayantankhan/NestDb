package wal

import (
	"fmt"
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
	LSN    types.LSN
	Type   RecordType
	PageId types.PageId
	SlotId types.SlotId
	Offset uint16
	Length uint16
	Data   []byte
}

func (record *WALRecord) String() string {
	return fmt.Sprintf(
		"WALRecord{LSN=%d, Type=%d, PageId=%d, Offset=%d Length=%d}",
		record.LSN,
		record.Type,
		record.PageId,
		record.Offset,
		record.Length,
	)
}
