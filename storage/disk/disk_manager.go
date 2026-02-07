package disk

import (
	"nestdb/internal/config"
	"nestdb/internal/errors"
	"nestdb/storage/types"
	"os"
	"sync"
)

type FileDiskManager struct {
	file       *os.File
	nextPageId types.PageId
	mu         sync.Mutex
}

func NewFileDiskManager(path string) (*FileDiskManager, error) {
	file, err := os.OpenFile(
		path,
		os.O_RDWR|os.O_CREATE,
		0644,
	)

	if err != nil {
		return nil, err
	}

	info, err := file.Stat()
	if err != nil {
		return nil, err
	}

	size := info.Size()
	nextId := types.PageId(size / config.PageSize)

	return &FileDiskManager{
		file:       file,
		nextPageId: nextId,
	}, nil
}

func (dm *FileDiskManager) AllocatePageId() types.PageId {
	dm.mu.Lock()
	defer dm.mu.Unlock()

	id := dm.nextPageId
	dm.nextPageId++
	return id
}

func (dm *FileDiskManager) WritePage(id types.PageId, data []byte) error {
	if len(data) != config.PageSize {
		return errors.ErrInvalidPageSize
	}

	offset := int64(id) * config.PageSize

	dm.mu.Lock()
	defer dm.mu.Unlock()

	_, err := dm.file.WriteAt(data, offset)
	return err
}

func (dm *FileDiskManager) ReadPage(id types.PageId) ([]byte, error) {
	buf := make([]byte, config.PageSize)
	offset := int64(id) * config.PageSize

	dm.mu.Lock()
	defer dm.mu.Unlock()

	_, err := dm.file.ReadAt(buf, offset)
	return buf, err
}

func (dm *FileDiskManager) Close() error {
	return dm.file.Close()
}
