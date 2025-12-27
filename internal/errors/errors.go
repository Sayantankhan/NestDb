package errors

import "errors"

var (
	ErrPageFull        = errors.New("page is full")
	ErrSlotInvalid     = errors.New("invalid Slot")
	ErrPageNotFound    = errors.New("page not found")
	ErrInvalidPageSize = errors.New("invalid page size")
	ErrNotEnoughSpace  = errors.New("not enough space left in page")

	ErrNoFreeFrame        = errors.New("no free frame available")
	ErrPageBufferNotFound = errors.New("page not found in buffer pool")
	ErrInvalidUnpin       = errors.New("unpin called on unpinned page")

	ErrFileNotExists = errors.New("File Not Exists")
)
