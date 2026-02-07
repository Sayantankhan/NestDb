package disk

import (
	"fmt"
	"nestdb/internal/config"
	"nestdb/internal/errors"
	"nestdb/storage/types"
	"os"
	"path/filepath"
	"sync"
)

const PagesPerFile = 1024 // 1024 * 4KB = 4MB per file

type MultiFileDiskManager struct {
	dir          string
	pagesPerFile uint64
	nextPageId   types.PageId
	mu           sync.Mutex
	files        map[uint64]*os.File
}

func NewMultiFileDiskManager(dir string, pagesPerFile uint64) (*MultiFileDiskManager, error) {
	if pagesPerFile == 0 {
		return nil, fmt.Errorf("pagesPerFile must be > 0")
	}

	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, err
	}

	dm := &MultiFileDiskManager{
		dir:          dir,
		pagesPerFile: pagesPerFile,
		files:        make(map[uint64]*os.File),
	}

	// Recover nextPageID from existing files
	if err := dm.recoverNextPageID(); err != nil {
		return nil, err
	}

	return dm, nil
}

func (dm *MultiFileDiskManager) recoverNextPageID() error {
	entries, err := os.ReadDir(dm.dir)
	if err != nil {
		return err
	}

	var maxFileID uint64 = 0
	found := false

	for _, e := range entries {
		var id uint64
		if _, err := fmt.Sscanf(e.Name(), "data_%d.db", &id); err == nil {
			if !found || id > maxFileID {
				maxFileID = id
				found = true
			}
		}
	}

	if !found {
		dm.nextPageId = 0
		return nil
	}

	// Assume all previous files are full
	dm.nextPageId = types.PageId((maxFileID + 1) * dm.pagesPerFile)
	return nil
}

func (dm *MultiFileDiskManager) getFile(fileId uint64) (*os.File, error) {
	if f, ok := dm.files[fileId]; ok {
		return f, nil
	}

	path := filepath.Join(dm.dir, fmt.Sprintf("data_%d.db", fileId))
	f, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE, 0644)
	if err != nil {
		return nil, err
	}

	dm.files[fileId] = f
	return f, nil
}

func (dm *MultiFileDiskManager) GetFiles() ([]string, error) {
	entries, err := os.ReadDir(dm.dir)
	if err != nil {
		return nil, err
	}

	var files []string
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		name := entry.Name()

		var fileId uint64
		if _, err := fmt.Sscanf(name, "data_%d.db", &fileId); err == nil {
			fullPath := filepath.Join(dm.dir, name)
			files = append(files, fullPath)
		}
	}

	return files, nil
}

func (dm *MultiFileDiskManager) AllocatePageId() types.PageId {
	dm.mu.Lock()
	defer dm.mu.Unlock()

	id := dm.nextPageId
	dm.nextPageId++
	return id
}

func (dm *MultiFileDiskManager) WritePage(id types.PageId, data []byte) error {
	if len(data) != config.PageSize {
		return errors.ErrInvalidPageSize
	}

	fileId := uint64(id) / dm.pagesPerFile
	pageInFile := uint64(id) % dm.pagesPerFile
	offset := int64(pageInFile * config.PageSize)

	dm.mu.Lock()
	defer dm.mu.Unlock()

	f, err := dm.getFile(fileId)
	if err != nil {
		return err
	}

	_, err = f.WriteAt(data, offset)
	return err
}

func (dm *MultiFileDiskManager) ReadPage(id types.PageId) ([]byte, error) {
	buf := make([]byte, config.PageSize)

	fileId := uint64(id) / dm.pagesPerFile
	pageInFile := uint64(id) % dm.pagesPerFile
	offset := int64(pageInFile * config.PageSize)

	dm.mu.Lock()
	defer dm.mu.Unlock()

	f, err := dm.getFile(fileId)
	if err != nil {
		return nil, err
	}

	_, err = f.ReadAt(buf, offset)
	return buf, err
}

func (dm *MultiFileDiskManager) Close() error {
	dm.mu.Lock()
	defer dm.mu.Unlock()

	for _, f := range dm.files {
		_ = f.Close()
	}

	dm.files = make(map[uint64]*os.File)
	return nil
}
