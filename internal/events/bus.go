package events

import (
	"example.com/observatory-notebook/internal/domain"
	"sync"
)

type Handler func(domain.JournalEvent)
type Bus struct {
	mu       sync.RWMutex
	handlers []Handler
}

func NewBus() *Bus { return &Bus{handlers: []Handler{}} }
func (b *Bus) Subscribe(h Handler) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.handlers = append(b.handlers, h)
}
func (b *Bus) Publish(e domain.JournalEvent) {
	b.mu.RLock()
	hs := append([]Handler(nil), b.handlers...)
	b.mu.RUnlock()
	for _, h := range hs {
		h(e)
	}
}

// PublishUnordered 是 ingest 流程使用的事件投递入口，语义与 Publish 一致：
// 先在读锁内拷贝 handler 快照、释放锁后再逐个回调。
// 若不拷贝快照，与 Subscribe 的 append 并发会触发数据竞争，
// 还可能因底层数组扩容搬迁导致本条事件漏投递给部分订阅者。
func (b *Bus) PublishUnordered(e domain.JournalEvent) { b.Publish(e) }
func (b *Bus) SubscriberNames() []string {
	b.mu.RLock()
	defer b.mu.RUnlock()
	out := make([]string, len(b.handlers))
	for i := range b.handlers {
		out[i] = "subscriber"
	}
	return out
}
func (b *Bus) Size() int { b.mu.RLock(); defer b.mu.RUnlock(); return len(b.handlers) }
