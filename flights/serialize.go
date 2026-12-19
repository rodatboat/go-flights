package flights

import (
	"github.com/rodatboat/go-flights/internal"
	"google.golang.org/protobuf/proto"
)

func serializeFlights(flights []Flight) []*internal.Flight {
	serializedFlights := make([]*internal.Flight, 0, len(flights))
	for idx, _ := range flights {
		currFlight := flights[idx]
		serialized := &internal.Flight{
			Date:     currFlight.Date,
			MaxStops: &currFlight.MaxStops,

			Airlines: currFlight.Airlines,
			FromAirport: &internal.Airport{
				Name: string(currFlight.FromAirport),
			},
			ToAirport: &internal.Airport{
				Name: string(currFlight.ToAirport),
			},
		}
		if window := currFlight.DepartureTime; window != nil {
			serialized.DepartureStartHour = proto.Uint32(uint32(window.StartHour))
			serialized.DepartureEndHourInclusive = proto.Uint32(uint32(window.EndHour))
		}
		if window := currFlight.ArrivalTime; window != nil {
			serialized.ArrivalStartHour = proto.Uint32(uint32(window.StartHour))
			serialized.ArrivalEndHourInclusive = proto.Uint32(uint32(window.EndHour))
		}
		serializedFlights = append(serializedFlights, serialized)
	}
	return serializedFlights
}

func serializePassengers(passengers Passengers) []internal.Passenger {
	totalLength := passengers.Adults + passengers.Children + passengers.InfantInSeat + passengers.InfantOnLap
	serializedPassengers := make([]internal.Passenger, 0, totalLength)

	for range passengers.Adults {
		serializedPassengers = append(serializedPassengers, internal.Passenger_ADULT)
	}
	for range passengers.Children {
		serializedPassengers = append(serializedPassengers, internal.Passenger_CHILD)
	}
	for range passengers.InfantInSeat {
		serializedPassengers = append(serializedPassengers, internal.Passenger_INFANT_IN_SEAT)
	}
	for range passengers.InfantOnLap {
		serializedPassengers = append(serializedPassengers, internal.Passenger_INFANT_ON_LAP)
	}
	return serializedPassengers
}

func serializeTrip(trip Trip) internal.Trip {
	switch trip {
	case OneWay:
		return internal.Trip_ONE_WAY
	case RoundTrip:
		return internal.Trip_ROUND_TRIP
	default:
		return internal.Trip_UNKNOWN_TRIP
	}
}

func serializeClass(class Class) internal.Class {
	switch class {
	case Economy:
		return internal.Class_ECONOMY
	case PremiumEconomy:
		return internal.Class_PREMIUM_ECONOMY
	case Business:
		return internal.Class_BUSINESS
	case First:
		return internal.Class_FIRST
	default:
		return internal.Class_UNKNOWN_CLASS
	}
}
