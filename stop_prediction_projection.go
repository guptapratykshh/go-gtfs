package gtfs

import (
	"fmt"
	"time"

	gtfsrt "github.com/OneBusAway/go-gtfs/proto"
)

// PredictedVisit holds the explicit or propagated predictions for a scheduled
// stop. A nil time indicates an unknown prediction. Update points to the
// supplied realtime row if the feed published one for this visit.
type PredictedVisit struct {
	StopTime  *ScheduledStopTime
	Update    *StopTimeUpdate
	Arrival   *time.Time
	Departure *time.Time
	Skipped   bool
}

// ProjectStopUpdates applies realtime stop updates to a fixed scheduled trip
// on the given service date. Supply matching updates and a date in the agency
// timezone. A scheduled or no-data update supersedes the optional trip delay. A skipped stop preserves the current delay
// for subsequent visits. Ambiguous or duplicate stop references are errors.
func (trip *ScheduledTrip) ProjectStopUpdates(date time.Time, updates []StopTimeUpdate, tripDelay *time.Duration) ([]PredictedVisit, error) {
	if trip == nil || date.IsZero() || len(trip.StopTimes) == 0 || len(trip.Frequencies) != 0 {
		return nil, fmt.Errorf("projection requires a service date and fixed scheduled visits")
	}
	byVisit, err := indexStopUpdates(trip.StopTimes, updates)
	if err != nil {
		return nil, err
	}
	base := ServiceTime(date, 0)
	delay := tripDelay
	visits := make([]PredictedVisit, 0, len(trip.StopTimes))
	for i := range trip.StopTimes {
		stop := &trip.StopTimes[i]
		update := byVisit[i]
		visit := PredictedVisit{StopTime: stop, Update: update}
		scheduledArrival := base.Add(stop.ArrivalTime)
		scheduledDeparture := base.Add(stop.DepartureTime)
		switch {
		case update == nil:
			if delay != nil {
				arrival, departure := scheduledArrival.Add(*delay), scheduledDeparture.Add(*delay)
				visit.Arrival, visit.Departure = &arrival, &departure
			}
		case update.ScheduleRelationship == gtfsrt.TripUpdate_StopTimeUpdate_SKIPPED:
			visit.Skipped = true
		case update.ScheduleRelationship == gtfsrt.TripUpdate_StopTimeUpdate_NO_DATA:
			delay = nil
		case update.ScheduleRelationship == gtfsrt.TripUpdate_StopTimeUpdate_SCHEDULED:
			var departureDelay *time.Duration
			visit.Arrival, delay = stopEventPrediction(update.Arrival, scheduledArrival)
			visit.Departure, departureDelay = stopEventPrediction(update.Departure, scheduledDeparture)
			if visit.Departure != nil {
				delay = departureDelay
			}
		default:
			return nil, fmt.Errorf("invalid realtime relationship for scheduled stop sequence %d", stop.StopSequence)
		}
		visits = append(visits, visit)
	}
	return visits, nil
}

func stopEventPrediction(event *StopTimeEvent, scheduled time.Time) (*time.Time, *time.Duration) {
	if event == nil {
		return nil, nil
	}
	if event.Time != nil {
		delay := event.Time.Sub(scheduled)
		if !scheduled.Add(delay).Equal(*event.Time) {
			return event.Time, nil
		}
		return event.Time, &delay
	}
	if event.Delay != nil {
		predicted := scheduled.Add(*event.Delay)
		return &predicted, event.Delay
	}
	return nil, nil
}

func indexStopUpdates(stops []ScheduledStopTime, updates []StopTimeUpdate) (map[int]*StopTimeUpdate, error) {
	bySequence := make(map[uint64]int, len(stops))
	byID := make(map[string]int, len(stops))
	for i, stop := range stops {
		if stop.Stop == nil || stop.IsWindowed() || stop.StopSequence < 0 || stop.ArrivalTime < 0 || stop.DepartureTime < stop.ArrivalTime {
			return nil, fmt.Errorf("invalid fixed schedule at stop sequence %d", stop.StopSequence)
		}
		recordVisitIndex(bySequence, uint64(stop.StopSequence), i)
		recordVisitIndex(byID, stop.Stop.Id, i)
	}

	out := make(map[int]*StopTimeUpdate, len(updates))
	for i := range updates {
		update := &updates[i]
		var index int
		var found bool
		switch {
		case update.StopSequence != nil:
			index, found = bySequence[uint64(*update.StopSequence)]
		case update.StopID != nil:
			index, found = byID[*update.StopID]
		}
		if !found || index < 0 {
			return nil, fmt.Errorf("realtime stop update %d does not identify a unique scheduled visit", i+1)
		}
		if update.StopID != nil && *update.StopID != stops[index].Stop.Id &&
			(update.AssignedStopID == nil || *update.AssignedStopID != *update.StopID) {
			return nil, fmt.Errorf("realtime stop update %d has a stop ID inconsistent with its sequence", i+1)
		}
		if out[index] != nil {
			return nil, fmt.Errorf("duplicate realtime update for stop sequence %d", stops[index].StopSequence)
		}
		out[index] = update
	}
	return out, nil
}

func recordVisitIndex[K comparable](positions map[K]int, key K, index int) {
	if _, exists := positions[key]; exists {
		positions[key] = -1
		return
	}
	positions[key] = index
}
