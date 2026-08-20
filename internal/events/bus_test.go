package events

import (
	"example.com/observatory-notebook/internal/domain"
	"sync"
	"sync/atomic"
	"testing"
)

// TestConcurrentPublishDeliversEveryEventToEverySubscriber 验证：
// 多个观测员并发提交时，每条事件都能稳定投递给全部订阅者，
// 既不丢失也不重复，且与 Subscribe 并发时不产生数据竞争。
func TestConcurrentPublishDeliversEveryEventToEverySubscriber(t *testing.T) {
	bus := NewBus()

	// 两个常驻订阅者，各自用原子计数器记录收到的事件数。
	var a, b int64
	bus.Subscribe(func(domain.JournalEvent) { atomic.AddInt64(&a, 1) })
	bus.Subscribe(func(domain.JournalEvent) { atomic.AddInt64(&b, 1) })

	const writers = 50
	const perWriter = 40
	const total = writers * perWriter

	var wg sync.WaitGroup
	// 写入端并发发布事件，同时混入动态 Subscribe 制造竞争。
	for i := 0; i < writers; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			// 约一半写入方在发布前再订阅一个临时 handler，触发与 PublishUnordered 并发。
			if i%2 == 0 {
				bus.Subscribe(func(domain.JournalEvent) {})
			}
			for j := 0; j < perWriter; j++ {
				bus.PublishUnordered(domain.JournalEvent{Kind: "observation.created", ObservationID: "obs"})
			}
		}(i)
	}
	wg.Wait()

	gotA := atomic.LoadInt64(&a)
	gotB := atomic.LoadInt64(&b)
	if gotA != total {
		t.Errorf("subscriber A deliveries = %d, want %d (events lost or duplicated)", gotA, total)
	}
	if gotB != total {
		t.Errorf("subscriber B deliveries = %d, want %d (events lost or duplicated)", gotB, total)
	}
}
