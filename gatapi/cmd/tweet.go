package cmd

import (
	"github.com/spf13/cobra"
)

// tweetCmd represents the tweet command. It must not have a PersistentPreRunE,
// which would replace the one of rootCmd that loads the config file.
var tweetCmd = &cobra.Command{
	Use:     "tweet <text | ->",
	Aliases: []string{"say"},
	Short:   "Post text to X",
	Long: `Post text to X as the authorized user.

Each post is billed by X. Run "gatapi auth" once before posting.
gatapi never retries a post.

Input:
  Use "-" as the text to read it from stdin, up to 1 MiB. Trailing newlines are
  removed. If the command before the pipe fails halfway,
  what it wrote is still posted. To post only when it succeeds, keep its output
  in a variable first.

Output:
  stdout  URL of the post, or the X API response with --json
  stderr  messages and errors

Exit status:
  0  posted
  1  not posted
  3  unknown: it may have been posted. Check X before retrying.`,
	Example: `  gatapi tweet "Hello, world"
  gatapi tweet -- "-1 is a number"
  git log -1 --format=%s | gatapi tweet -
  text=$(some-command) && gatapi tweet -- "$text"
  url=$(gatapi tweet "Hello, world")
  gatapi tweet --json "Hello, world" | jq -r .data.id`,
	Args: cobra.ExactArgs(1),
}

func init() {
	c := createTweetController()
	tweetCmd.RunE = c.Exec
	tweetCmd.Flags().BoolVar(&c.Params().JSON, "json", false, "print the X API response as is")
	rootCmd.AddCommand(tweetCmd)
}
