package presenter

import (
	"bytes"
	"fmt"
	"html"
	"os"
	"strings"
	"time"

	"github.com/c18t/go-app-twitter-api/internal/usecase/port"
	"github.com/samber/do/v2"
	"github.com/spf13/cobra"
)

type LogListPresenter interface {
	Complete(output *port.LogListUseCaseOutputData)
	Suspend(err error)
}

type logListPresenter struct {
}

func NewLogListPresenter(i do.Injector) (LogListPresenter, error) {
	return &logListPresenter{}, nil
}

// Complete writes only the posts to stdout, so that other tools can read them.
func (p *logListPresenter) Complete(output *port.LogListUseCaseOutputData) {
	content := formatMarkdown(output)
	if output.JSON {
		content = joinResponses(output.Responses)
	}
	if _, err := os.Stdout.Write(content); err != nil {
		cobra.CheckErr(fmt.Errorf("write posts: %w", err))
	}
	for _, warning := range output.Warnings {
		fmt.Fprintln(os.Stderr, "Warning:", warning)
	}
	fmt.Fprintln(os.Stderr, summarize(output))
}

func (p *logListPresenter) Suspend(err error) {
	cobra.CheckErr(err)
}

func joinResponses(responses [][]byte) []byte {
	var b bytes.Buffer
	for _, response := range responses {
		b.Write(response)
		if !bytes.HasSuffix(response, []byte("\n")) {
			b.WriteByte('\n')
		}
	}
	return b.Bytes()
}

func formatMarkdown(output *port.LogListUseCaseOutputData) []byte {
	var b bytes.Buffer
	heading := ""
	for _, post := range output.Posts {
		at := post.CreatedAt.In(output.Range.Start.Location())
		if day := at.Format(time.DateOnly); output.Range.ByDay && day != heading {
			if heading != "" {
				b.WriteByte('\n')
			}
			fmt.Fprintf(&b, "## %s\n\n", day)
			heading = day
		}
		fmt.Fprintf(&b, "- %s %s (%s)\n", at.Format("15:04"), formatText(post.Text), port.PostURL(post.ID))
	}
	return b.Bytes()
}

// formatText restores the characters that X escapes and indents the text to stay
// in one list item.
func formatText(text string) string {
	lines := strings.Split(strings.ReplaceAll(html.UnescapeString(text), "\r\n", "\n"), "\n")
	for n, line := range lines {
		if strings.Trim(line, " \t") == "" {
			lines[n] = ""
		} else if n > 0 {
			lines[n] = "  " + line
		}
	}
	return strings.Join(lines, "\n")
}

// summarize names the time zone, because Go silently uses UTC when TZ is wrong.
func summarize(output *port.LogListUseCaseOutputData) string {
	count := fmt.Sprintf("%d posts", len(output.Posts))
	switch len(output.Posts) {
	case 0:
		count = "No posts"
	case 1:
		count = "1 post"
	}

	r := output.Range
	days := "on " + r.Since
	if r.ByDay {
		until := r.Until
		if until == "" {
			until = "now"
		}
		days = fmt.Sprintf("from %s to %s", r.Since, until)
	}

	last := r.Now
	if !r.End.IsZero() {
		last = r.End.Add(-time.Second)
	}
	zone := r.Start.Format("UTC-07:00")
	if end := last.In(r.Start.Location()).Format("UTC-07:00"); end != zone {
		zone += " to " + end
	}
	return fmt.Sprintf("%s %s (%s).", count, days, zone)
}
