package controller

import (
	"strings"
	"testing"
	"time"
)

func location(t *testing.T, name string) *time.Location {
	t.Helper()
	loc, err := time.LoadLocation(name)
	if err != nil {
		t.Fatal(err)
	}
	return loc
}

func TestParseLogRange(t *testing.T) {
	const (
		tokyo   = "Asia/Tokyo"
		newYork = "America/New_York"
		havana  = "America/Havana" // The clock changes at midnight.
	)
	for name, tt := range map[string]struct {
		zone, now    string
		date         string
		since, until string
		start, end   string // in UTC; an empty end means up to now
	}{
		"Tokyo":               {tokyo, "2027-01-05T12:00:00Z", "2027-01-02", "", "", "2027-01-01T15:00:00Z", "2027-01-02T15:00:00Z"},
		"UTC":                 {"UTC", "2027-01-05T12:00:00Z", "2027-01-02", "", "", "2027-01-02T00:00:00Z", "2027-01-03T00:00:00Z"},
		"today":               {tokyo, "2027-01-02T12:00:00Z", "2027-01-02", "", "", "2027-01-01T15:00:00Z", ""},
		"first moment of day": {tokyo, "2027-01-01T15:00:00Z", "2027-01-02", "", "", "2027-01-01T15:00:00Z", ""},
		"day has just ended":  {tokyo, "2027-01-02T15:00:00Z", "2027-01-02", "", "", "2027-01-01T15:00:00Z", "2027-01-02T15:00:00Z"},
		"end of year":         {"UTC", "2027-01-05T12:00:00Z", "2026-12-31", "", "", "2026-12-31T00:00:00Z", "2027-01-01T00:00:00Z"},
		"23 hours":            {newYork, "2024-12-01T00:00:00Z", "2024-03-10", "", "", "2024-03-10T05:00:00Z", "2024-03-11T04:00:00Z"},
		"25 hours":            {newYork, "2024-12-01T00:00:00Z", "2024-11-03", "", "", "2024-11-03T04:00:00Z", "2024-11-04T05:00:00Z"},
		"no midnight":         {havana, "2024-12-01T00:00:00Z", "2024-03-10", "", "", "2024-03-10T05:00:00Z", "2024-03-11T04:00:00Z"},
		"before no midnight":  {havana, "2024-12-01T00:00:00Z", "2024-03-09", "", "", "2024-03-09T05:00:00Z", "2024-03-10T05:00:00Z"},
		"two midnights":       {havana, "2024-12-01T00:00:00Z", "2024-11-03", "", "", "2024-11-03T04:00:00Z", "2024-11-04T05:00:00Z"},
		"before two":          {havana, "2024-12-01T00:00:00Z", "2024-11-02", "", "", "2024-11-02T04:00:00Z", "2024-11-03T04:00:00Z"},
		"several days":        {tokyo, "2027-01-05T12:00:00Z", "", "2027-01-01", "2027-01-03", "2026-12-31T15:00:00Z", "2027-01-03T15:00:00Z"},
		"range of one day":    {tokyo, "2027-01-05T12:00:00Z", "", "2027-01-02", "2027-01-02", "2027-01-01T15:00:00Z", "2027-01-02T15:00:00Z"},
		"until today":         {tokyo, "2027-01-02T16:30:00Z", "", "2027-01-02", "2027-01-03", "2027-01-01T15:00:00Z", ""},
		"late at night":       {tokyo, "2027-01-02T16:30:00Z", "", "2027-01-02", "", "2027-01-01T15:00:00Z", ""},
	} {
		t.Run(name, func(t *testing.T) {
			now, err := time.ParseInLocation(time.RFC3339, tt.now, time.UTC)
			if err != nil {
				t.Fatal(err)
			}
			now = now.In(location(t, tt.zone))
			var args []string
			var since, until *string
			if tt.date != "" {
				args = []string{tt.date}
			}
			if tt.since != "" {
				since = &tt.since
			}
			if tt.until != "" {
				until = &tt.until
			}
			r, err := parseLogRange(args, since, until, now)
			if err != nil {
				t.Fatal(err)
			}
			if got := r.Start.UTC().Format(time.RFC3339); got != tt.start {
				t.Errorf("start = %s, want %s", got, tt.start)
			}
			end := ""
			if !r.End.IsZero() {
				end = r.End.UTC().Format(time.RFC3339)
			}
			if end != tt.end {
				t.Errorf("end = %q, want %q", end, tt.end)
			}
			if r.ByDay != (since != nil) || !r.Now.Equal(now) || r.Start.Location() != now.Location() {
				t.Errorf("range = %+v", r)
			}
			wantSince, wantUntil := tt.since, tt.until
			if tt.date != "" {
				wantSince, wantUntil = tt.date, tt.date
			}
			if r.Since != wantSince || r.Until != wantUntil {
				t.Errorf("since = %q, until = %q", r.Since, r.Until)
			}
		})
	}
}

func TestParseLogRangeRejects(t *testing.T) {
	// 01:30 on 2027-01-03 in Tokyo, which is still 2027-01-02 in UTC.
	now := time.Date(2027, 1, 2, 16, 30, 0, 0, time.UTC).In(location(t, "Asia/Tokyo"))
	value := func(s string) *string { return &s }
	good := value("2027-01-02")

	for name, tt := range map[string]struct {
		args         []string
		since, until *string
		message      string
	}{
		"nothing":               {nil, nil, nil, "a date is required"},
		"date and since":        {[]string{"2027-01-02"}, good, nil, "not both"},
		"date and until":        {[]string{"2027-01-02"}, nil, good, "not both"},
		"date and empty since":  {[]string{"2027-01-02"}, value(""), nil, "not both"},
		"only until":            {nil, nil, good, "--until needs --since"},
		"until before since":    {nil, good, value("2027-01-01"), "before"},
		"future date":           {[]string{"2027-01-04"}, nil, nil, "not started"},
		"future since":          {nil, value("2027-01-04"), nil, "not started"},
		"future until":          {nil, good, value("2027-01-04"), "not started"},
		"tomorrow is not today": {[]string{"2027-01-04"}, nil, nil, "UTC+09:00"},
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := parseLogRange(tt.args, tt.since, tt.until, now); err == nil || !strings.Contains(err.Error(), tt.message) {
				t.Errorf("err = %v, want %q", err, tt.message)
			}
		})
	}

	for _, wrong := range []string{"2027/01/02", "2027-1-2", "2027-02-30", "", " 2027-01-02", "2027-01-02T00:00", "today"} {
		for position, err := range map[string]error{
			"date":  second(parseLogRange([]string{wrong}, nil, nil, now)),
			"since": second(parseLogRange(nil, &wrong, nil, now)),
			"until": second(parseLogRange(nil, good, &wrong, now)),
		} {
			if err == nil || !strings.Contains(err.Error(), "YYYY-MM-DD") {
				t.Errorf("%s %q: err = %v, want the right format", position, wrong, err)
			}
		}
	}
}

func second[T any](_ T, err error) error { return err }
