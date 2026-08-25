package leak

import (
	"sync"

	"dcims/internal/audit"
)

func ConfirmMany(board *AlarmBoard, mark *audit.Mark, ids []string) map[string]bool {
	results := make(map[string]bool)
	var wg sync.WaitGroup
	var mu sync.Mutex
	for _, id := range ids {
		wg.Add(1)
		go func(id string) {
			defer wg.Done()
			confirmed := mark.Confirm(id)
			if confirmed {
				_, _ = board.Confirm(id)
			}
			mu.Lock()
			results[id] = confirmed
			mu.Unlock()
		}(id)
	}
	wg.Wait()
	return results
}
