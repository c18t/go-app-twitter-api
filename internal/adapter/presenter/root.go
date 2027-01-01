package presenter

import (
	"fmt"

	"github.com/c18t/go-app-twitter-api/internal/usecase/port"
	"github.com/samber/do/v2"
	"github.com/spf13/cobra"
)

type RootVersionPresenter interface {
	Complete(output *port.RootVersionUseCaseOutputData)
	Suspend(err error)
}

type rootVersionPresenter struct {
}

func NewRootVersionPresenter(i do.Injector) (RootVersionPresenter, error) {
	return &rootVersionPresenter{}, nil
}

func (p *rootVersionPresenter) Complete(output *port.RootVersionUseCaseOutputData) {
	fmt.Println(output.Message)
}

func (p *rootVersionPresenter) Suspend(err error) {
	cobra.CheckErr(err)
}
