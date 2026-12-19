package flights

import "github.com/rodatboat/go-flights/iata"

type Flight struct {
	Date     string
	MaxStops int32
	Airlines []string

	// Optional departure and arrival time filters. nil means no filter.
	DepartureTime *TimeWindow
	ArrivalTime   *TimeWindow

	FromAirport iata.IATA
	ToAirport   iata.IATA
}

// TimeWindow limits departure or arrival to whole hours of the day (0-23).
// EndHour is inclusive: a visible "until 8 PM" bound is EndHour 19.
type TimeWindow struct {
	StartHour int
	EndHour   int
}

type Passengers struct {
	Adults       int
	Children     int
	InfantInSeat int
	InfantOnLap  int
}

type Class int64

const (
	Economy Class = iota + 1
	PremiumEconomy
	Business
	First
)

type Trip int64

const (
	RoundTrip Trip = iota + 1
	OneWay
)

// Sort orders results. The zero value leaves Google's default ordering.
type Sort int64

const (
	SortTopFlights Sort = iota + 1
	SortPrice
	SortDepartureTime
	SortArrivalTime
	SortDuration
	SortEmissions
)

// SearchMode selects Google Flights' Best or Cheapest tab. The zero value leaves it unset.
type SearchMode int64

const (
	Best SearchMode = iota + 1
	Cheapest
)
