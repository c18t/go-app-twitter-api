package cmd

import (
	"github.com/c18t/go-app-twitter-api/internal/adapter/controller"
	"github.com/spf13/cobra"
)

// logCmd represents the log command. It must not have a PersistentPreRunE,
// which would replace the one of rootCmd that loads the config file.
var logCmd = &cobra.Command{
	Use:   "log <YYYY-MM-DD> | log --since <YYYY-MM-DD> [--until <YYYY-MM-DD>]",
	Short: "Print your own posts of a day or a range of days",
	Long: `Print the posts that the authorized user wrote on a day or in a range of days,
the oldest first. Replies, quotes and reposts are included.

X bills each post that is read. Run "gatapi auth" once before the first use.
gatapi never retries a request.

Days:
  A day starts and ends at midnight in the time zone of this environment.
  --until includes the whole day. Without it, the range ends now.
  X returns only the 3,200 most recent posts. Older ones are missing without
  an error.

Output:
  stdout  a Markdown list, or the X API responses with --json, one per page
  stderr  the number of posts, the time zone, warnings and errors

  With --since, each day that has posts gets a heading (## YYYY-MM-DD).
  X cuts the text of long reposts.

Exit status:
  0  all posts were printed, or there are none
  1  failed: nothing was printed to stdout`,
	Example: `  gatapi log 2027-01-02
  gatapi log --since 2027-01-02
  gatapi log --since 2027-01-01 --until 2027-01-03
  gatapi log --json 2027-01-02 | jq -r '.data[]?.text'`,
	Args:                  cobra.MaximumNArgs(1),
	DisableFlagsInUseLine: true,
}

func init() {
	c := createLogController()
	logCmd.RunE = c.Exec
	logCmd.Flags().StringVar(&c.Params().Since, controller.LogSinceFlag, "", "first day of the range (YYYY-MM-DD)")
	logCmd.Flags().StringVar(&c.Params().Until, controller.LogUntilFlag, "", "last day of the range (YYYY-MM-DD, default now)")
	logCmd.Flags().BoolVar(&c.Params().JSON, "json", false, "print the X API responses as is")
	rootCmd.AddCommand(logCmd)
}
