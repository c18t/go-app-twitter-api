package controller

import (
	"fmt"
	"io"
	"strings"

	"github.com/c18t/go-app-twitter-api/internal/core"
	"github.com/c18t/go-app-twitter-api/internal/usecase/port"
	"github.com/samber/do/v2"
	"github.com/spf13/cobra"
)

// stdinArg is the argument that asks to read the text from stdin.
const stdinArg = "-"

// maxStdinBytes stops reading from a command that never ends. It is not the
// length limit of a post, which X checks.
const maxStdinBytes = 1 << 20

type TweetParams struct {
	JSON bool
}

type TweetController interface {
	core.Controller
	Params() *TweetParams
}

type tweetController struct {
	bus    port.TweetUseCaseBus `do:""`
	params *TweetParams
}

func NewTweetController(i do.Injector) (TweetController, error) {
	return &tweetController{
		bus:    do.MustInvoke[port.TweetUseCaseBus](i),
		params: &TweetParams{},
	}, nil
}

func (c *tweetController) Params() *TweetParams {
	return c.params
}

// Exec reads the client ID here because the config file is not loaded yet when
// the controller is created. It does so before reading stdin, so that a missing
// client ID does not wait for the input.
func (c *tweetController) Exec(cmd *cobra.Command, args []string) (err error) {
	clientID, err := core.ClientID()
	if err != nil {
		return err
	}
	text := args[0]
	if text == stdinArg {
		if text, err = readText(cmd.InOrStdin()); err != nil {
			return err
		}
	}
	c.bus.Handle(&port.TweetPostUseCaseInputData{
		ClientID: clientID,
		Text:     text,
		JSON:     c.params.JSON,
	})
	return
}

// readText reads r to the end and removes the trailing newlines, as $(...) does
// in a shell. It never returns a part of the input.
func readText(r io.Reader) (string, error) {
	data, err := io.ReadAll(io.LimitReader(r, maxStdinBytes+1))
	if err != nil {
		return "", fmt.Errorf("cannot read the text from stdin: %w", err)
	}
	if len(data) > maxStdinBytes {
		return "", fmt.Errorf("the text from stdin is larger than %d bytes", maxStdinBytes)
	}
	text := string(data)
	for strings.HasSuffix(text, "\n") {
		text = strings.TrimSuffix(strings.TrimSuffix(text, "\n"), "\r")
	}
	return text, nil
}
