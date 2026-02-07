package catalog

import (
	"nestdb/internal/config"
	"nestdb/internal/utitlity"
	"nestdb/storage/types"
	"path/filepath"
)

type TableMeta struct {
	TableId types.TableId
	Name    string
	FileId  types.FileID
}

type Catalog struct {
	tables map[types.TableId]*TableMeta

	tableIDGen *utitlity.IdGenerator
	fileIdGen  *utitlity.IdGenerator
}

func NewCatalog() (*Catalog, error) {

	tableGen, err := utitlity.NewIdGenerator(filepath.Join(config.DATA_DIRECTORY, "next_table_id"))
	if err != nil {
		return nil, err
	}

	fileGen, err := utitlity.NewIdGenerator(filepath.Join(config.DATA_DIRECTORY, "next_file_id"))
	if err != nil {
		return nil, err
	}

	return &Catalog{
		tables:     make(map[types.TableId]*TableMeta),
		tableIDGen: tableGen,
		fileIdGen:  fileGen,
	}, nil
}

func (c *Catalog) CreateTable(name string) *TableMeta {
	id := nextTableId()
	fileId := nextFileId()
	meta := &TableMeta{
		TableId: id,
		Name:    name,
		FileId:  fileId,
	}
	c.tables[id] = meta
	return meta
}

func (c *Catalog) GetTable(id types.TableId) *TableMeta {
	return c.tables[id]
}

func nextTableId() types.TableId {
	panic("unimplemented")
}

func nextFileId() types.FileID {
	panic("unimplemented")
}
