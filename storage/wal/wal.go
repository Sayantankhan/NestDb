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

func Open(path string) (*WAL, error) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR|os.O_APPEND, 0644)
	if err != nil {
		return nil, err
	}
	return &WAL{file: f}, nil
}

func (w *WAL) Close() error {
	return w.file.Close()
}
