package epg

import (
	"sort"
	"time"
	_ "time/tzdata"
)

const (
	// EveningStartMin / EveningStartMax define the inclusive start-time window
	// of the evening slot, expressed in minutes since midnight (20:50 / 23:50).
	EveningStartMin = 20*60 + 50
	EveningStartMax = 23*60 + 50
	// EveningMinDuration is the minimum programme length to keep, to hide
	// short fillers (weather, lottery, bumpers...) while still listing
	// 30–35 min episodes (series slots).
	EveningMinDuration = 30 * time.Minute
)

var paris = func() *time.Location {
	loc, err := time.LoadLocation("Europe/Paris")
	if err != nil {
		return time.FixedZone("CET", 3600)
	}
	return loc
}()

// eveningDay returns midnight (Paris time) of the day date falls on.
func eveningDay(date time.Time) time.Time {
	t := date.In(paris)
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, paris)
}

// isEveningProgramme reports whether p starts on day (Paris time), within the
// evening slot, and lasts at least EveningMinDuration.
func isEveningProgramme(p Programme, day time.Time) bool {
	start := p.Start.In(paris)
	if start.Before(day) || !start.Before(day.AddDate(0, 0, 1)) {
		return false
	}
	minutes := start.Hour()*60 + start.Minute()
	if minutes < EveningStartMin || minutes > EveningStartMax {
		return false
	}
	return p.Stop.Sub(p.Start) >= EveningMinDuration
}

// EveningProgrammes returns, per channel, all programmes starting on the given
// date within the evening slot (start between 20:50 and 23:50 local time) and
// lasting at least EveningMinDuration, sorted by start time.
func EveningProgrammes(programmes []Programme, date time.Time) map[string][]Programme {
	day := eveningDay(date)

	grouped := make(map[string][]Programme)
	for _, p := range programmes {
		if !isEveningProgramme(p, day) {
			continue
		}
		grouped[p.Channel] = append(grouped[p.Channel], p)
	}
	for ch := range grouped {
		sort.Slice(grouped[ch], func(i, j int) bool { return grouped[ch][i].Start.Before(grouped[ch][j].Start) })
	}
	return grouped
}

// EveningDays returns the sorted, unique dates (YYYY-MM-DD, Paris time) having
// at least one evening programme, starting from the day of from (the caller
// decides how far back the navigation goes). The result is never nil.
func EveningDays(programmes []Programme, from time.Time) []string {
	first := eveningDay(from)
	seen := make(map[string]struct{})
	for _, p := range programmes {
		day := eveningDay(p.Start)
		if day.Before(first) || !isEveningProgramme(p, day) {
			continue
		}
		seen[day.Format("2006-01-02")] = struct{}{}
	}
	days := make([]string, 0, len(seen))
	for d := range seen {
		days = append(days, d)
	}
	sort.Strings(days)
	return days
}
