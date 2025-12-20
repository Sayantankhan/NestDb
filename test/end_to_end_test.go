package test

import (
	"nestdb/internal/logger"
	"nestdb/storage/disk"
	"nestdb/storage/page"
	"nestdb/storage/page/allocator"
	"nestdb/storage/types"
	"os"
	"path/filepath"
	"testing"
)

func Test_Storage_E2E(t *testing.T) {
	log := logger.NewLogger(logger.INFO)
	log.Info("Starting End to End Storage Engine Test ")
	baseDir := filepath.Join("data", "nextdb_e2e_test")
	log.Info("Creating BaseDir %s", baseDir)

	_ = os.RemoveAll(baseDir)
	assertNoError(t, os.MkdirAll(baseDir, 0755))
	defer os.RemoveAll(baseDir)

	//  Create DiskManager, FreeList, PageAllocator
	dataDir := filepath.Join(baseDir, "data")

	log.Info("Creating Multi-File Disk Manager ")
	dm, err := disk.NewMultiFileDiskManager(
		dataDir,
		disk.PagesPerFile,
	)
	assertNoError(t, err)
	defer dm.Close()

	log.Info("Creating Free List Manager ")
	pa, _ := allocator.NewPageAllocator(dm)
	var pageIDs []types.PageId
	pagemap := make(map[types.PageId][]types.SlotId)

	for i := 0; i < 6; i++ {
		id, err := pa.AllocatePage()
		assertNoError(t, err)

		page := page.NewSlottedPage(id)
		log.Info("Inserting into Page %s : %s", id, "record-"+string(rune('A'+i)))
		slotid, err := page.Insert([]byte("record-" + string(rune('A'+i))))
		pagemap[id] = append(pagemap[id], slotid)

		if i == 4 {
			slotid, err = page.Insert([]byte("Hello-world"))
			pagemap[id] = append(pagemap[id], slotid)
		}

		assertNoError(t, err)

		assertNoError(t, pa.WritePage(page))
		pageIDs = append(pageIDs, id)

	}

	files, _ := dm.GetFiles()
	log.Info("Listing DB Files %d", files)

	log.Info("Freeing Page %s ", pageIDs[2])
	assertNoError(t, pa.FreePage(pageIDs[2]))

	reusedID, err := pa.AllocatePage()
	assertNoError(t, err)
	assertEqual(t, reusedID, pageIDs[2])

	// Read back data
	for pageId, slots := range pagemap {
		page, err := pa.GetPage(pageId)
		assertNoError(t, err)

		for _, slot := range slots {
			rec, err := page.Get(slot)
			assertNoError(t, err)

			log.Info("Page %s Record %s", page, rec)
			// expected := "record-" + string(rune('A'+i))
			// assertEqual(t, string(rec), expected)
		}
	}
	// for i, id := range pageIDs {
	// 	if i == 2 {
	// 		_, err := pa.GetPage(id)
	// 		if err != nil {
	// 			log.Info("Error %s", err)
	// 			continue // freed page
	// 		}
	// 	}

	// 	page, err := pa.GetPage(id)
	// 	assertNoError(t, err)

	// 	rec, err := page.Get(0)
	// 	assertNoError(t, err)

	// 	log.Info("Page %s Record %s", page, rec)
	// 	expected := "record-" + string(rune('A'+i))
	// 	assertEqual(t, string(rec), expected)
	// }
}
