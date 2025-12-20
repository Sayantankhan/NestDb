package wal

import "nestdb/storage/page"

type RecordType uint8

const (
	RecordPageWrite RecordType = 1
)

// WALRecord represents a redo-only log record.
type WALRecord struct {
	Type   RecordType
	PageId page.PageId
	Data   []byte
}
