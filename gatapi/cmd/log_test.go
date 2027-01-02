package cmd

import (
	"strings"
	"testing"
)

func TestLogHelpIsSelfContained(t *testing.T) {
	output, err := execute(t, "log", "--help")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"gatapi log <YYYY-MM-DD>",
		"time zone of this environment",
		"--until includes the whole day",
		"Without it, the range ends now",
		"With --since, each day that has posts gets a heading",
		"Replies, quotes and reposts are included",
		"stdout  a Markdown list",
		"--json",
		"stderr  the number of posts, the time zone",
		"0  all posts were printed",
		"1  failed",
		"X bills each post",
		"3,200 most recent posts",
		`"gatapi auth"`,
		"gatapi log --since 2027-01-01 --until 2027-01-03",
	} {
		if !strings.Contains(output, want) {
			t.Errorf("help does not mention %q", want)
		}
	}
}

// cobra checks the arguments before it loads the config or runs the command.
func TestLogRejectsTwoDates(t *testing.T) {
	if _, err := execute(t, "log", "2027-01-01", "2027-01-02"); err == nil || !strings.Contains(err.Error(), "accepts at most 1 arg(s)") {
		t.Errorf("err = %v, want an argument error", err)
	}
}
