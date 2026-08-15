package breaker

import (
	"time"
	"example.com/go58/state"
)

func Expire(store *state.Store, cutoff time.Time) int { return store.DeleteBefore(cutoff) }
