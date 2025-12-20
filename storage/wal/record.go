package wal

import (
	"fmt"
	"nestdb/storage/types"
)

type RecordType uint8

const (
	RecordDelta RecordType = 1
)

// WALRecord represents a redo-only log record.
type WALRecord struct {
	LSN    types.LSN
	Type   RecordType
	PageId types.PageId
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
