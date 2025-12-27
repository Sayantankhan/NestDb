package wal

import (
	"encoding/binary"
	"fmt"
	"io"
	"nestdb/storage/page/allocator"
	"nestdb/storage/types"
	"os"
	"path/filepath"
	"sort"
)

func isEndOfWAL(err error) bool {
	return err == io.EOF || err == io.ErrUnexpectedEOF
}

func (m *Manager) listSegements() ([]uint32, error) {
	entries, err := os.ReadDir(m.dir)
	if err != nil {
		return nil, err
	}

	var segs []uint32
	for _, e := range entries {
		var seg uint32
		if _, err := fmt.Sscanf(e.Name(), SEGMENT_LOG, &seg); err == nil {
			segs = append(segs, seg)
		}
	}

	sort.Slice(segs, func(i, j int) bool {
		return segs[i] < segs[j]
	})

	return segs, nil

}

// func (m *Manager) RecoverState(alloc *allocator.SimplePageAllocator) error {
// 	segs, err := m.listSegements()
// 	if err != nil {
// 		return err
// 	}

// 	for _, seg := range segs {
// 		path := filepath.Join(m.dir, walSegementName(seg))

// 		f, err := os.Open(path)
// 		defer f.Close()
// 		if err != nil {
// 			return err
// 		}

// 		if err := m.replaySegment(f, seg, alloc); err != nil {
// 			return err
// 		}
// 	}

// 	return nil
// }

// Recover replays WAL records onto disk pages (REDO-only).
func (walMgr *Manager) replaySegment(file *os.File, seg uint32, checkpointLSN types.LSN, alloc *allocator.SimplePageAllocator) error {

	for {
		offset64, err := file.Seek(0, io.SeekCurrent)
		if err != nil {
			return err
		}

		offset := uint32(offset64)
		// construct LSN
		recLSN := types.MakeLSN(seg, offset)

		var rtype RecordType
		if err := binary.Read(file, binary.LittleEndian, &rtype); err != nil {
			if err == io.EOF {
				return nil
			}
			return err
		}

		var pid types.PageId
		if err := binary.Read(file, binary.LittleEndian, &pid); err != nil {
			return err
		}

		var slot types.SlotId
		if err := binary.Read(file, binary.LittleEndian, &slot); err != nil {
			return err
		}

		pg, err := alloc.GetOrCreatePage(pid)
		if err != nil {
			return err
		}

		switch rtype {

		case RecordInsert:
			var size uint32
			if err := binary.Read(file, binary.LittleEndian, &size); err != nil {
				return err
			}

			data := make([]byte, size)
			io.ReadFull(file, data)

			fmt.Printf("Segment %v offset %v || Rec LSN %v, Checkpoint LSN %v, Page LSN %v \n", seg, offset, recLSN, checkpointLSN, pg.PageLSN())
			if recLSN <= checkpointLSN || pg.PageLSN() >= recLSN {
				continue
			}

			pg.Insert(data)
			alloc.WritePage(pg)

		case RecordUpdate:
			var size uint32
			if err := binary.Read(file, binary.LittleEndian, &size); err != nil {
				return err
			}

			data := make([]byte, size)
			io.ReadFull(file, data)

			if recLSN <= checkpointLSN || pg.PageLSN() >= recLSN {
				continue
			}

			pg.Update(slot, data)
			alloc.WritePage(pg)

		case RecordDelete:
			if recLSN <= checkpointLSN || pg.PageLSN() >= recLSN {
				continue
			}

			fmt.Printf("Deleting slot-id=%d Page=%v\n", slot, pg)
			if err := pg.Delete(slot); err != nil {
				return err
			}

			if err := alloc.WritePage(pg); err != nil {
				return err
			}
		}
	}
}

func (m *Manager) RecoverStateFromCheckpoint(checkpointLSN types.LSN, alloc *allocator.SimplePageAllocator) error {
	segs, err := m.listSegements()
	if err != nil {
		return err
	}

	for _, seg := range segs {
		path := filepath.Join(m.dir, walSegementName(seg))

		f, err := os.Open(path)
		defer f.Close()
		if err != nil {
			return err
		}

		if err := m.replaySegment(f, seg, checkpointLSN, alloc); err != nil {
			return err
		}

		f.Close()
	}
	return nil
}
