package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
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
	flightsList := []flights.Flight{
		{
			Date:        *date,
			MaxStops:    int32(*maxStops),
			Airlines:    parseAirlines(*airlines),
			FromAirport: departure,
			ToAirport:   arrival,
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
			Date:        *returnDate,
			MaxStops:    int32(*maxStops),
			Airlines:    parseAirlines(*airlines),
			FromAirport: arrival,
			ToAirport:   departure,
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
			Class:    cabin,
			Trip:     tripType,
			Currency: currencyUnit,
			Language: langTag,
		},
	}

	_, err = fmt.Fprintln(stdout, flights.SerializeFlightsURL(search))
	return err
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
