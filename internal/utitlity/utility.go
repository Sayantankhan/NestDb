package utitlity

import (
	"nestdb/internal/config"
	"os"
	"path/filepath"
)

// Create if folder does not exists
func CreateDirectory(dirName string) error {
	if _, err := os.Stat(dirName); err != nil {
		if os.IsNotExist(err) {
			return os.Mkdir(dirName, 0755)
		}
		return err // other error (permission, IO, etc.)
	}
	return nil
}

func CreateFile(dirName string, file string) (*os.File, error) {
	path := filepath.Join(config.WAL_DIRECTORY, file)
	return os.OpenFile(
		path,
		os.O_CREATE|os.O_RDWR|os.O_APPEND,
		0644,
	)
}

func OpenFile(filePath string) (*os.File, error) {
	return os.OpenFile(filePath, os.O_CREATE|os.O_RDWR|os.O_APPEND, 0644)
}

func OpenFileForRead(filePath string) (*os.File, error) {
	return os.Open(filePath)
}

func THROW_IF_ERROR(err error) {
	if err != nil {
		panic(err)
	}
}
