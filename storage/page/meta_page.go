package page

import (
	"encoding/binary"
	"errors"
	"nestdb/internal/config"
	"nestdb/storage/types"
)

const (
	MetaPageId     types.PageId = 0
	MetaHeaderSize uint16       = 16
)

// MetaPage layout:
// [NextPageID(uint64)][FreeListCount(uint32)][Reserved(uint32)]
// followed by FreeList PageIDs (uint64[])

type MetaPage struct {
	NextPageId    types.PageId
	FreeListCount uint32
	FreePages     []types.PageId
}

func NewMetaPage() *MetaPage {
	return &MetaPage{
		NextPageId:    1, // page 0 reserved
		FreeListCount: 0,
	}
}

func (m *MetaPage) Serialize() []byte {
	buf := make([]byte, config.PageSize)

	binary.LittleEndian.PutUint64(buf[0:8], uint64(m.NextPageId))
	binary.LittleEndian.PutUint32(buf[8:12], m.FreeListCount)

	offset := MetaHeaderSize
	for _, id := range m.FreePages {
		binary.LittleEndian.PutUint64(buf[offset:offset+8], uint64(id))
		offset += 8
	}

	return buf
}

func (m *MetaPage) Deserialize(buf []byte) error {
	if len(buf) != config.PageSize {
		return errors.New("invalid meta page size")
	}

	m.NextPageId = types.PageId(binary.LittleEndian.Uint64(buf[0:8]))
	m.FreeListCount = binary.BigEndian.Uint32(buf[8:12])

	offset := MetaHeaderSize
	m.FreePages = make([]types.PageId, 0, m.FreeListCount)

	for i := uint32(0); i < m.FreeListCount; i++ {
		id := types.PageId(binary.LittleEndian.Uint64(buf[offset : offset+8]))
		m.FreePages = append(m.FreePages, id)
		offset += 8
	}

	return nil
}
