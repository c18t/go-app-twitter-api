package presenter

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"testing"
	"time"

	"github.com/c18t/go-app-twitter-api/internal/usecase/port"
)

var jst = time.FixedZone("JST", 9*60*60)

func post(id, at, text string) port.TimelinePost {
	t, err := time.Parse(time.RFC3339, at)
	if err != nil {
		panic(err)
	}
	return port.TimelinePost{ID: id, Text: text, CreatedAt: t}
}

func oneDay() port.LogRange {
	start := time.Date(2027, 1, 2, 0, 0, 0, 0, jst)
	return port.LogRange{
		Start: start, End: start.AddDate(0, 0, 1), Now: start.AddDate(0, 0, 3), Since: "2027-01-02", Until: "2027-01-02",
	}
}

func complete(t *testing.T, output *port.LogListUseCaseOutputData) (stdout, stderr string) {
	t.Helper()
	return capture(t, func() { (&logListPresenter{}).Complete(output) })
}

func TestLogFormatsPosts(t *testing.T) {
	const url = " (https://x.com/i/web/status/42)\n"
	for name, tt := range map[string]struct{ text, want string }{
		"one line":           {"おはよう", "- 09:15 おはよう" + url},
		"blank line":         {"1 行目\n\n3 行目", "- 09:15 1 行目\n\n  3 行目" + url},
		"spaces only":        {"a\n \t\nb", "- 09:15 a\n\n  b" + url},
		"indented line":      {"a\n  b", "- 09:15 a\n    b" + url},
		"CRLF":               {"a\r\nb", "- 09:15 a\n  b" + url},
		"escaped characters": {"A &amp; B &lt; C &gt; ＆", "- 09:15 A & B < C > ＆" + url},
		"escaped only once":  {"&amp;lt;", "- 09:15 &lt;" + url},
		"Markdown":           {"*a* #b", "- 09:15 *a* #b" + url},
	} {
		t.Run(name, func(t *testing.T) {
			stdout, stderr := complete(t, &port.LogListUseCaseOutputData{
				Range: oneDay(), Posts: []port.TimelinePost{post("42", "2027-01-02T00:15:00Z", tt.text)},
			})
			if stdout != tt.want {
				t.Errorf("stdout = %q, want %q", stdout, tt.want)
			}
			if stderr != "1 post on 2027-01-02 (UTC+09:00).\n" {
				t.Errorf("stderr = %q", stderr)
			}
		})
	}
}

func TestLogHeadings(t *testing.T) {
	late, night := post("1", "2027-01-02T14:40:00Z", "a"), post("2", "2027-01-02T15:50:00Z", "b")
	after := post("3", "2027-01-04T15:00:00Z", "c")
	const (
		lateLine  = "- 23:40 a (https://x.com/i/web/status/1)\n"
		nightLine = "- 00:50 b (https://x.com/i/web/status/2)\n"
		afterLine = "- 00:00 c (https://x.com/i/web/status/3)\n"
	)
	for name, tt := range map[string]struct {
		byDay bool
		posts []port.TimelinePost
		want  string
	}{
		"over midnight":       {true, []port.TimelinePost{late, night}, "## 2027-01-02\n\n" + lateLine + "\n## 2027-01-03\n\n" + nightLine},
		"day without posts":   {true, []port.TimelinePost{night, after}, "## 2027-01-03\n\n" + nightLine + "\n## 2027-01-05\n\n" + afterLine},
		"same day":            {true, []port.TimelinePost{late, late}, "## 2027-01-02\n\n" + lateLine + lateLine},
		"no posts":            {true, nil, ""},
		"date as an argument": {false, []port.TimelinePost{late, late}, lateLine + lateLine},
	} {
		t.Run(name, func(t *testing.T) {
			r := oneDay()
			r.ByDay = tt.byDay
			if stdout, _ := complete(t, &port.LogListUseCaseOutputData{Range: r, Posts: tt.posts}); stdout != tt.want {
				t.Errorf("stdout = %q, want %q", stdout, tt.want)
			}
		})
	}
}

func TestLogSummary(t *testing.T) {
	newYork, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	several := oneDay()
	several.ByDay, several.Until, several.End = true, "2027-01-04", several.Start.AddDate(0, 0, 3)
	untilNow := oneDay()
	untilNow.ByDay, untilNow.Until, untilNow.End = true, "", time.Time{}
	change := port.LogRange{
		Start: time.Date(2026, 3, 7, 0, 0, 0, 0, newYork), End: time.Date(2026, 3, 9, 0, 0, 0, 0, newYork),
		Now: time.Date(2026, 4, 1, 0, 0, 0, 0, newYork), Since: "2026-03-07", Until: "2026-03-08", ByDay: true,
	}
	changeUntilNow := change
	changeUntilNow.End, changeUntilNow.Until = time.Time{}, ""

	for name, tt := range map[string]struct {
		r     port.LogRange
		count int
		want  string
	}{
		"no posts":                {oneDay(), 0, "No posts on 2027-01-02 (UTC+09:00).\n"},
		"one day":                 {oneDay(), 4, "4 posts on 2027-01-02 (UTC+09:00).\n"},
		"several days":            {several, 2, "2 posts from 2027-01-02 to 2027-01-04 (UTC+09:00).\n"},
		"until now":               {untilNow, 0, "No posts from 2027-01-02 to now (UTC+09:00).\n"},
		"clock change":            {change, 0, "No posts from 2026-03-07 to 2026-03-08 (UTC-05:00 to UTC-04:00).\n"},
		"clock change, until now": {changeUntilNow, 0, "No posts from 2026-03-07 to now (UTC-05:00 to UTC-04:00).\n"},
	} {
		t.Run(name, func(t *testing.T) {
			posts := make([]port.TimelinePost, tt.count)
			if _, stderr := complete(t, &port.LogListUseCaseOutputData{Range: tt.r, Posts: posts}); stderr != tt.want {
				t.Errorf("stderr = %q, want %q", stderr, tt.want)
			}
		})
	}
}

func TestLogPrintsResponsesAndWarnings(t *testing.T) {
	r := oneDay()
	r.ByDay = true
	stdout, stderr := complete(t, &port.LogListUseCaseOutputData{
		Range:     r,
		Posts:     []port.TimelinePost{post("1", "2027-01-02T00:15:00Z", "a")},
		Warnings:  []string{"Not Found: Gone"},
		Responses: [][]byte{[]byte(`{"data": [1], "x":"&amp;"}`), []byte("{}\n")},
		JSON:      true,
	})
	if want := `{"data": [1], "x":"&amp;"}` + "\n{}\n"; stdout != want {
		t.Errorf("stdout = %q, want %q", stdout, want)
	}
	if want := "Warning: Not Found: Gone\n1 post from 2027-01-02 to 2027-01-02 (UTC+09:00).\n"; stderr != want {
		t.Errorf("stderr = %q, want %q", stderr, want)
	}
}

func TestLogPrintsResponseWithoutPosts(t *testing.T) {
	const response = `{"meta":{"result_count":0}}`
	stdout, stderr := complete(t, &port.LogListUseCaseOutputData{Range: oneDay(), Responses: [][]byte{[]byte(response)}, JSON: true})
	if stdout != response+"\n" || stderr != "No posts on 2027-01-02 (UTC+09:00).\n" {
		t.Errorf("stdout = %q, stderr = %q", stdout, stderr)
	}
}

// Suspend ends the process, so the test runs itself again in another one.
func TestLogSuspend(t *testing.T) {
	const child = "GATAPI_TEST_LOG_SUSPEND"
	if os.Getenv(child) != "" {
		(&logListPresenter{}).Suspend(errors.New("rejected"))
		return
	}
	cmd := exec.Command(os.Args[0], "-test.run=^TestLogSuspend$")
	cmd.Env = append(os.Environ(), child+"=1")
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	var exit *exec.ExitError
	if !errors.As(err, &exit) || exit.ExitCode() != 1 {
		t.Errorf("err = %v, want exit code 1", err)
	}
	if stdout.String() != "" || stderr.String() != "Error: rejected\n" {
		t.Errorf("stdout = %q, stderr = %q", stdout.String(), stderr.String())
	}
}
