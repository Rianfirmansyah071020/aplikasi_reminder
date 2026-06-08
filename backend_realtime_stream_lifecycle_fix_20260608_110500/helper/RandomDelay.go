package helper

import (
	"math/rand"
	"time"
)

func randomDelay(minMs int, maxMs int) {
	delay := rand.Intn(maxMs-minMs) + minMs
	time.Sleep(time.Duration(delay) * time.Millisecond)
}
