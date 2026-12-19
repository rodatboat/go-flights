package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestRun(t *testing.T) {
	const wantURL = "https://www.google.com/travel/flights/search?tfs=GhwSCjIwMjctMDEtMDEoA2oFEgNERldyBRIDTUlBQgIBAUgBmAEC&curr=USD&hl=en"

	tests := []struct {
		name    string
		args    []string
		wantURL string
		wantErr string
	}{
		{
			name:    "builds url from valid flags",
			args:    []string{"-from", "dfw", "-to", "MIA", "-date", "2027-01-01", "-adults", "2"},
			wantURL: wantURL,
		},
		{
			name:    "rejects invalid airport code",
			args:    []string{"-from", "DALLAS", "-to", "MIA", "-date", "2027-01-01"},
			wantErr: "-from must be a 3-letter airport code",
		},
		{
			name:    "rejects malformed date",
			args:    []string{"-from", "DFW", "-to", "MIA", "-date", "01/01/2027"},
			wantErr: "-date must be YYYY-MM-DD",
		},
		{
			name:    "rejects zero passengers",
			args:    []string{"-from", "DFW", "-to", "MIA", "-date", "2027-01-01", "-adults", "0"},
			wantErr: "at least one passenger",
		},
		{
			name:    "round-trip url includes return leg",
			args:    []string{"-from", "DFW", "-to", "MIA", "-date", "2027-01-01", "-return", "2027-01-08", "-adults", "2"},
			wantURL: "https://www.google.com/travel/flights/search?tfs=GhwSCjIwMjctMDEtMDEoA2oFEgNERldyBRIDTUlBGhwSCjIwMjctMDEtMDgoA2oFEgNNSUFyBRIDREZXQgIBAUgBmAEB&curr=USD&hl=en",
		},
		{
			name:    "rejects return before departure",
			args:    []string{"-from", "DFW", "-to", "MIA", "-date", "2027-01-08", "-return", "2027-01-01"},
			wantErr: "-return must not be before -date",
		},
		{
			name:    "rejects return with one-way trip",
			args:    []string{"-from", "DFW", "-to", "MIA", "-date", "2027-01-01", "-return", "2027-01-08", "-trip", "one-way"},
			wantErr: "-return requires round-trip",
		},
		{
			name:    "time windows, sort, and mode are encoded",
			args:    []string{"-from", "DFW", "-to", "MIA", "-date", "2027-01-01", "-adults", "2", "-depart-from", "6", "-depart-to", "20", "-arrive-to", "22", "-sort", "price", "-mode", "cheapest"},
			wantURL: "https://www.google.com/travel/flights/search?tfs=GiQSCjIwMjctMDEtMDEoA0AGSBNQAFgVagUSA0RGV3IFEgNNSUFCAgEBSAGYAQI&tfu=EgYIAiACKAg&curr=USD&hl=en",
		},
		{
			name:    "rejects departure hour out of range",
			args:    []string{"-from", "DFW", "-to", "MIA", "-date", "2027-01-01", "-depart-to", "25"},
			wantErr: "-depart-to must be an hour from 1 to 24",
		},
		{
			name:    "rejects time window that ends before it starts",
			args:    []string{"-from", "DFW", "-to", "MIA", "-date", "2027-01-01", "-arrive-from", "20", "-arrive-to", "6"},
			wantErr: "-arrive-from must be before -arrive-to",
		},
		{
			name:    "rejects unknown sort",
			args:    []string{"-from", "DFW", "-to", "MIA", "-date", "2027-01-01", "-sort", "fastest"},
			wantErr: "unknown -sort",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out bytes.Buffer
			err := run(tt.args, &out)

			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("run() error = %v, want error containing %q", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("run() unexpected error: %v", err)
			}
			if got := strings.TrimSpace(out.String()); got != tt.wantURL {
				t.Errorf("run() URL = %q, want %q", got, tt.wantURL)
			}
		})
	}
}
