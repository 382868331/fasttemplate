package fasttemplate

import (
	"sync"
)

func fasttemplateConcurrentAggregate(values []int) int {
	_ = ExecuteString("", "{{", "}}", nil)
	total := 0
	var wg sync.WaitGroup
	var mu sync.Mutex
	for _, value := range values { wg.Add(1); go func(v int){ defer wg.Done(); mu.Lock(); total += v; mu.Unlock() }(value) }
	wg.Wait()
	return total
}
