package cmd

import (
	"bytes"
	"strings"
	"testing"
)

func TestAuthHelpExplainsPreparation(t *testing.T) {
	var out bytes.Buffer
	rootCmd.SetOut(&out)
	rootCmd.SetArgs([]string{"auth", "--help"})
	t.Cleanup(func() {
		rootCmd.SetOut(nil)
		rootCmd.SetArgs(nil)
	})
	if err := rootCmd.Execute(); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`"Native App"`,
		"http://127.0.0.1:21670/callback",
		`client_id = "YOUR_CLIENT_ID"`,
		"~/.config/gatapi/config.toml",
		"~/.local/share/gatapi/token.json",
	} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("help does not mention %s", want)
		}
	}
}
