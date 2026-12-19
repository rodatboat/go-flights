package flights

import (
	"golang.org/x/text/currency"
	"golang.org/x/text/language"
)

type SearchOptions struct {
	Class      Class
	Trip       Trip
	Sort       Sort
	SearchMode SearchMode
	Currency   currency.Unit
	Language   language.Tag
}

type FlightSearch struct {
	Flights    []Flight
	Passengers Passengers
	Options    SearchOptions
}

func DefaultSearchOptions() SearchOptions {
	return SearchOptions{
		Class:    Economy,
		Trip:     OneWay,
		Currency: currency.USD,
		Language: language.English,
	}
}

// SerializeFlightsURL builds a Google Flights search URL for the given search.
// TODO: Add logic if trip is RoundTrip, need to also search for return date & destinations.
func SerializeFlightsURL(search FlightSearch) string {
	tfsData := Build(search.Flights, search.Passengers, search.Options.Class, search.Options.Trip)
	url := "https://www.google.com/travel/flights/search" +
		"?tfs=" + tfsData.ToBase64()
	if tfu, ok := buildTfuBase64(search.Options.Sort, search.Options.SearchMode); ok {
		url += "&tfu=" + tfu
	}
	return url +
		"&curr=" + search.Options.Currency.String() +
		"&hl=" + search.Options.Language.String()
}
