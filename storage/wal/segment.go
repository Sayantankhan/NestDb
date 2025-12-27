package wal

import (
	"fmt"
	"nestdb/internal/utitlity"
	"os"
	"path/filepath"
)

const SEGMENT_LOG = "wal_%06d.log"

func (m *Manager) openSegment(seg uint32) error {
	path := filepath.Join(m.dir, walSegementName(seg))
	f, err := utitlity.OpenFile_CRWA(path)

	if err != nil {
		return err
	}

	m.file = f
	m.segment = seg
	return nil
}

func (m *Manager) loadLastSegment() (uint64, error) {
	files, err := os.ReadDir(m.dir)
	if err != nil {
		return 1, err
	}

	var max uint64 = 1
	for _, f := range files {
		var seg uint64

		if _, err := fmt.Sscanf(f.Name(), "wal_%06d.log", &seg); err == nil {
			if seg > max {
				max = seg
			}
		}
	}

	return max, nil

}

func walSegementName(seg uint32) string {
	return fmt.Sprintf("wal_%06d.log", seg)
}
