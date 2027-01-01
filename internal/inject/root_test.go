package inject

import (
	"testing"

	"github.com/c18t/go-app-twitter-api/internal/adapter/controller"
	"github.com/c18t/go-app-twitter-api/internal/adapter/presenter"
	"github.com/c18t/go-app-twitter-api/internal/usecase/port"
	"github.com/samber/do/v2"
	"github.com/spf13/cobra"
)

type fakeVersionPresenter struct {
	message string
	err     error
}

func (p *fakeVersionPresenter) Complete(output *port.RootVersionUseCaseOutputData) {
	p.message = output.Message
}

func (p *fakeVersionPresenter) Suspend(err error) {
	p.err = err
}

func TestRootVersionFlowsThroughContainer(t *testing.T) {
	fake := &fakeVersionPresenter{}
	i := AddRootProvider()
	do.Override(i, func(do.Injector) (presenter.RootVersionPresenter, error) {
		return fake, nil
	})

	c, err := do.Invoke[controller.RootController](i)
	if err != nil {
		t.Fatal(err)
	}
	c.Params().ShowVersion = true
	c.Params().Version = "v1.2.3"

	if err := c.Exec(&cobra.Command{}, nil); err != nil {
		t.Fatal(err)
	}
	if fake.err != nil {
		t.Fatal(fake.err)
	}
	if fake.message != "v1.2.3" {
		t.Errorf("version = %q, want %q", fake.message, "v1.2.3")
	}
}
