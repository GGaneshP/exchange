package market

import (
	"context"
	"time"
)

var india = time.FixedZone("IST", 19800)

type session struct {
	Exchange string
	Start    int64 `json:"start_time"`
	End      int64 `json:"end_time"`
}

// Return the next boundary, including delayed opens and split holiday sessions.
func window(now time.Time, sessions []session) (bool, time.Time, error) {
	date := now.In(india)
	midnight := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, india)
	tomorrow := midnight.AddDate(0, 0, 1)
	next := tomorrow
	if sessions == nil {
		return false, next, invalid
	}
	open := false
	for _, s := range sessions {
		if s.Exchange != "MCX" {
			continue
		}
		start, end := time.UnixMilli(s.Start), time.UnixMilli(s.End)
		if start.Before(midnight) || end.After(tomorrow) || !end.After(start) {
			return false, next, invalid
		}
		if !now.Before(start) && now.Before(end) {
			open = true
		}
		for _, t := range []time.Time{start, end} {
			if t.After(now) && t.Before(next) {
				next = t
			}
		}
	}
	return open, next, nil
}

func timings(ctx context.Context, now time.Time) (bool, time.Time, error) {
	var result struct {
		Status string
		Data   []session
	}
	if fetch(ctx, "https://api.upstox.com/v2/market/timings/"+now.In(india).Format(time.DateOnly), "", &result) != nil || result.Status != "success" {
		return false, time.Time{}, invalid
	}
	return window(now, result.Data)
}

// Keep retries inside the authorized market window. Refresh the calendar even
// on closed days so special session announcements can be picked up.
func (d *Desk) runMCX(ctx context.Context, token string) {
	for ctx.Err() == nil {
		now := time.Now()
		open, end, err := timings(ctx, now)
		if err != nil {
			d.status("upstox", "schedule unavailable")
			end = now.Add(time.Minute)
		} else if !open {
			d.status("upstox", "closed")
			if limit := now.Add(30 * time.Minute); end.After(limit) {
				end = limit
			}
		} else {
			active, cancel := context.WithDeadline(ctx, end)
			retry(active, d, "upstox", func(c context.Context) { d.upstox(c, token) })
			cancel()
			continue
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(time.Until(end)):
		}
	}
}
