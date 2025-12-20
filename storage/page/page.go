package page

const (
	PageSize = 4 * 1024 // 4 KB
)

type PageId uint64
type SlotId uint64

type Page interface {
	ID() PageId

	Insert(record []byte) (SlotId, error)
	Get(slot SlotId) ([]byte, error)
	Delete(slot SlotId) error

	FreeSpace() uint16
	RecordCount() uint16

	IsFull(recordSize int) bool

	Serialize() []byte
	Deserialize([]byte) error
}
