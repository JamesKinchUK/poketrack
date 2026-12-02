package swarmfeed

import (
	"math/rand/v2"
	"time"
)

// PollDelay adds independent jitter to each endpoint and backs off on failures.
// No extra requests are made while waiting. A success restores normal cadence.
func PollDelay(base time.Duration, failures int) time.Duration {
	if base < 120*time.Second { base=120*time.Second }
	delay:=min(15*time.Minute,base*time.Duration(1<<min(4,max(0,failures))))
	return delay+time.Duration(rand.IntN(31))*time.Second
}
