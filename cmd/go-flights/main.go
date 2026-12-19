package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/rodatboat/go-flights/flights"
	"github.com/rodatboat/go-flights/iata"
	"golang.org/x/text/currency"
	"golang.org/x/text/language"
)

var classes = map[string]flights.Class{
	"economy":         flights.Economy,
	"premium-economy": flights.PremiumEconomy,
	"business":        flights.Business,
	"first":           flights.First,
}

var trips = map[string]flights.Trip{
	"one-way":    flights.OneWay,
	"round-trip": flights.RoundTrip,
}

var sorts = map[string]flights.Sort{
	"top-flights": flights.SortTopFlights,
	"price":       flights.SortPrice,
	"departure":   flights.SortDepartureTime,
	"arrival":     flights.SortArrivalTime,
	"duration":    flights.SortDuration,
	"emissions":   flights.SortEmissions,
}

var modes = map[string]flights.SearchMode{
	"best":     flights.Best,
	"cheapest": flights.Cheapest,
}

func main() {
	err := run(os.Args[1:], os.Stdout)
	if errors.Is(err, flag.ErrHelp) {
		return
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(2)
	}
}

// run parses CLI arguments, builds a Google Flights search URL, and writes it to stdout.
func run(args []string, stdout io.Writer) error {
	fs := flag.NewFlagSet("go-flights", flag.ContinueOnError)
	from := fs.String("from", "", "departure airport IATA code (required), e.g. DFW")
	to := fs.String("to", "", "arrival airport IATA code (required), e.g. MIA")
	date := fs.String("date", "", "departure date as YYYY-MM-DD (required)")
	returnDate := fs.String("return", "", "return date as YYYY-MM-DD; adds a return leg and implies round-trip")
	adults := fs.Int("adults", 1, "number of adults")
	children := fs.Int("children", 0, "number of children")
	infantsInSeat := fs.Int("infants-in-seat", 0, "number of infants in seat")
	infantsOnLap := fs.Int("infants-on-lap", 0, "number of infants on lap")
	class := fs.String("class", "economy", "cabin class: economy, premium-economy, business, first")
	trip := fs.String("trip", "", "trip type: one-way or round-trip (default one-way, or round-trip when -return is set)")
	maxStops := fs.Int("max-stops", 3, "maximum number of stops")
	airlines := fs.String("airlines", "", "comma-separated airline codes, e.g. AA,DL")
	departFrom := fs.String("depart-from", "", "earliest departure hour, 0-23, e.g. 6 for 6 AM")
	departTo := fs.String("depart-to", "", "latest departure hour, 1-24, e.g. 20 for 8 PM")
	arriveFrom := fs.String("arrive-from", "", "earliest arrival hour, 0-23, e.g. 8 for 8 AM")
	arriveTo := fs.String("arrive-to", "", "latest arrival hour, 1-24, e.g. 22 for 10 PM")
	sort := fs.String("sort", "", "result order: top-flights, price, departure, arrival, duration, emissions (default: Google's order)")
	mode := fs.String("mode", "", "result tab: best or cheapest (default: Google's default tab)")
	curr := fs.String("currency", "USD", "ISO 4217 currency code, e.g. USD")
	lang := fs.String("lang", "en", "language tag, e.g. en, es")
	fs.Usage = func() {
		fmt.Fprintln(fs.Output(), "Usage: go-flights -from DFW -to MIA -date 2027-01-01 [flags]")
		fmt.Fprintln(fs.Output(), "\nBuilds a Google Flights search URL and prints it.\n\nFlags:")
		fs.PrintDefaults()
	}

	if err := fs.Parse(args); err != nil {
		return err
	}

	departure, err := parseAirport("-from", *from)
	if err != nil {
		return err
	}
	arrival, err := parseAirport("-to", *to)
	if err != nil {
		return err
	}
	departureDate, err := time.Parse(time.DateOnly, *date)
	if err != nil {
		return fmt.Errorf("-date must be YYYY-MM-DD: %w", err)
	}
	departureWindow, err := parseTimeWindow("-depart", *departFrom, *departTo)
	if err != nil {
		return err
	}
	arrivalWindow, err := parseTimeWindow("-arrive", *arriveFrom, *arriveTo)
	if err != nil {
		return err
	}
	flightsList := []flights.Flight{
		{
			Date:          *date,
			MaxStops:      int32(*maxStops),
			Airlines:      parseAirlines(*airlines),
			DepartureTime: departureWindow,
			ArrivalTime:   arrivalWindow,
			FromAirport:   departure,
			ToAirport:     arrival,
		},
	}

	tripType := flights.OneWay
	switch {
	case *returnDate != "":
		returnParsed, err := time.Parse(time.DateOnly, *returnDate)
		if err != nil {
			return fmt.Errorf("-return must be YYYY-MM-DD: %w", err)
		}
		if returnParsed.Before(departureDate) {
			return errors.New("-return must not be before -date")
		}
		if *trip != "" && *trip != "round-trip" {
			return fmt.Errorf("-return requires round-trip, not -trip %q", *trip)
		}
		tripType = flights.RoundTrip
		flightsList = append(flightsList, flights.Flight{
			Date:          *returnDate,
			MaxStops:      int32(*maxStops),
			Airlines:      parseAirlines(*airlines),
			DepartureTime: departureWindow,
			ArrivalTime:   arrivalWindow,
			FromAirport:   arrival,
			ToAirport:     departure,
		})
	case *trip != "":
		t, found := trips[*trip]
		if !found {
			return fmt.Errorf("unknown -trip %q", *trip)
		}
		tripType = t
	}
	if *adults+*children+*infantsInSeat+*infantsOnLap < 1 {
		return errors.New("at least one passenger is required")
	}
	cabin, ok := classes[*class]
	if !ok {
		return fmt.Errorf("unknown -class %q", *class)
	}
	var sortMode flights.Sort
	if *sort != "" {
		s, found := sorts[*sort]
		if !found {
			return fmt.Errorf("unknown -sort %q", *sort)
		}
		sortMode = s
	}
	var searchMode flights.SearchMode
	if *mode != "" {
		m, found := modes[*mode]
		if !found {
			return fmt.Errorf("unknown -mode %q", *mode)
		}
		searchMode = m
	}
	currencyUnit, err := currency.ParseISO(*curr)
	if err != nil {
		return fmt.Errorf("invalid -currency %q: %w", *curr, err)
	}
	langTag, err := language.Parse(*lang)
	if err != nil {
		return fmt.Errorf("invalid -lang %q: %w", *lang, err)
	}

	search := flights.FlightSearch{
		Flights: flightsList,
		Passengers: flights.Passengers{
			Adults:       *adults,
			Children:     *children,
			InfantInSeat: *infantsInSeat,
			InfantOnLap:  *infantsOnLap,
		},
		Options: flights.SearchOptions{
			Class:      cabin,
			Trip:       tripType,
			Sort:       sortMode,
			SearchMode: searchMode,
			Currency:   currencyUnit,
			Language:   langTag,
		},
	}

	_, err = fmt.Fprintln(stdout, flights.SerializeFlightsURL(search))
	return err
}

// parseTimeWindow builds a time window from visible "from" and "to" hour bounds.
// A missing bound defaults to the start or end of the day. It returns nil when
// neither bound is set. The "to" hour is the visible upper bound, so it is
// stored as the last included hour (-depart-to 20 encodes 19).
func parseTimeWindow(flagPrefix, from, to string) (*flights.TimeWindow, error) {
	if from == "" && to == "" {
		return nil, nil
	}
	start, end := 0, 24
	if from != "" {
		h, err := parseHour(flagPrefix+"-from", from, 0, 23)
		if err != nil {
			return nil, err
		}
		start = h
	}
	if to != "" {
		h, err := parseHour(flagPrefix+"-to", to, 1, 24)
		if err != nil {
			return nil, err
		}
		end = h
	}
	if start >= end {
		return nil, fmt.Errorf("%s-from must be before %s-to", flagPrefix, flagPrefix)
	}
	return &flights.TimeWindow{StartHour: start, EndHour: end - 1}, nil
}

// parseHour parses an hour in the inclusive range [minHour, maxHour].
func parseHour(flagName, value string, minHour, maxHour int) (int, error) {
	hour, err := strconv.Atoi(strings.TrimSpace(value))
	if err != nil || hour < minHour || hour > maxHour {
		return 0, fmt.Errorf("%s must be an hour from %d to %d, got %q", flagName, minHour, maxHour, value)
	}
	return hour, nil
}

// parseAirport validates a 3-letter IATA code and returns it in upper case.
func parseAirport(flagName, value string) (iata.IATA, error) {
	code := strings.ToUpper(strings.TrimSpace(value))
	if len(code) != 3 || strings.IndexFunc(code, func(r rune) bool { return r < 'A' || r > 'Z' }) >= 0 {
		return "", fmt.Errorf("%s must be a 3-letter airport code, got %q", flagName, value)
	}
	return iata.IATA(code), nil
}

func parseAirlines(value string) []string {
	var airlines []string
	for _, code := range strings.Split(value, ",") {
		if code = strings.ToUpper(strings.TrimSpace(code)); code != "" {
			airlines = append(airlines, code)
		}
	}
	return airlines
}
