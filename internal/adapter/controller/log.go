package controller

import (
	"errors"
	"fmt"
	"time"

	"github.com/c18t/go-app-twitter-api/internal/core"
	"github.com/c18t/go-app-twitter-api/internal/usecase/port"
	"github.com/samber/do/v2"
	"github.com/spf13/cobra"
)

// The names of the flags that LogController looks up.
const (
	LogSinceFlag = "since"
	LogUntilFlag = "until"
)

type LogParams struct {
	Since string
	Until string
	JSON  bool
}

type LogController interface {
	core.Controller
	Params() *LogParams
}

type logController struct {
	bus    port.LogUseCaseBus `do:""`
	now    core.Clock         `do:""`
	params *LogParams
}

func NewLogController(i do.Injector) (LogController, error) {
	return &logController{
		bus:    do.MustInvoke[port.LogUseCaseBus](i),
		now:    do.MustInvoke[core.Clock](i),
		params: &LogParams{},
	}, nil
}

func (c *logController) Params() *LogParams {
	return c.params
}

// Exec reads the client ID here because the config file is not loaded yet when
// the controller is created.
func (c *logController) Exec(cmd *cobra.Command, args []string) (err error) {
	// An empty value must be an error, not the same as no flag: it can come from
	// an unset shell variable.
	var since, until *string
	if cmd.Flags().Changed(LogSinceFlag) {
		since = &c.params.Since
	}
	if cmd.Flags().Changed(LogUntilFlag) {
		until = &c.params.Until
	}
	days, err := parseLogRange(args, since, until, c.now())
	if err != nil {
		return err
	}
	clientID, err := core.ClientID()
	if err != nil {
		return err
	}
	c.bus.Handle(&port.LogListUseCaseInputData{
		ClientID: clientID,
		Range:    days,
		JSON:     c.params.JSON,
	})
	return
}

// parseLogRange reads the days in the time zone of now. since and until are nil
// when the flags are not given.
func parseLogRange(args []string, since, until *string, now time.Time) (r port.LogRange, err error) {
	switch {
	case len(args) > 0 && (since != nil || until != nil):
		return r, errors.New("use either a date or --since, not both")
	case len(args) > 0:
		since, until = &args[0], &args[0]
	case since == nil && until != nil:
		// Without a start, the range would go back as far as X allows, and every
		// post read is billed.
		return r, errors.New("--until needs --since")
	case since == nil:
		return r, errors.New("a date is required: use YYYY-MM-DD or --since YYYY-MM-DD")
	default:
		r.ByDay = true
	}

	r.Now, r.Since = now, *since
	if r.Start, _, err = parseDay(*since, now); err != nil {
		return port.LogRange{}, err
	}
	if until == nil {
		return r, nil
	}
	r.Until = *until
	last, end, err := parseDay(*until, now)
	if err != nil {
		return port.LogRange{}, err
	}
	if last.Before(r.Start) {
		return port.LogRange{}, fmt.Errorf("--until %s is before --since %s", *until, *since)
	}
	// X may refuse a time in the future.
	if !end.After(now) {
		r.End = end
	}
	return r, nil
}

// parseDay returns the first moments of the day and of the next one.
func parseDay(value string, now time.Time) (start, next time.Time, err error) {
	day, err := time.Parse(time.DateOnly, value)
	if err != nil {
		return start, next, fmt.Errorf("invalid date %q: use YYYY-MM-DD", value)
	}
	start = startOfDay(day, now.Location())
	if start.After(now) {
		return start, next, fmt.Errorf("%s has not started yet in the time zone %s", value, now.Format("UTC-07:00"))
	}
	return start, startOfDay(day.AddDate(0, 0, 1), now.Location()), nil
}

// startOfDay returns the first moment of the day in loc. Where the clock changes
// at midnight, 00:00 can be missing or come twice, and time.Date does not say
// which moment it returns.
func startOfDay(day time.Time, loc *time.Location) time.Time {
	year, month, date := day.Date()
	t := time.Date(year, month, date, 0, 0, 0, 0, loc)
	if t.Day() != date {
		_, t = t.ZoneBounds()
		return t
	}
	if earlier := t.Add(-time.Hour); earlier.Day() == date {
		return earlier
	}
	return t
}
