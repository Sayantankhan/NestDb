package wal

import (
	"encoding/binary"
	"os"
	"sync"
)

type WAL struct {
	file *os.File
	mu   sync.Mutex
}

func Open(path string) (*WAL, error) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR|os.O_APPEND, 0644)
	if err != nil {
		return nil, err
	}
	return &WAL{file: f}, nil
}

func (w *WAL) Append(rec *WALRecord) error {
	w.mu.Lock()
	defer w.mu.Unlock()

	// Format: | type(1) | pageID(8) | dataLen(4) | data |

	if err := binary.Write(w.file, binary.LittleEndian, rec.Type); err != nil {
		return err
	}

	if err := binary.Write(w.file, binary.LittleEndian, uint64(rec.PageId)); err != nil {
		return err
	}

	datalen := uint32(len(rec.Data))
	if err := binary.Write(w.file, binary.LittleEndian, datalen); err != nil {
		return err
	}

	if _, err := w.file.Write(rec.Data); err != nil {
		return err
	}

	return w.file.Sync()
}

func (w *WAL) Close() error {
	return w.file.Close()
}
