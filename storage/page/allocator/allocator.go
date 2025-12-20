package allocator

import "nestdb/storage/page"

type PageAllocator interface {
	AllocatePage() (page.PageId, error)
	FreePage(page.PageId) error
	GetPage(page.PageId) (page.Page, error)
	WritePage(page page.Page) error
}
