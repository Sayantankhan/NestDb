package test

import (
	"nestdb/storage/page"
	"nestdb/storage/types"
	"testing"
)

// Insert and Get
func Test_SlottedPageInsertAndGet(t *testing.T) {
	page := page.NewSlottedPage(1)

	record := []byte("database")

	slot, err := page.Insert(record)
	assertNoError(t, err)

	got, err := page.Get(slot)
	assertNoError(t, err)

	assertEqual(t, string(got), string(record))
}

func Test_SlottedPage_MultipleInserts(t *testing.T) {
	page := page.NewSlottedPage(1)

	records := [][]byte{
		[]byte("row1"),
		[]byte("row2"),
		[]byte("row3"),
	}

	for i, r := range records {
		slot, err := page.Insert(r)
		assertNoError(t, err)

		got, err := page.Get(slot)
		assertNoError(t, err)

		assertEqual(t, string(got), string(r))
		assertEqual(t, page.RecordCount(), uint16(i+1))
	}
}

func Test_SlottedPageFull(t *testing.T) {
	new_page := page.NewSlottedPage(1)

	record := make([]byte, 100)

	for {
		_, err := new_page.Insert(record)
		if err != nil {
			break
		}
	}

	assertTrue(
		t,
		new_page.FreeSpace() < uint16(len(record)+page.SlotSize),
		"page should be full",
	)
}

func Test_SlottedPage_SerializeDeserialize(t *testing.T) {
	npage := page.NewSlottedPage(1)

	_, err := npage.Insert([]byte("database persist"))
	assertNoError(t, err)

	raw := npage.Serialize()

	newPage := &page.SlottedPage{}
	err = newPage.Deserialize(raw)
	assertNoError(t, err)

	got, err := newPage.Get(0)
	assertNoError(t, err)

	assertEqual(t, string(got), "database persist")
	assertEqual(t, newPage.ID(), types.PageId(1))
}

func Test_InvalidPageSlot(t *testing.T) {
	page := page.NewSlottedPage(0)

	_, err := page.Get(0)
	assertTrue(t, err != nil, "expected error for invalid slot")
}
