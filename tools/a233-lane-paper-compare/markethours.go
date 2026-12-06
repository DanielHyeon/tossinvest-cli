package main

import (
	"time"
	_ "time/tzdata"
)

var marketHoursLoadLocation = time.LoadLocation

// 스텁(RED): 아직 구현 없음.
func marketHoursBlocked(t time.Time) bool { return false }
