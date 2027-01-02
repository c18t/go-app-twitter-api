package presenter

import (
	"bytes"
	"errors"
	"fmt"
	"os"

	"github.com/c18t/go-app-twitter-api/internal/usecase/port"
	"github.com/samber/do/v2"
)

// The exit codes are documented in the help of the tweet command.
const (
	exitNotPosted = 1
	exitUnknown   = 3
)

type TweetPostPresenter interface {
	Complete(output *port.TweetPostUseCaseOutputData)
	Suspend(err error)
}

type tweetPostPresenter struct {
	exit func(code int)
}

func NewTweetPostPresenter(i do.Injector) (TweetPostPresenter, error) {
	return &tweetPostPresenter{exit: os.Exit}, nil
}

// Complete writes only the result to stdout, so that other tools can read it.
func (p *tweetPostPresenter) Complete(output *port.TweetPostUseCaseOutputData) {
	if output.JSON {
		_, _ = os.Stdout.Write(output.Response)
		if !bytes.HasSuffix(output.Response, []byte("\n")) {
			fmt.Println()
		}
		return
	}
	fmt.Fprintln(os.Stderr, "Posted.")
	fmt.Println(output.URL)
}

// Suspend does not use cobra.CheckErr, which always exits with 1.
func (p *tweetPostPresenter) Suspend(err error) {
	fmt.Fprintln(os.Stderr, "Error:", err)
	if errors.Is(err, port.ErrPostUnknown) {
		p.exit(exitUnknown)
		return
	}
	p.exit(exitNotPosted)
}
