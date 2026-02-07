package checkpoint

import (
	"nestdb/internal/config"
	"nestdb/internal/utitlity"
	"nestdb/storage/bufferpool"
	"nestdb/storage/types"
	"sync"
	"time"
)

type Manager struct {
	mu sync.Mutex

	checkpoint CheckPoint

	lastCheckpoint time.Time
	timeout        time.Duration

	// exevution control
	running bool

	waiters []chan struct{}
	runner  *utitlity.PeriodicRunner
}

func NewManager(timeout time.Duration) *Manager {

	return &Manager{
		timeout: timeout,
		checkpoint: CheckPoint{
			filePath: config.CHECKPOINT_META_FILE,
		},
	}
}

func (manager *Manager) Start(bp *bufferpool.BufferPool) {
	interval := manager.timeout / 2
	manager.runner = utitlity.NewPeriodicRunner(interval)
	manager.runner.SetRunnerFunc(func() {
		if manager.running {
			_ = manager.RunCheckPoint(bp)
		}
	})
	manager.runner.StartRunner()
}

func (manager *Manager) Stop() {
	if manager.runner != nil {
		manager.runner.Stop()
	}
}

func (manager *Manager) requestForCheckpoint() {
	if manager.running {
		return
	}

	if manager.lastCheckpoint.IsZero() {
		return
	}

	if time.Since(manager.lastCheckpoint) >= manager.timeout {
		manager.running = true
	}
}

// complete CheckPoint hook
func (manager *Manager) completeCheckPoint() {
	manager.running = false
	manager.lastCheckpoint = time.Now()

	for _, ch := range manager.waiters {
		close(ch)
	}

	manager.waiters = nil
}

func (manager *Manager) RunCheckPoint(bp *bufferpool.BufferPool) error {
	manager.mu.Lock()
	defer manager.mu.Unlock()

	if !manager.running {
		return nil
	}

	// Flush dirty page
	maxLSN, err := bp.FlushAllAndGetLastLSN()
	if err != nil {
		return err
	}

	// Persist Checkpoint metadata
	if err := manager.checkpoint.Persist(maxLSN); err != nil {
		return err
	}

	// Mark Completion
	manager.completeCheckPoint()

	// WAL truncation happens Checkpoint is durable
	if err := bp.WalManager().Truncate(manager.checkpoint.LSN()); err != nil {
		return err
	}
	return nil
}

func (m *Manager) CheckPoint() error {
	done := make(chan struct{})

	m.mu.Lock()

	// register waiters
	m.waiters = append(m.waiters, done)

	// Force Checkpoint
	if !m.running {
		m.running = true
	}

	m.mu.Unlock()
	<-done
	return nil
}

func (m *Manager) CheckPointLSN() types.LSN {
	m.mu.Lock()
	defer m.mu.Unlock()

	return m.checkpoint.LSN()
}

func (m *Manager) LoadCheckPoint() (types.LSN, error) {
	return m.checkpoint.Load()
}
