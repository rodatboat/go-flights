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
