package utils

import "time"

func Now() time.Time {
	return time.Now().UTC()
}

// return time after adding duration as a delta
func NowWithDelta(minutes time.Duration) time.Time {
	return Now().Add(minutes)
}
