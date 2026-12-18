package main

import (
	"fmt"

	"github.com/rodatboat/go-flights/flights"
	"github.com/rodatboat/go-flights/iata"
)

func main() {
	searchOptions := flights.DefaultSearchOptions()
	search := flights.FlightSearch{
		Flights: []flights.Flight{
			{
				Date:        "2027-01-01",
				MaxStops:    3,
				FromAirport: iata.DFW,
				ToAirport:   iata.MIA,
			},
		},
		Passengers: flights.Passengers{
			Adults: 2,
		},
		Options: searchOptions,
	}

	fmt.Println(flights.SerializeFlightsURL(search))
}
