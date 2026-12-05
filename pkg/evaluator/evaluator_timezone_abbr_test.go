package evaluator

import (
	"testing"
	"time"

	"github.com/wburningham/calc/pkg/lexer"
	"github.com/wburningham/calc/pkg/parser"
)

// TestTimezoneConversionZoneAndDate pins the clock so the expected date and
// zone label are exact.
func TestTimezoneConversionZoneAndDate(t *testing.T) {
	// 11:38pm MST on 4 Dec 2026. UTC is already on 5 Dec.
	winter := time.Date(2026, time.December, 5, 6, 38, 0, 0, time.UTC)
	// 10:00am PDT on 1 Jul 2026.
	summer := time.Date(2026, time.July, 1, 17, 0, 0, 0, time.UTC)

	tests := []struct {
		input string
		now   time.Time
		want  string
	}{
		// The date comes from the source zone, not UTC.
		{"11pm mst in Pst", winter, "4 Dec 2026 22:00 PST"},
		{"11pm mst in est", winter, "5 Dec 2026 01:00 EST"},
		{"23:00 MST in UTC", winter, "5 Dec 2026 06:00 UTC"},
		// An abbreviation is a fixed offset even during DST.
		{"10 am PST in EST", summer, "1 Jul 2026 13:00 EST"},
		// A city name follows its IANA zone, including DST.
		{"time in Los Angeles", summer, "1 Jul 2026 10:00 PDT"},
		{"time in New York", winter, "5 Dec 2026 01:38 EST"},
		{"time in London plus 5 hours in New York", winter, "5 Dec 2026 06:38 EST"},
		// City names work as the source zone.
		{"3pm seattle in krakow", winter, "5 Dec 2026 00:00 CET"},
		{"3pm seattle in krakow", summer, "2 Jul 2026 00:00 CEST"},
		{"9:30 New York in Los Angeles", winter, "5 Dec 2026 06:30 PST"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			e := New(NewEnvironment())
			e.now = func() time.Time { return tt.now }

			expr, err := parser.New(lexer.New(tt.input).AllTokens()).Parse()
			if err != nil {
				t.Fatalf("Parse error: %v", err)
			}
			result := e.Eval(expr)
			if result.IsError() {
				t.Fatalf("Eval error: %v", result.Error)
			}
			if got := result.Date.Format("2 Jan 2006 15:04 MST"); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestTimezoneAbbreviationConversion(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		wantType ValueType
		checkFn  func(*testing.T, Value)
	}{
		{
			name:     "9 am EST in UTC",
			input:    "9 am EST in UTC",
			wantType: ValueDate,
			checkFn: func(t *testing.T, v Value) {
				if v.Date.IsZero() {
					t.Error("Expected non-zero date")
				}
				// 9 AM EST = 14:00 UTC (EST is UTC-5)
				hour := v.Date.Hour()
				if hour != 14 {
					t.Errorf("Expected hour 14, got %d", hour)
				}
			},
		},
		{
			name:     "10:00 EST in UTC",
			input:    "10:00 EST in UTC",
			wantType: ValueDate,
			checkFn: func(t *testing.T, v Value) {
				if v.Date.IsZero() {
					t.Error("Expected non-zero date")
				}
				// 10:00 EST = 15:00 UTC
				hour := v.Date.Hour()
				if hour != 15 {
					t.Errorf("Expected hour 15, got %d", hour)
				}
			},
		},
		{
			name:     "10 am PST in EST",
			input:    "10 am PST in EST",
			wantType: ValueDate,
			checkFn: func(t *testing.T, v Value) {
				if v.Date.IsZero() {
					t.Error("Expected non-zero date")
				}
				// Convert 10 AM PST to EST:
				// 10 AM PST (UTC-8) = 18:00 UTC (10 + 8)
				// 18:00 UTC in EST (UTC-5) = 18:00 - 5 = 13:00
				hour := v.Date.Hour()
				if hour != 13 {
					t.Errorf("Expected hour 13, got %d", hour)
				}
			},
		},
		{
			name:     "3 pm CET in PST",
			input:    "3 pm CET in PST",
			wantType: ValueDate,
			checkFn: func(t *testing.T, v Value) {
				if v.Date.IsZero() {
					t.Error("Expected non-zero date")
				}
				// 3 PM (15:00) CET = 14:00 UTC = 6 AM PST
				// Result in PST offset: 14:00 - 8 = 6:00
				hour := v.Date.Hour()
				if hour != 6 {
					t.Errorf("Expected hour 6, got %d", hour)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			env := NewEnvironment()
			e := New(env)

			l := lexer.New(tt.input)
			tokens := l.AllTokens()
			p := parser.New(tokens)
			expr, err := p.Parse()
			if err != nil {
				t.Fatalf("Parse error: %v", err)
			}

			result := e.Eval(expr)
			if result.IsError() {
				t.Fatalf("Eval error: %v", result.Error)
			}

			if result.Type != tt.wantType {
				t.Errorf("got type %v, want %v", result.Type, tt.wantType)
			}

			if tt.checkFn != nil {
				tt.checkFn(t, result)
			}
		})
	}
}
