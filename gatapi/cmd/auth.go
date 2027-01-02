package cmd

import (
	"github.com/spf13/cobra"
)

// authCmd represents the auth command. It must not have a PersistentPreRunE,
// which would replace the one of rootCmd that loads the config file.
var authCmd = &cobra.Command{
	Use:   "auth",
	Short: "Authorize gatapi to post to X and read your posts",
	Long: `Authorize gatapi to post to X as you and read your own posts, using OAuth 2.0
with PKCE.

Before the first run:
  1. Create an app in the X Developer Console and set its type to "Native App".
  2. Register this callback URL in the app, exactly as written:
       http://127.0.0.1:21670/callback
  3. Write the Client ID of the app in the config file:
       client_id = "YOUR_CLIENT_ID"
     The default file is $XDG_CONFIG_HOME/gatapi/config.toml, or
     ~/.config/gatapi/config.toml when XDG_CONFIG_HOME is not set.

The command opens your browser and waits up to 5 minutes for your decision.
Run it on the same machine as the browser.

The token is saved in $XDG_DATA_HOME/gatapi/token.json, or
~/.local/share/gatapi/token.json when XDG_DATA_HOME is not set. The file is not
encrypted and only you can read it. Running the command again replaces it.`,
	Args: cobra.NoArgs,
}

func init() {
	authCmd.RunE = createAuthCommand()
	rootCmd.AddCommand(authCmd)
}
