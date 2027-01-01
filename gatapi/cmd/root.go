package cmd

import (
	"os"

	"github.com/spf13/cobra"
)

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:          "gatapi",
	Short:        "Gatapi - Go Application for Twitter API. (for study)",
	Args:         cobra.NoArgs,
	SilenceUsage: true,
}

func init() {
	root := createRootController()
	params := root.Params()

	rootCmd.RunE = root.Exec
	rootCmd.PersistentPreRunE = root.InitConfig

	rootCmd.PersistentFlags().StringVar(&params.ConfigFile, "config", "", "config file (default is $XDG_CONFIG_HOME/gatapi/config.toml)")
	rootCmd.Flags().BoolVarP(&params.ShowVersion, "version", "v", false, "show version")
}

// Execute runs the root command. version is the value embedded at build time,
// or empty when the binary was built without ldflags.
func Execute(version string) {
	createRootController().Params().Version = version

	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}
