package page

import (
	"nestdb/storage/types"
	"nestdb/storage/wal"
)

const (
	PageSize = 4 * 1024 // 4 KB
)

// type PageId uint64
// type SlotId uint64

type Page interface {
	ID() types.PageId

	Insert(record []byte) (types.SlotId, error)
	InsertWithWal(wal *wal.Manager, record []byte) (types.SlotId, error)
	Get(slot types.SlotId) ([]byte, error)
	Delete(slot types.SlotId) error

	FreeSpace() uint16
	RecordCount() uint16

	IsFull(recordSize int) bool

	Serialize() []byte
	Deserialize([]byte) error
}
