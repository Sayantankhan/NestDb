package page

import "nestdb/storage/types"

type Delta struct {
	PageId types.PageId
	Offset uint16
	Data   []byte
}

// MutationContext records byte-level page mutations.
type MutationContext struct {
	deltas []Delta
}

func NewMutationContext() *MutationContext {
	return &MutationContext{
		deltas: make([]Delta, 0),
	}
}

func (m *MutationContext) Record(
	pageId types.PageId,
	offset uint16,
	data []byte,
) {
	m.deltas = append(m.deltas, Delta{
		PageId: pageId,
		Offset: offset,
		Data:   append([]byte(nil), data...),
	})
}

func (m *MutationContext) Deltas() []Delta {
	return m.deltas
}
