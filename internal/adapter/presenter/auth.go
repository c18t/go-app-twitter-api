package presenter

import (
	"fmt"
	"os"

	"github.com/c18t/go-app-twitter-api/internal/usecase/port"
	"github.com/samber/do/v2"
	"github.com/spf13/cobra"
)

type AuthAuthorizePresenter interface {
	// ShowURL tells the user where to grant access.
	ShowURL(url string)
	// Warn reports a problem that does not stop the authorization.
	Warn(err error)
	Complete(output *port.AuthAuthorizeUseCaseOutputData)
	Suspend(err error)
}

type authAuthorizePresenter struct {
}

func NewAuthAuthorizePresenter(i do.Injector) (AuthAuthorizePresenter, error) {
	return &authAuthorizePresenter{}, nil
}

func (p *authAuthorizePresenter) ShowURL(url string) {
	fmt.Fprintf(os.Stderr, "Opening your browser. If it does not open, visit this URL:\n\n%s\n\nWaiting for authorization...\n", url)
}

func (p *authAuthorizePresenter) Warn(err error) {
	fmt.Fprintln(os.Stderr, "Warning:", err)
}

func (p *authAuthorizePresenter) Complete(output *port.AuthAuthorizeUseCaseOutputData) {
	fmt.Println(output.Message)
}

func (p *authAuthorizePresenter) Suspend(err error) {
	cobra.CheckErr(err)
}
