package freelist

import "nestdb/storage/types"

type FreeList interface {
	Pop() (types.PageId, bool)
	Push(types.PageId)
}
