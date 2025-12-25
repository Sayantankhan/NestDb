package allocator

import (
	"nestdb/storage/page"
	"nestdb/storage/types"
)

type PageAllocator interface {
	AllocatePage() (types.PageId, error)
	FreePage(types.PageId) error
	GetOrCreatePage(types.PageId) (page.Page, error)
	GetPage(types.PageId) (page.Page, error)
	WritePage(page.Page) error
}
