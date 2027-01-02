package gateway

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/c18t/go-app-twitter-api/internal/usecase/port"
	"github.com/samber/do/v2"
)

const (
	myUserURL   = "https://api.x.com/2/users/me"
	userPostURL = "https://api.x.com/2/users/%s/tweets"
	// maxTimelineSize leaves room for a page of 100 long posts.
	maxTimelineSize = 16 << 20
)

type timelineGateway struct {
	client *http.Client `do:""`
}

func NewTimelineGateway(i do.Injector) (port.TimelineGateway, error) {
	return &timelineGateway{client: do.MustInvoke[*http.Client](i)}, nil
}

func (g *timelineGateway) UserID(ctx context.Context, accessToken string) (string, error) {
	data, err := g.get(ctx, accessToken, myUserURL)
	if err != nil {
		return "", fmt.Errorf("get the user ID: %w", err)
	}
	var response struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
		Errors []json.RawMessage `json:"errors"`
	}
	if json.Unmarshal(data, &response) != nil || !port.ValidID(response.Data.ID) {
		if len(response.Errors) > 0 {
			return "", fmt.Errorf("get the user ID: %s", strings.Join(explainErrors(response.Errors), "; "))
		}
		return "", errors.New("get the user ID: the response from X has no user ID")
	}
	return response.Data.ID, nil
}

func (g *timelineGateway) Page(ctx context.Context, accessToken string, query port.TimelineQuery) (*port.TimelinePage, error) {
	if !port.ValidID(query.UserID) {
		return nil, errors.New("get posts: the user ID is invalid")
	}
	// The official sources disagree on the names: the guides use tweet.fields and
	// note_tweet, the OpenAPI definition post.fields and note_post. Follow the
	// definition.
	values := url.Values{
		"max_results": {"100"},
		"post.fields": {"created_at,note_post"},
		"start_time":  {formatTime(query.Start)},
	}
	if !query.End.IsZero() {
		values.Set("end_time", formatTime(query.End))
	}
	if query.PageToken != "" {
		values.Set("pagination_token", query.PageToken)
	}
	data, err := g.get(ctx, accessToken, fmt.Sprintf(userPostURL, query.UserID)+"?"+values.Encode())
	if err != nil {
		return nil, fmt.Errorf("get posts: %w", err)
	}
	page, err := parseTimeline(data)
	if err != nil {
		return nil, fmt.Errorf("get posts: %w", err)
	}
	return page, nil
}

// formatTime drops the fraction of a second, which the days do not have.
func formatTime(t time.Time) string { return t.UTC().Format(time.RFC3339) }

// get sends one request and returns the body of a successful response.
func (g *timelineGateway) get(ctx context.Context, accessToken, target string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	// net/http sends a GET again by itself when a reused connection breaks. X
	// may have billed the first one, so do not reuse connections.
	req.Close = true
	req.Header.Set("Authorization", "Bearer "+accessToken)

	res, err := g.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request to X: %w", err)
	}
	defer func() { _ = res.Body.Close() }()
	data, err := io.ReadAll(io.LimitReader(res.Body, maxTimelineSize+1))

	switch {
	case res.StatusCode == http.StatusUnauthorized:
		return nil, fmt.Errorf("%w (%s)", port.ErrAuthRequired, describeFailure(res.StatusCode, data))
	case res.StatusCode == http.StatusPaymentRequired:
		return nil, fmt.Errorf("the X API credits are insufficient (%s)", describeFailure(res.StatusCode, data))
	case res.StatusCode != http.StatusOK:
		return nil, errors.New(describeFailure(res.StatusCode, data))
	case err != nil:
		return nil, fmt.Errorf("read response: %w", err)
	case len(data) > maxTimelineSize:
		return nil, fmt.Errorf("the response from X is larger than %d bytes", maxTimelineSize)
	}
	return data, nil
}

func parseTimeline(data []byte) (*port.TimelinePage, error) {
	var response struct {
		Data []struct {
			ID        string    `json:"id"`
			Text      *string   `json:"text"`
			CreatedAt time.Time `json:"created_at"`
			// NotePost has the full text of a post over 280 characters.
			NotePost *struct {
				Text *string `json:"text"`
			} `json:"note_post"`
		} `json:"data"`
		Errors []json.RawMessage `json:"errors"`
		Meta   *struct {
			NextToken string `json:"next_token"`
		} `json:"meta"`
	}
	// The cause is left out because it can quote the response.
	if json.Unmarshal(data, &response) != nil {
		return nil, errors.New("unexpected response from X")
	}

	page := &port.TimelinePage{Response: data, Warnings: explainErrors(response.Errors)}
	if len(response.Data) == 0 && len(page.Warnings) > 0 {
		return nil, errors.New(strings.Join(page.Warnings, "; "))
	}
	// Without meta, no posts and a next page cannot be told from a broken response.
	if response.Meta == nil {
		return nil, errors.New("the response from X has no meta")
	}
	page.NextToken = response.Meta.NextToken

	for n, post := range response.Data {
		text := post.Text
		if post.NotePost != nil {
			text = post.NotePost.Text
		}
		if !port.ValidID(post.ID) || text == nil || post.CreatedAt.IsZero() {
			return nil, fmt.Errorf("post %d in the response from X has no ID, text or time", n+1)
		}
		page.Posts = append(page.Posts, port.TimelinePost{ID: post.ID, Text: *text, CreatedAt: post.CreatedAt})
	}
	return page, nil
}

// explainErrors describes the errors in a successful response. It leaves out
// the HTTP status, which would read as a success.
func explainErrors(problems []json.RawMessage) []string {
	var reasons []string
	for _, problem := range problems {
		reason := explainProblem(problem)
		if reason == "" {
			reason = "X reported an error without a reason"
		}
		reasons = append(reasons, reason)
	}
	return reasons
}
