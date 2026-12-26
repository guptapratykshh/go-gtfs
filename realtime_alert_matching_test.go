package gtfs

import (
	"testing"
	"time"

	gtfsrt "github.com/OneBusAway/go-gtfs/proto"
	"google.golang.org/protobuf/proto"
)

func TestRealtimeAlertApplicability(t *testing.T) {
	message := &gtfsrt.FeedMessage{
		Header: &gtfsrt.FeedHeader{GtfsRealtimeVersion: proto.String("2.0")},
		Entity: []*gtfsrt.FeedEntity{{
			Id: proto.String("detour-notice"),
			Alert: &gtfsrt.Alert{InformedEntity: []*gtfsrt.EntitySelector{
				{AgencyId: proto.String("Metro"), RouteId: proto.String("R1"), RouteType: proto.Int32(3), DirectionId: proto.Uint32(0), StopId: proto.String("S1")},
				{Trip: &gtfsrt.TripDescriptor{
					TripId: proto.String("late-night"), StartDate: proto.String("20261229"), StartTime: proto.String("25:00:00"),
					ScheduleRelationship: gtfsrt.TripDescriptor_CANCELED.Enum(),
				}},
			}},
		}},
	}
	wire, err := proto.Marshal(message)
	if err != nil {
		t.Fatal(err)
	}
	feed, err := ParseRealtime(wire, nil)
	if err != nil || len(feed.Alerts) != 1 {
		t.Fatalf("parse alert: %+v, %v", feed, err)
	}
	alert := feed.Alerts[0]
	bus, rail := RouteType_Bus, RouteType_Rail
	date := time.Date(2026, time.December, 29, 0, 0, 0, 0, time.FixedZone("local", -8*3600))
	trip := &TripID{ID: "late-night", HasStartDate: true, StartDate: date, HasStartTime: true, StartTime: 25 * time.Hour}
	for _, tt := range []struct {
		name   string
		target AlertTarget
		want   bool
	}{
		{"all fields match", AlertTarget{AgencyID: "Metro", RouteID: "R1", StopID: "S1", RouteType: &bus, DirectionID: DirectionID_False}, true},
		{"route type differs", AlertTarget{AgencyID: "Metro", RouteID: "R1", StopID: "S1", RouteType: &rail, DirectionID: DirectionID_False}, false},
		{"opposite direction", AlertTarget{AgencyID: "Metro", RouteID: "R1", StopID: "S1", RouteType: &bus, DirectionID: DirectionID_True}, false},
		{"unknown stop", AlertTarget{AgencyID: "Metro", RouteID: "R1", RouteType: &bus, DirectionID: DirectionID_False}, false},
		{"separate selector matches scheduled instance", AlertTarget{Trip: trip}, true},
		{"same id on wrong date", AlertTarget{Trip: &TripID{ID: "late-night", HasStartDate: true, StartDate: date.AddDate(0, 0, 1), HasStartTime: true, StartTime: 25 * time.Hour}}, false},
		{"date unknown", AlertTarget{Trip: &TripID{ID: "late-night", HasStartTime: true, StartTime: 25 * time.Hour}}, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := alert.AppliesTo(tt.target); got != tt.want {
				t.Errorf("AppliesTo = %t, want %t", got, tt.want)
			}
		})
	}
	alert.IsDeleted = true
	if alert.AppliesTo(AlertTarget{Trip: trip}) {
		t.Error("a deleted alert matched")
	}
}
