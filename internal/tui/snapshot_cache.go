package tui

import (
	"container/list"
	"sync"

	"birthseed/internal/kernel"
	"birthseed/internal/storage"
)

const defaultSnapshotCacheMaxBytes = 16 * 1024 * 1024 // 16 MiB compressed LRU cap

type snapshotCacheKey struct {
	TimelineID string
	Tick       kernel.Tick
}

type snapshotCacheItem struct {
	key  snapshotCacheKey
	gz   []byte
	size int
}

// snapshotCache bounds in-memory timeline keyframes to <= maxBytes of gzip-compressed
// blobs using an LRU eviction policy so multi-generation runs cannot leak RAM.
type snapshotCache struct {
	mu       sync.Mutex
	maxBytes int
	curBytes int
	ll       *list.List
	entries  map[snapshotCacheKey]*list.Element
}

func newSnapshotCache(maxBytes int) *snapshotCache {
	if maxBytes < 0 {
		maxBytes = 0
	}
	return &snapshotCache{
		maxBytes: maxBytes,
		ll:       list.New(),
		entries:  make(map[snapshotCacheKey]*list.Element),
	}
}

func (c *snapshotCache) Put(timelineID string, tick kernel.Tick, gz []byte) {
	if c == nil || timelineID == "" || len(gz) == 0 || c.maxBytes <= 0 {
		return
	}
	if len(gz) > c.maxBytes {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()

	k := snapshotCacheKey{TimelineID: timelineID, Tick: tick}
	if elem, ok := c.entries[k]; ok {
		item := elem.Value.(*snapshotCacheItem)
		c.curBytes -= item.size
		item.gz = gz
		item.size = len(gz)
		c.curBytes += item.size
		c.ll.MoveToFront(elem)
	} else {
		item := &snapshotCacheItem{
			key:  k,
			gz:   gz,
			size: len(gz),
		}
		c.entries[k] = c.ll.PushFront(item)
		c.curBytes += item.size
	}
	for c.curBytes > c.maxBytes && c.ll.Len() > 0 {
		back := c.ll.Back()
		if back == nil {
			break
		}
		ev := back.Value.(*snapshotCacheItem)
		delete(c.entries, ev.key)
		c.ll.Remove(back)
		c.curBytes -= ev.size
	}
}

func (c *snapshotCache) NearestAtOrBefore(timelineID string, maxTick kernel.Tick) (kernel.Tick, []byte, bool) {
	if c == nil || timelineID == "" {
		return 0, nil, false
	}
	c.mu.Lock()
	defer c.mu.Unlock()

	var (
		bestElem *list.Element
		bestTick kernel.Tick = -1
		bestGZ   []byte
	)
	for k, elem := range c.entries {
		if k.TimelineID == timelineID && k.Tick <= maxTick && k.Tick > bestTick {
			item := elem.Value.(*snapshotCacheItem)
			bestTick = k.Tick
			bestGZ = item.gz
			bestElem = elem
		}
	}
	if bestElem == nil {
		return 0, nil, false
	}
	c.ll.MoveToFront(bestElem)
	return bestTick, bestGZ, true
}

func (c *snapshotCache) NearestRawAtOrBefore(timelineID string, maxTick kernel.Tick) (kernel.Tick, []byte, bool) {
	tick, gz, ok := c.NearestAtOrBefore(timelineID, maxTick)
	if !ok {
		return 0, nil, false
	}
	raw, err := storage.DecompressGzip(gz)
	if err != nil {
		return 0, nil, false
	}
	return tick, raw, true
}

func (c *snapshotCache) Clear() {
	if c == nil {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.ll.Init()
	c.entries = make(map[snapshotCacheKey]*list.Element)
	c.curBytes = 0
}

func (c *snapshotCache) TotalBytes() int {
	if c == nil {
		return 0
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.curBytes
}

func (c *snapshotCache) Len() int {
	if c == nil {
		return 0
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.ll.Len()
}
