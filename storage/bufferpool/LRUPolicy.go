package bufferpool

import "container/list"

type LRUPolicy struct {
	list  *list.List
	table map[int]*list.Element
}

func NewLRUPolicy() *LRUPolicy {
	return &LRUPolicy{
		list:  list.New(),
		table: make(map[int]*list.Element),
	}
}

func (p *LRUPolicy) Pin(frameId int) {
	if e, ok := p.table[frameId]; ok {
		p.list.Remove(e)
		delete(p.table, frameId)
	}
}

func (p *LRUPolicy) UnPin(frameId int) {
	if _, ok := p.table[frameId]; ok {
		return
	}
	e := p.list.PushFront(frameId)
	p.table[frameId] = e
}

func (p *LRUPolicy) Victim() (int, bool) {
	e := p.list.Back()
	if e == nil {
		return 0, false
	}

	id := e.Value.(int)
	p.list.Remove(e)
	delete(p.table, id)
	return id, true
}
