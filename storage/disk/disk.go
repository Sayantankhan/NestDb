package disk

import "nestdb/storage/types"

type DiskManager interface {
	ReadPage(types.PageId) ([]byte, error)
	WritePage(types.PageId, []byte) error
	AllocatePageId() types.PageId
	Close() error
}
