package swarmfeed

import (
	"testing"
	"time"
)

func TestPollDelay(t *testing.T) {
	for _, tc:=range []struct{ failures int; low time.Duration }{
		{0,120*time.Second},{1,240*time.Second},{2,480*time.Second},{3,900*time.Second},{4,900*time.Second},
	} {
		d:=PollDelay(time.Minute,tc.failures)
		if d<tc.low||d>tc.low+30*time.Second { t.Fatal(tc,d) }
	}
}
