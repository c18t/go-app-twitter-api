package cmd

import (
	"bytes"
	"io"
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

func execute(t *testing.T, args ...string) (output string, err error) {
	t.Helper()
	var out bytes.Buffer
	rootCmd.SetOut(&out)
	rootCmd.SetErr(&out)
	rootCmd.SetArgs(args)
	// cobra keeps the value of --help from the previous run.
	for _, command := range []*cobra.Command{tweetCmd, logCmd} {
		if help := command.Flags().Lookup("help"); help != nil {
			if err := help.Value.Set("false"); err != nil {
				t.Fatal(err)
			}
		}
	}
	t.Cleanup(func() {
		rootCmd.SetOut(nil)
		rootCmd.SetErr(nil)
		rootCmd.SetArgs(nil)
	})
	err = rootCmd.Execute()
	return out.String(), err
}

func TestTweetHelpIsSelfContained(t *testing.T) {
	for _, name := range []string{"tweet", "say"} {
		output, err := execute(t, name, "--help")
		if err != nil {
			t.Fatal(err)
		}
		for _, want := range []string{
			"stdout  URL of the post",
			"stderr  messages and errors",
			"0  posted",
			"1  not posted",
			"3  unknown",
			"billed by X",
			`"gatapi auth"`,
			"--json",
			"tweet, say",
			`url=$(gatapi tweet "Hello, world")`,
			`Use "-" as the text to read it from stdin`,
			"git log -1 --format=%s | gatapi tweet -",
			"what it wrote is still posted",
			`text=$(some-command) && gatapi tweet -- "$text"`,
		} {
			if !strings.Contains(output, want) {
				t.Errorf("help of %s does not mention %q", name, want)
			}
		}
	}
}

// unreadable fails the test when stdin is read.
type unreadable struct{ t *testing.T }

func (r unreadable) Read([]byte) (int, error) {
	r.t.Error("stdin was read")
	return 0, io.EOF
}

// cobra checks the arguments before it loads the config or runs the command.
func TestTweetRejectsWrongArgumentCount(t *testing.T) {
	rootCmd.SetIn(unreadable{t})
	t.Cleanup(func() { rootCmd.SetIn(nil) })
	for _, args := range [][]string{{"tweet"}, {"tweet", "hello", "world"}, {"say"}, {"tweet", "-", "text"}, {"tweet", "text", "-"}} {
		if _, err := execute(t, args...); err == nil || !strings.Contains(err.Error(), "accepts 1 arg(s)") {
			t.Errorf("%v: err = %v, want an argument error", args, err)
		}
	}
}
