# go-flights

A Go library for building [Google Flights](https://www.google.com/travel/flights) search URLs. You describe a search (airports, dates, passengers, cabin class, trip type, currency, and language), and it returns a ready-to-open Google Flights link.

The `tfs` query parameter Google Flights uses is a base64-encoded protobuf payload. This package handles that encoding for you. It does not call Google or scrape results; it only produces the URL.

## Install

```sh
go get github.com/rodatboat/go-flights
```

## Usage

```go
package main

import (
	"fmt"

	"github.com/rodatboat/go-flights/flights"
	"github.com/rodatboat/go-flights/iata"
)

func main() {
	search := flights.FlightSearch{
		Flights: []flights.Flight{
			{
				Date:        "2027-01-01",
				MaxStops:    3,
				FromAirport: iata.DFW,
				ToAirport:   iata.MIA,
			},
		},
		Passengers: flights.Passengers{Adults: 2},
		Options:    flights.DefaultSearchOptions(), // economy, one-way, USD, English
	}

	fmt.Println(flights.SerializeFlightsURL(search))
}
```

`DefaultSearchOptions()` returns economy class, one-way trip, USD, and English. Override any field on `SearchOptions` to change them. `SearchOptions` also takes an optional `Sort` (for example `flights.SortPrice`) and `SearchMode` (`flights.Best` or `flights.Cheapest`). A `Flight` can set optional `DepartureTime` and `ArrivalTime` windows (`&flights.TimeWindow{StartHour: 6, EndHour: 19}` means 6 AM to 8 PM).

Airport codes come from the `iata` package (for example `iata.DFW`, `iata.MIA`).

Round-trip is encoded in the URL, but return-date handling is still a TODO.

## Layout

- `flights/`: public API. Search types, passenger and cabin options, and the URL builder (`SerializeFlightsURL`).
- `iata/`: IATA airport codes. Generated from `iata/generate/airports.csv`.
- `internal/`: protobuf schema for the Google Flights `tfs` payload. Generated.
- `cmd/example/`: runnable example.

## Development

Run the example:
> go run ./cmd/example

Build the CLI for the current platform:
> go build -o bin/go-flights ./cmd/go-flights

Cross-compile the CLI for other platforms:
```sh
# Linux
GOOS=linux GOARCH=amd64 go build -o bin/go-flights-linux-amd64 ./cmd/go-flights
GOOS=linux GOARCH=arm64 go build -o bin/go-flights-linux-arm64 ./cmd/go-flights

# macOS
GOOS=darwin GOARCH=amd64 go build -o bin/go-flights-darwin-amd64 ./cmd/go-flights
GOOS=darwin GOARCH=arm64 go build -o bin/go-flights-darwin-arm64 ./cmd/go-flights

# Windows
GOOS=windows GOARCH=amd64 go build -o bin/go-flights-windows-amd64.exe ./cmd/go-flights
GOOS=windows GOARCH=arm64 go build -o bin/go-flights-windows-arm64.exe ./cmd/go-flights
```

Command-line usage:
```sh
go-flights -from DFW -to MIA -date 2027-01-01 -adults 2
go-flights -from DFW -to MIA -date 2027-01-01 -return 2027-01-08 -adults 2
```

Run `go-flights -h` for all flags (cabin class, trip type, children and infants, airlines, departure and arrival time windows, sort order, Best or Cheapest mode, currency, and language).

Sort by price, limit departures to 6 AM through 8 PM, and open the Cheapest tab:
```sh
go-flights -from DFW -to MIA -date 2027-01-01 -adults 2 -depart-from 6 -depart-to 20 -sort price -mode cheapest
```

Re-compile the Protobuf schema:
> go generate ./internal/generate

Re-compile IATA codes:
> go generate ./iata/generate

Both:
> go generate ./internal ./iata/generate

