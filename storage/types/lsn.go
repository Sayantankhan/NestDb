package types

// LSN represents a logical WAL position: (segment << 32) | offset
type LSN uint64

func MakeLSN(segment uint32, offset uint32) LSN {
	return LSN(uint64(segment)<<32 | uint64(offset))
}

func (l LSN) Segment() uint32 {
	return uint32(uint64(l) >> 32)
}

func (l LSN) Offset() uint32 {
	return uint32(uint64(l))
}
