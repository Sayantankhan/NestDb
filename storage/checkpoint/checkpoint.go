package checkpoint

import (
	"encoding/binary"
	"nestdb/storage/types"
	"os"
	"path/filepath"
)

type CheckPoint struct {
	LSN types.LSN
}

func (m *Manager) getCheckpointLocation() string {
	path := filepath.Join(m.dir, "checkpoint.meta")
	return path
}

func (m *Manager) loadCheckpoint() error {
	path := m.getCheckpointLocation()

	f, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			m.checkpointLSN = 0
			return nil
		}
		return err
	}

	defer f.Close()

	var lsn uint64
	if err := binary.Read(f, binary.LittleEndian, &lsn); err != nil {
		return err
	}

	m.checkpointLSN = types.LSN(lsn)
	return nil
}

func (m *Manager) persistCheckpoint(lsn types.LSN) error {
	path := m.getCheckpointLocation()

	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
	if err != nil {
		return err
	}
	defer f.Close()

	return binary.Write(f, binary.LittleEndian, uint64(lsn))
}
