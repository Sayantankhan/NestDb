package checkpoint

import (
	"nestdb/internal/config"
	"nestdb/storage/bufferpool"
	"nestdb/storage/types"
	"nestdb/storage/wal"
)

type Manager struct {
	dir        string
	bufferpool *bufferpool.BufferPool
	walMgr     *wal.Manager

	checkpointLSN types.LSN
}

func NewManager(bp *bufferpool.BufferPool, walMgr *wal.Manager) (*Manager, error) {

	m := &Manager{
		dir:        config.CHECKPOINT_META_FILE_LOCATION,
		bufferpool: bp,
		walMgr:     walMgr,
	}

	if err := m.loadCheckpoint(); err != nil {
		return nil, err
	}

	return m, nil
}
