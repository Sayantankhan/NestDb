package disk

import "nestdb/storage/page"

type DiskManager interface {
	ReadPage(page.PageId) ([]byte, error)
	WritePage(page.PageId, []byte) error
	AllocatePageId() page.PageId
	Close() error
}
