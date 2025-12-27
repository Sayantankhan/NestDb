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

func (frame *Frame) IsEmpty() bool {
	return frame.Page == nil
}

func (frame *Frame) IsDirty() bool {
	return frame.Dirty
}
