package gtfs

import (
	"testing"
	"time"
)

func TestProjectStopUpdatesPreservesUntimedVisits(t *testing.T) {
	data := newZipBuilderWithDefaults().
		add("stops.txt", "stop_id,stop_name,stop_lat,stop_lon",
			"A,First,40,-70", "B,Second,40.1,-70.1", "C,Third,40.2,-70.2", "D,Last,40.3,-70.3").
		add("stop_times.txt", "trip_id,arrival_time,departure_time,stop_id,stop_sequence",
			"trip_id,,,A,1", "trip_id,,,B,2",
			"trip_id,08:00:00,08:00:00,C,3", "trip_id,08:15:00,08:15:00,D,4").
		build()
	feed, err := ParseStatic(data, ParseStaticOptions{})
	if err != nil {
		t.Fatal(err)
	}
	trip := &feed.Trips[0]
	if len(trip.StopTimes) != 4 || !trip.StopTimes[0].TimesMissing || !trip.StopTimes[1].TimesMissing {
		t.Fatalf("fixture did not retain two untimed visits: %+v", trip.StopTimes)
	}

	day := time.Date(2026, 12, 26, 0, 0, 0, 0, time.UTC)
	delay := 2 * time.Minute
	absoluteArrival := day.Add(7*time.Hour + 55*time.Minute)
	sequence := uint32(2)
	for _, tt := range []struct {
		name      string
		departure *StopTimeEvent
	}{
		{"absolute arrival only", nil},
		{"absolute arrival and relative departure", &StopTimeEvent{Delay: &delay}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			visits, err := trip.ProjectStopUpdates(day, []StopTimeUpdate{{
				StopSequence: &sequence,
				Arrival:      &StopTimeEvent{Time: &absoluteArrival},
				Departure:    tt.departure,
			}}, &delay)
			if err != nil {
				t.Fatal(err)
			}
			if visits[0].Arrival != nil || visits[0].Departure != nil {
				t.Errorf("untimed visit without an update got predictions: %+v", visits[0])
			}
			if visits[1].Arrival == nil || !visits[1].Arrival.Equal(absoluteArrival) || visits[1].Departure != nil {
				t.Errorf("untimed visit got arrival %v, departure %v; want %s and no departure", visits[1].Arrival, visits[1].Departure, absoluteArrival)
			}
			want := day.Add(8*time.Hour + delay)
			if visits[2].Arrival == nil || !visits[2].Arrival.Equal(want) ||
				visits[2].Departure == nil || !visits[2].Departure.Equal(want) {
				t.Errorf("next timed visit got arrival %v, departure %v; want %s", visits[2].Arrival, visits[2].Departure, want)
			}
		})
	}
}
