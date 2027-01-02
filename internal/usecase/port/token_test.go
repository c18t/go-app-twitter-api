package port

import (
	"fmt"
	"strings"
	"testing"
)

func TestTokenFormattingHidesSecrets(t *testing.T) {
	token := Token{AccessToken: "secret-access", RefreshToken: "secret-refresh"}
	wrapper := struct{ Token *Token }{&token}

	for _, format := range []string{"%v", "%+v", "%#v", "%s", "%q"} {
		for _, value := range []any{token, &token, wrapper} {
			if got := fmt.Sprintf(format, value); strings.Contains(got, "secret") {
				t.Errorf("Sprintf(%q, %T) leaks a secret: %s", format, value, got)
			}
		}
	}
}
