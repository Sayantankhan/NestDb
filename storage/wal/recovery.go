package wal

import (
	"encoding/binary"
	"fmt"
	"io"
	"nestdb/storage/page/allocator"
	"nestdb/storage/types"
)

func isEndOfWAL(err error) bool {
	return err == io.EOF || err == io.ErrUnexpectedEOF
}

// Recover replays WAL records onto disk pages (REDO-only).
func (walMgr *Manager) RecoverState(alloc *allocator.SimplePageAllocator) error {

	if _, err := walMgr.file.Seek(0, 0); err != nil {
		return err
	}

	for {
		var lsn types.LSN
		if err := binary.Read(walMgr.file, binary.LittleEndian, &lsn); err != nil {
			if err == io.EOF {
				return nil
			}
			return err
		}

		var rtype RecordType
		if err := binary.Read(walMgr.file, binary.LittleEndian, &rtype); err != nil {
			return err
		}

		switch rtype {

		case RecordInsert:
			var pid types.PageId
			if err := binary.Read(walMgr.file, binary.LittleEndian, &pid); err != nil {
				return err
			}

			var size uint32
			if err := binary.Read(walMgr.file, binary.LittleEndian, &size); err != nil {
				return err
			}

			data := make([]byte, size)
			io.ReadFull(walMgr.file, data)

			pg, err := alloc.GetOrCreatePage(pid)
			if err != nil {
				return err
			}

			if pg.PageLSN() >= lsn {
				continue
			}

			pg.Insert(data)
			pg.SetPageLSN(lsn)
			alloc.WritePage(pg)

		case RecordUpdate:
			var pid types.PageId
			var slot types.SlotId

			if err := binary.Read(walMgr.file, binary.LittleEndian, &pid); err != nil {
				return err
			}

			if err := binary.Read(walMgr.file, binary.LittleEndian, &slot); err != nil {
				return err
			}

			var size uint32
			if err := binary.Read(walMgr.file, binary.LittleEndian, &size); err != nil {
				return err
			}

			data := make([]byte, size)
			io.ReadFull(walMgr.file, data)

			pg, err := alloc.GetOrCreatePage(pid)
			if err != nil {
				return err
			}

			if pg.PageLSN() >= lsn {
				continue
			}

			pg.Update(slot, data)
			pg.SetPageLSN(lsn)
			alloc.WritePage(pg)

		case RecordDelete:
			var pid types.PageId
			var slot types.SlotId

			if err := binary.Read(walMgr.file, binary.LittleEndian, &pid); err != nil {
				return err
			}

			if err := binary.Read(walMgr.file, binary.LittleEndian, &slot); err != nil {
				return err
			}

			pg, err := alloc.GetOrCreatePage(pid)
			if err != nil {
				return err
			}

			// this condition needs to be changed in checkpointing, LSM is the only way to determine whether we should take a change or not
			if pg.PageLSN() == lsn {
				continue
			}

			fmt.Printf("Deleting slot-id=%d Page=%v\n", slot, pg)
			if err := pg.Delete(slot); err != nil {
				return err
			}
			pg.SetPageLSN(lsn)
			if err := alloc.WritePage(pg); err != nil {
				return err
			}
		}
	}
}
