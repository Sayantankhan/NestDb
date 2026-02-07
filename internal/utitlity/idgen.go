package utitlity

import (
	"encoding/binary"
	"os"
	"sync"
)

type IdGenerator struct {
	mu   sync.Mutex
	path string
	next uint32
}

func NewIdGenerator(path string) (*IdGenerator, error) {
	g := &IdGenerator{path: path}

	f, err := OpenFile_CRWA(path)
	if err != nil {
		return nil, err
	}

	stat, _ := f.Stat()
	if stat.Size() == 0 {
		g.next = 1
		buf := make([]byte, 4)
		binary.LittleEndian.PutUint32(buf, g.next)
		if _, err := f.WriteAt(buf, 0); err != nil {
			return nil, err
		}
	} else {
		buf := make([]byte, 4)
		if _, err := f.ReadAt(buf, 0); err != nil {
			return nil, err
		}
		g.next = binary.LittleEndian.Uint32(buf)
	}

	return g, nil
}

func (g *IdGenerator) NextId() uint32 {
	g.mu.Lock()
	defer g.mu.Unlock()

	id := g.next
	g.next++

	buf := make([]byte, 4)
	binary.LittleEndian.PutUint32(buf, g.next)
	_ = os.WriteFile(g.path, buf, 0644)

	return id
}
