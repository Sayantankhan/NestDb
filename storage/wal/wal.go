package wal

import (
	"nestdb/storage/types"
	"os"
	"sync"
)

type WAL struct {
	file *os.File
	mu   sync.Mutex
}

type Waiter struct {
	lsn  types.LSN
	done chan struct{}
}
