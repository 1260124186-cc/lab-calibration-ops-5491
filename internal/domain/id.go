package domain

import (
	"fmt"
	"sync/atomic"
	"time"
)

var sequence atomic.Uint64

func NewID(prefix string) string {
	value := sequence.Add(1)
	return fmt.Sprintf("%s-%d-%06d", prefix, time.Now().UTC().UnixNano(), value)
}

func SameID(left, right string) bool {
	return left != "" && left == right
}

func PrefixFor(kind string) string {
	switch kind {
	case "instrument", "campaign", "run", "reading", "alert":
		return kind[:3]
	default:
		return "obj"
	}
}
