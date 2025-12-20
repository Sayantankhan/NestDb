package disk

import (
	"nestdb/internal/errors"
	"nestdb/storage/page"
	"os"
	"sync"
)

type FileDiskManager struct {
	file       *os.File
	nextPageId page.PageId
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
	nextId := page.PageId(size / page.PageSize)

	return &FileDiskManager{
		file:       file,
		nextPageId: nextId,
	}, nil
}

func (dm *FileDiskManager) AllocatePageId() page.PageId {
	dm.mu.Lock()
	defer dm.mu.Unlock()

	id := dm.nextPageId
	dm.nextPageId++
	return id
}

func (dm *FileDiskManager) WritePage(id page.PageId, data []byte) error {
	if len(data) != page.PageSize {
		return errors.ErrInvalidPageSize
	}

	offset := int64(id) * page.PageSize

	dm.mu.Lock()
	defer dm.mu.Unlock()

	_, err := dm.file.WriteAt(data, offset)
	return err
}

func (dm *FileDiskManager) ReadPage(id page.PageId) ([]byte, error) {
	buf := make([]byte, page.PageSize)
	offset := int64(id) * page.PageSize

	dm.mu.Lock()
	defer dm.mu.Unlock()

	_, err := dm.file.ReadAt(buf, offset)
	return buf, err
}

func (dm *FileDiskManager) Close() error {
	return dm.file.Close()
}
