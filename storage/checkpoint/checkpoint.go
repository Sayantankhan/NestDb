package checkpoint

import (
	"encoding/binary"
	"nestdb/internal/errors"
	"nestdb/internal/utitlity"
	"nestdb/storage/types"
)

type CheckPoint struct {
	lsn      types.LSN
	filePath string
}

func (checkpoint *CheckPoint) Load() (types.LSN, error) {
	f, err := utitlity.OpenFile(checkpoint.filePath)
	defer utitlity.CloseFile(f)

	if err != nil {
		if err == errors.ErrFileNotExists {
			checkpoint.lsn = 0
		} else {
			return 0, err
		}
	} else {
		var lsn types.LSN
		if err := binary.Read(f, binary.LittleEndian, &lsn); err != nil {
			return 0, err
		}
		checkpoint.lsn = lsn
	}
	return checkpoint.lsn, err
}

func (checkpoint *CheckPoint) Persist(lsn types.LSN) error {
	f, err := utitlity.OpenFile_CWT(checkpoint.filePath)
	defer utitlity.CloseFile(f)

	if err != nil {
		return err
	}

	if err := binary.Write(f, binary.LittleEndian, lsn); err != nil {
		return err
	}

	if err := f.Sync(); err != nil {
		return err
	}

	checkpoint.lsn = lsn
	return nil
}

func (checkpoint *CheckPoint) LSN() types.LSN {
	return checkpoint.lsn
}
