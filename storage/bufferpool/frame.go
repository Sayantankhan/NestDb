package bufferpool

import (
	"nestdb/storage/page"
	"nestdb/storage/types"
)

type Frame struct {
	PageId   types.PageId
	Page     page.Page
	PinCount int
	Dirty    bool
}
