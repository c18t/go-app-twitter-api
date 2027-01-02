package cmd

import (
	"bytes"
	"strings"
	"testing"
)

func execute(t *testing.T, args ...string) (output string, err error) {
	t.Helper()
	var out bytes.Buffer
	rootCmd.SetOut(&out)
	rootCmd.SetErr(&out)
	rootCmd.SetArgs(args)
	// cobra keeps the value of --help from the previous run.
	if help := tweetCmd.Flags().Lookup("help"); help != nil {
		if err := help.Value.Set("false"); err != nil {
			t.Fatal(err)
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
		} {
			if !strings.Contains(output, want) {
				t.Errorf("help of %s does not mention %q", name, want)
			}
		}
	}
}

// cobra checks the arguments before it loads the config or runs the command.
func TestTweetRejectsWrongArgumentCount(t *testing.T) {
	for _, args := range [][]string{{"tweet"}, {"tweet", "hello", "world"}, {"say"}} {
		if _, err := execute(t, args...); err == nil || !strings.Contains(err.Error(), "accepts 1 arg(s)") {
			t.Errorf("%v: err = %v, want an argument error", args, err)
		}
	}
}
