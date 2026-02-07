package page

import (
	"encoding/binary"
	"fmt"
	"nestdb/internal/config"
	"nestdb/internal/errors"
	"nestdb/storage/types"
)

/*
   ======= Page Layout ===========
  | Page Header |   Free Space   | Slot Directory |
  ^             ^                ^
  0        freeSpaceOffset    PageSize

  data[0]                                                    data[PageSize-1]
  ┌────────────────┬───────────────────────┬──────────────────────┐
  │ Page Header    │      Free Space       │   Slot Directory     │
  │ (fixed size)   │   (variable, grows →)│ (grows ← backward)   │
  └────────────────┴───────────────────────┴──────────────────────┘
  PageHeader → serialized into data[0:PageHeaderSize]
  Records → written starting at FreeSpaceOffset
  Slots → written starting from the end of the page backward

   ===== Page Header Layout =======
   PageId				uint64		8
   PageLSN         		types.LSN   8
   FreeSpaceOffset		uint16		2
   FreeSpaceSize		uint16		2
   RecordCount			uint16		2
   Padding				uint16		2
   Total						    24 bytes

   ===== Slot Directory Layout ======
   Offset		uint16		2
   Length		uint16		2
   Total 					4 bytes
*/

const (
	PageHeaderSize = 24
	SlotSize       = 4
)

type PageHeader struct {
	PageId          types.PageId
	PageLSN         types.LSN // Monotonically increasing Log Sequence Number for WAL and checkpointing
	FreeSpaceOffset uint16
	FreeSpaceSize   uint16
	RecordCount     uint16
	_               uint16 // padding
}

type Slot struct {
	Offset uint16
	Length uint16
}

type SlottedPage struct {
	header PageHeader
	data   [config.PageSize]byte
}

func NewSlottedPage(pageId types.PageId) *SlottedPage {
	p := &SlottedPage{}
	p.header.PageId = pageId
	p.header.RecordCount = 0
	p.header.FreeSpaceOffset = PageHeaderSize
	p.header.FreeSpaceSize = config.PageSize - PageHeaderSize
	return p
}

func (p *SlottedPage) ID() types.PageId {
	return p.header.PageId
}

func (p *SlottedPage) RecordCount() uint16 {
	return p.header.RecordCount
}

func (p *SlottedPage) FreeSpace() uint16 {
	return p.header.FreeSpaceSize
}

func (p *SlottedPage) IsFull(recordSize int) bool {
	// return int(p.header.FreeSpaceSize) < recordSize
	slotDirStart := config.PageSize - int(p.header.RecordCount)*SlotSize
	required := int(p.header.FreeSpaceOffset) + recordSize + SlotSize
	return required > slotDirStart
}

func (p *SlottedPage) Insert(record []byte) (types.SlotId, error) {
	recordSize := len(record)
	if p.IsFull(recordSize) {
		return 0, errors.ErrPageFull
	}

	offset := p.header.FreeSpaceOffset
	copy(p.data[offset:offset+uint16(recordSize)], record)

	slotId := p.header.RecordCount
	slotPos := config.PageSize - int(slotId+1)*SlotSize

	binary.LittleEndian.PutUint16(p.data[slotPos:slotPos+2], offset)
	binary.LittleEndian.PutUint16(p.data[slotPos+2:slotPos+4], uint16(recordSize))

	p.header.FreeSpaceOffset += uint16(recordSize)
	p.header.FreeSpaceSize -= uint16(recordSize + SlotSize)
	p.header.RecordCount++

	p.writeHeader()
	return types.SlotId(slotId), nil
}

func (p *SlottedPage) Update(slot types.SlotId, record []byte) error {
	if slot >= types.SlotId(p.header.RecordCount) {
		return errors.ErrSlotInvalid
	}

	slotPos := config.PageSize - int(slot+1)*SlotSize
	offset := binary.LittleEndian.Uint16(p.data[slotPos : slotPos+2])
	length := binary.LittleEndian.Uint16(p.data[slotPos+2 : slotPos+4])

	newLen := uint16(len(record))
	if newLen > length {
		return errors.ErrNotEnoughSpace
	}

	copy(p.data[offset:offset+newLen], record)
	// Zero out remaining bytes if record shrinks
	if newLen < length {
		zeroStart := offset + newLen
		zeroEnd := offset + length
		for i := zeroStart; i < zeroEnd; i++ {
			p.data[i] = 0
		}
	}

	// Update slot length
	binary.LittleEndian.PutUint16(
		p.data[slotPos+2:slotPos+4],
		newLen,
	)

	p.writeHeader()
	return nil
}

func (p *SlottedPage) Get(slot types.SlotId) ([]byte, error) {
	if slot >= types.SlotId(p.header.RecordCount) {
		return nil, errors.ErrSlotInvalid
	}

	slotPos := config.PageSize - int(slot+1)*SlotSize
	offset := binary.LittleEndian.Uint16(p.data[slotPos : slotPos+2])
	length := binary.LittleEndian.Uint16(p.data[slotPos+2 : slotPos+4])

	if length == 0 {
		return nil, errors.ErrSlotInvalid
	}

	record := make([]byte, length)
	copy(record, p.data[offset:offset+length])
	return record, nil
}

func (p *SlottedPage) Delete(slot types.SlotId) error {
	if slot >= types.SlotId(p.header.RecordCount) {
		return errors.ErrSlotInvalid
	}

	slotPos := config.PageSize - int(slot+1)*SlotSize
	binary.LittleEndian.PutUint16(p.data[slotPos+2:slotPos+4], 0)
	fmt.Printf(
		"Deleting slot-id=%d slot-pos=%d length-bytes=%v\n",
		slot, slotPos, p.data[slotPos+2:slotPos+4],
	)
	p.writeHeader()
	return nil
}

// --------------------------------------------------
// Page Interface Implementation
// --------------------------------------------------

func (p *SlottedPage) PageLSN() types.LSN {
	return p.header.PageLSN
}

func (p *SlottedPage) SetPageLSN(lsn types.LSN) {
	p.header.PageLSN = lsn
	p.writeHeader()
}

func (p *SlottedPage) Serialize() []byte {
	p.writeHeader()
	buf := make([]byte, config.PageSize)
	copy(buf, p.data[:])
	return buf
}

func (p *SlottedPage) Deserialize(buf []byte) error {
	if len(buf) != config.PageSize {
		return errors.ErrInvalidPageSize
	}
	copy(p.data[:], buf)
	p.readHeader()
	return nil
}

// --------------------------------------------------
// Header Helpers
// --------------------------------------------------

func (p *SlottedPage) writeHeader() {
	binary.LittleEndian.PutUint64(p.data[0:8], uint64(p.header.PageId))
	binary.LittleEndian.PutUint64(p.data[8:16], uint64(p.header.PageLSN))
	binary.LittleEndian.PutUint16(p.data[16:18], p.header.FreeSpaceOffset)
	binary.LittleEndian.PutUint16(p.data[18:20], p.header.FreeSpaceSize)
	binary.LittleEndian.PutUint16(p.data[20:22], p.header.RecordCount)
}

func (p *SlottedPage) readHeader() {
	p.header.PageId = types.PageId(binary.LittleEndian.Uint64(p.data[0:8]))
	p.header.PageLSN = types.LSN(binary.LittleEndian.Uint64(p.data[8:16]))
	p.header.FreeSpaceOffset = binary.LittleEndian.Uint16(p.data[16:18])
	p.header.FreeSpaceSize = binary.LittleEndian.Uint16(p.data[18:20])
	p.header.RecordCount = binary.LittleEndian.Uint16(p.data[20:22])
}

// --------------------------------------------------
// Debug
// --------------------------------------------------

func (p *SlottedPage) String() string {
	return fmt.Sprintf(
		"SlottedPage{PageId=%d, Records=%d, FreeOffset=%d, FreeSize=%d, LSN=%d}",
		p.header.PageId,
		p.header.RecordCount,
		p.header.FreeSpaceOffset,
		p.header.FreeSpaceSize,
		p.header.PageLSN,
	)
}
