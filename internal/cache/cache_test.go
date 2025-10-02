package cache

import (
	"sync"
	"testing"

	"github.com/zimmer10/ordersrv/internal/model"
)

func TestSetGetStats(t *testing.T) {
	c := New()
	order := &model.Order{OrderUID: "id-1"}
	c.Set(order)

	if got, ok := c.Get("id-1"); !ok || got == nil || got.OrderUID != "id-1" {
		t.Fatalf("expected to get order id-1 from cache")
	}
	// один hit, ноль miss
	st := c.Stats()
	if st.Hits != 1 || st.Misses != 0 || st.Sets != 1 {
		t.Fatalf("unexpected stats: %+v", st)
	}

	// запрос несуществующего ключа → miss
	if _, ok := c.Get("nope"); ok {
		t.Fatalf("expected miss for unknown key")
	}
	st = c.Stats()
	if st.Hits != 1 || st.Misses != 1 || st.Sets != 1 {
		t.Fatalf("unexpected stats after miss: %+v", st)
	}
}

func TestWarm(t *testing.T) {
	c := New()
	orders := []*model.Order{
		{OrderUID: "a"},
		{OrderUID: "b"},
	}
	c.Warm(orders)
	if c.Len() != 2 {
		t.Fatalf("expected len=2, got %d", c.Len())
	}
	st := c.Stats()
	if st.Sets != 2 {
		t.Fatalf("expected Sets=2 after Warm, got %d", st.Sets)
	}
}

func TestConcurrentAccess_NoRace(t *testing.T) {
	// Запускайте с -race: go test -race ./...
	c := New()

	// пишем 100 элементов параллельно
	const n = 100
	wg := sync.WaitGroup{}
	wg.Add(n)
	for i := 0; i < n; i++ {
		i := i
		go func() {
			defer wg.Done()
			c.Set(&model.Order{OrderUID: ( // простая метка
				func(x int) string {
					return "id-" + string(rune('A'+(x%26)))
				})(i),
			})
		}()
	}
	wg.Wait()

	// читаем параллельно
	wg.Add(n)
	for i := 0; i < n; i++ {
		go func() {
			defer wg.Done()
			c.Get("id-A")
			c.Get("id-Z")
			c.Get("unknown")
		}()
	}
	wg.Wait()
	// Если гонок нет — тест проходит. Функциональную проверку делаем в других кейсах.
}
