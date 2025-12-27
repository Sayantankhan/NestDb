package utitlity

import "time"

type PeriodicRunner struct {
	duration time.Duration
	stopCh   chan struct{}
	fn       func()
}

func NewPeriodicRunner(duration time.Duration) *PeriodicRunner {
	return &PeriodicRunner{
		duration: duration,
		stopCh:   make(chan struct{}),
	}
}

func (runner *PeriodicRunner) SetRunnerFunc(fn func()) {
	runner.fn = fn
}

func (runner *PeriodicRunner) StartRunner() {
	ticker := time.NewTicker(runner.duration)

	go func() {
		for {
			select {
			case <-ticker.C:
				runner.fn()
			case <-runner.stopCh:
				ticker.Stop()
				return
			}
		}
	}()
}

func (runner *PeriodicRunner) Stop() {
	close(runner.stopCh)
}

func (runner *PeriodicRunner) StopChannel() chan struct{} {
	return runner.stopCh
}
