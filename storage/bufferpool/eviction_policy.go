package bufferpool

// EvictionPolicy decides which frame can be evicted.
// Only unpinned frames will be selected.
type EvictionPolicy interface {
	Pin(frameId int)
	UnPin(frameId int)
	Victim() (frameId int, ok bool)
}
