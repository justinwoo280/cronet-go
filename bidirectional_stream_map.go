package cronet

import (
	"sync"
	"sync/atomic"
)

type bidirectionalStreamEntry struct {
	callback  BidirectionalStreamCallback
	destroyed atomic.Bool
}

var (
	bidirectionalStreamAccess sync.RWMutex
	bidirectionalStreamMap    map[uintptr]*bidirectionalStreamEntry
)

func init() {
	bidirectionalStreamMap = make(map[uintptr]*bidirectionalStreamEntry)
}

func instanceOfBidirectionalStreamCallback(ptr uintptr) BidirectionalStreamCallback {
	bidirectionalStreamAccess.RLock()
	defer bidirectionalStreamAccess.RUnlock()
	entry := bidirectionalStreamMap[ptr]
	if entry == nil || entry.destroyed.Load() {
		return nil
	}
	return entry.callback
}

// markBidirectionalStreamDestroyed removes the callback registration and
// reports whether this caller owns the native destroy operation. Terminal
// callbacks may destroy their stream themselves, so native destruction must be
// idempotent even when the callback and the owner race.
func markBidirectionalStreamDestroyed(ptr uintptr) bool {
	bidirectionalStreamAccess.Lock()
	defer bidirectionalStreamAccess.Unlock()
	entry := bidirectionalStreamMap[ptr]
	if entry == nil || entry.destroyed.Swap(true) {
		return false
	}
	delete(bidirectionalStreamMap, ptr)
	return true
}
