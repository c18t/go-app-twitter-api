package port

import (
	"fmt"
	"time"

	"github.com/c18t/go-app-twitter-api/internal/core"
	"github.com/samber/do/v2"
)

type LogUseCaseInputData interface{}
type LogUseCaseOutputData interface{}

// LogRange is a range of whole days in the time zone of Start.
type LogRange struct {
	// Start is the first moment of the first day.
	Start time.Time
	// End is the first moment after the last day. It is zero when the range
	// ends at Now, because the last day is not over or not given.
	End time.Time
	Now time.Time
	// Since and Until are the days as YYYY-MM-DD. Until is empty when it is not
	// given.
	Since, Until string
	// ByDay is true when the days were given as a range, even of one day.
	ByDay bool
}

type LogListUseCaseInputData struct {
	LogUseCaseInputData
	ClientID string
	Range    LogRange
	JSON     bool
}
type LogListUseCaseOutputData struct {
	LogUseCaseOutputData
	Range LogRange
	// Posts are all posts in the range, the oldest first.
	Posts    []TimelinePost
	Warnings []string
	// Responses are the response bodies from X in the order of the requests.
	// JSON asks to print them instead of Posts.
	Responses [][]byte
	JSON      bool
}
type LogListUseCase interface {
	core.UseCase
	Handle(input *LogListUseCaseInputData)
}

type LogUseCaseBus interface {
	Handle(input LogUseCaseInputData)
}
type logUseCaseBus struct {
	list LogListUseCase `do:""`
}

func NewLogUseCaseBus(i do.Injector) (LogUseCaseBus, error) {
	return &logUseCaseBus{
		list: do.MustInvoke[LogListUseCase](i),
	}, nil
}

func (bus *logUseCaseBus) Handle(input LogUseCaseInputData) {
	switch data := input.(type) {
	case *LogListUseCaseInputData:
		bus.list.Handle(data)
	default:
		panic(fmt.Errorf("handler for '%T' is not implemented", data))
	}
}
