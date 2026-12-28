// Package servicedate resolves GTFS service date labels in their local timezone.
package servicedate

import (
	"fmt"
	"time"
)

// Parse resolves the published civil date in the feed timezone.
func Parse(s string, loc *time.Location) (time.Time, error) {
	const layout = "20060102"
	civil, err := time.Parse(layout, s)
	if err != nil {
		return time.Time{}, err
	}
	y, m, d := civil.Date()
	midnight := time.Date(y, m, d, 0, 0, 0, 0, loc)
	if midnight.Format(layout) == s {
		return midnight, nil
	}
	// DST can skip local midnight. Use the first instant of the date at
	// that transition so a time-of-day comparison still has a useful base.
	_, transition := midnight.ZoneBounds()
	if !transition.IsZero() && transition.Format(layout) == s {
		return transition, nil
	}
	return time.Time{}, fmt.Errorf("service date %q does not exist in %s", s, loc)
}
