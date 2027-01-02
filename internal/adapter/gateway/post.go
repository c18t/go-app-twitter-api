package gateway

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptrace"
	"strings"
	"sync/atomic"

	"github.com/c18t/go-app-twitter-api/internal/usecase/port"
	"github.com/samber/do/v2"
)

const (
	createPostURL   = "https://api.x.com/2/tweets"
	maxResponseSize = 1 << 20
)

type postGateway struct {
	client *http.Client `do:""`
}

func NewPostGateway(i do.Injector) (port.PostGateway, error) {
	return &postGateway{client: do.MustInvoke[*http.Client](i)}, nil
}

func (g *postGateway) Create(ctx context.Context, accessToken, text string) (*port.Post, error) {
	body, err := json.Marshal(struct {
		Text string `json:"text"`
	}{text})
	if err != nil {
		return nil, fmt.Errorf("encode post: %w", err)
	}

	// Before a connection exists, X cannot have received the post.
	var connected atomic.Bool
	ctx = httptrace.WithClientTrace(ctx, &httptrace.ClientTrace{
		GotConn: func(httptrace.GotConnInfo) { connected.Store(true) },
	})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, createPostURL, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	// With GetBody, net/http can send the post again by itself, for example when
	// an HTTP/2 server refuses the stream. One run must send one request.
	req.GetBody = nil
	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Content-Type", "application/json")

	res, err := g.client.Do(req)
	if err != nil {
		if connected.Load() {
			return nil, fmt.Errorf("%w (%w)", port.ErrPostUnknown, err)
		}
		return nil, fmt.Errorf("connect to X: %w", err)
	}
	defer func() { _ = res.Body.Close() }()
	data, readErr := io.ReadAll(io.LimitReader(res.Body, maxResponseSize))

	switch {
	case res.StatusCode >= 200 && res.StatusCode < 300:
		if readErr != nil {
			return nil, fmt.Errorf("%w (read response: %w)", port.ErrPostUnknown, readErr)
		}
		return parsePost(res.StatusCode, data)
	case res.StatusCode == http.StatusUnauthorized:
		return nil, fmt.Errorf("%w (%s)", port.ErrAuthRequired, describeFailure(res.StatusCode, data))
	case res.StatusCode == http.StatusPaymentRequired:
		return nil, fmt.Errorf("the X API credits are insufficient (%s)", describeFailure(res.StatusCode, data))
	case res.StatusCode >= 400 && res.StatusCode < 500:
		return nil, fmt.Errorf("not posted: %s", describeFailure(res.StatusCode, data))
	default:
		return nil, fmt.Errorf("%w (%s)", port.ErrPostUnknown, describeFailure(res.StatusCode, data))
	}
}

func parsePost(status int, data []byte) (*port.Post, error) {
	var response struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if json.Unmarshal(data, &response) != nil || !port.ValidID(response.Data.ID) {
		return nil, fmt.Errorf("%w (HTTP %d from X has no post ID)", port.ErrPostUnknown, status)
	}
	return &port.Post{ID: response.Data.ID, Response: data}, nil
}

// describeFailure adds the explanation of X to the HTTP status.
func describeFailure(status int, data []byte) string {
	description := fmt.Sprintf("HTTP %d from X", status)
	if reason := explainProblem(data); reason != "" {
		description += ": " + reason
	}
	return description
}

// explainProblem quotes only the fields in which X explains a problem. It
// returns an empty string when there are none.
func explainProblem(data []byte) string {
	var problem struct {
		Title   string `json:"title"`
		Detail  string `json:"detail"`
		Message string `json:"message"`
	}
	// A body that is not JSON, such as a proxy's page, explains nothing.
	if json.Unmarshal(data, &problem) != nil {
		return ""
	}
	var parts []string
	for _, part := range []string{problem.Title, problem.Detail, problem.Message} {
		if part != "" {
			parts = append(parts, part)
		}
	}
	return strings.Join(parts, ": ")
}
