package market

import (
	"time"
	_ "time/tzdata"
)

// EGXSessionStatus returns an indicative EGX session status based on Cairo local
// time (Sunday–Thursday, 10:00–14:15). Always prefer provider-reported status
// when a live feed is connected.
func EGXSessionStatus(now time.Time) string {
	loc, err := time.LoadLocation("Africa/Cairo")
	if err != nil {
		loc = time.FixedZone("EET", 2*60*60)
	}
	local := now.In(loc)
	wd := local.Weekday()
	if wd == time.Friday || wd == time.Saturday {
		return "closed_weekend"
	}
	minutes := local.Hour()*60 + local.Minute()
	const openMinutes = 10 * 60
	const closeMinutes = 14*60 + 15
	if minutes >= openMinutes && minutes < closeMinutes {
		return "open_indicative"
	}
	return "closed_after_hours"
}
