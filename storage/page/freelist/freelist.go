package freelist

import "nestdb/storage/page"

type FreeList interface {
	Pop() (page.PageId, bool)
	Push(page.PageId)
}
