package leak

import (
	"sync"

	"dcims/internal/audit"
)

func ConfirmMany(board *AlarmBoard, mark *audit.Mark, ids []string) map[string]bool {
	results := make(map[string]bool)
	var wg sync.WaitGroup
	for _, id := range ids {
		wg.Add(1)
		go func(id string) {
			defer wg.Done()
			if !mark.IsConfirmed(id) {
				mark.Confirm(id)
				_, _ = board.Confirm(id)
				results[id] = true
				return
			}
			results[id] = false
		}(id)
	}
	wg.Wait()
	return results
}
