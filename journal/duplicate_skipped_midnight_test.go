package journal

import (
	"testing"
	"time"

	"github.com/OneBusAway/go-gtfs"
	"github.com/OneBusAway/go-gtfs/internal/testutil"
	gtfsrt "github.com/OneBusAway/go-gtfs/proto"
)

func TestJournalKeepsDuplicatedTripOnDateWithSkippedMidnight(t *testing.T) {
	loc, err := time.LoadLocation("America/Sao_Paulo")
	if err != nil {
		t.Fatal(err)
	}
	start := time.Date(2018, time.November, 4, 8, 0, 0, 0, loc)
	feed := testutil.MustParse(t, &gtfsrt.FeedHeader{
		GtfsRealtimeVersion: ptr("2.0"), Timestamp: ptr(uint64(start.Add(-time.Minute).Unix())),
	}, []*gtfsrt.FeedEntity{{
		Id: ptr("prediction"),
		TripUpdate: &gtfsrt.TripUpdate{
			Trip: &gtfsrt.TripDescriptor{
				TripId: ptr("base"), ScheduleRelationship: gtfsrt.TripDescriptor_DUPLICATED.Enum(),
			},
			TripProperties: &gtfsrt.TripUpdate_TripProperties{
				TripId: ptr("copy"), StartDate: ptr("20181104"), StartTime: ptr("08:00:00"),
			},
			Vehicle: &gtfsrt.VehicleDescriptor{Id: ptr("bus")},
		},
	}}, &gtfs.ParseRealtimeOptions{Timezone: loc})
	if len(feed.Trips) != 1 {
		t.Fatalf("expected one parsed trip, got %d", len(feed.Trips))
	}
	_, _, parsedStart := journalTripIdentity(&feed.Trips[0], feed.CreatedAt)
	source := &testGtfsrtSource{feeds: []*gtfs.Realtime{feed}}
	journal := BuildJournal(source, start.Add(-time.Hour), start.Add(time.Hour))
	if len(journal.Trips) != 1 || journal.Trips[0].TripID != "copy" || !journal.Trips[0].StartTime.Equal(start) {
		t.Fatalf("duplicate resolved to %s and produced %d journal trips, want one at %s", parsedStart, len(journal.Trips), start)
	}
}
