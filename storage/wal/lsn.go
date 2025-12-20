package wal

import (
	"nestdb/storage/types"
	"sync/atomic"
)

type LSNGenerator struct {
	current uint64
}

func NewLSNGenerator(start uint64) *LSNGenerator {
	return &LSNGenerator{current: start}
}

func (generator *LSNGenerator) Next() types.LSN {
	return types.LSN(atomic.AddUint64(&generator.current, 1))
}
