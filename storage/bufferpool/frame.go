package bufferpool

import "nestdb/storage/page"

type Frame struct {
	PageId   page.PageId
	Page     page.Page
	PinCount int
	Dirty    bool
}
