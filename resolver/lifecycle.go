package resolver

import (
	"time"
	"example.com/go48/source"
)

func Expire(store *source.Store, cutoff time.Time) int { return store.DeleteBefore(cutoff) }
