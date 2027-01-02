package gateway

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/c18t/go-app-twitter-api/internal/usecase/port"
)

var (
	testStart = time.Date(2027, 1, 2, 0, 0, 0, 0, time.FixedZone("JST", 9*60*60))
	testQuery = port.TimelineQuery{UserID: "7", Start: testStart, End: testStart.AddDate(0, 0, 1)}
)

// timelineCalls are the requests that share the handling of failures.
var timelineCalls = map[string]func(g *timelineGateway) error{
	"user ID": func(g *timelineGateway) error {
		_, err := g.UserID(context.Background(), "secret-access")
		return err
	},
	"page": func(g *timelineGateway) error {
		_, err := g.Page(context.Background(), "secret-access", testQuery)
		return err
	},
}

func TestUserID(t *testing.T) {
	var method, authorization string
	client, transport := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		method, authorization = r.Method, r.Header.Get("Authorization")
		respond(http.StatusOK, `{"data":{"id":"1234567890123456789","name":"n","username":"u"}}`)(w, r)
	})
	id, err := (&timelineGateway{client: client}).UserID(context.Background(), "the-token")
	if err != nil {
		t.Fatal(err)
	}
	if id != "1234567890123456789" || method != http.MethodGet || authorization != "Bearer the-token" {
		t.Errorf("id = %s, method = %s", id, method)
	}
	if len(transport.urls) != 1 || transport.urls[0] != "https://api.x.com/2/users/me" {
		t.Errorf("requests = %v", transport.urls)
	}
}

func TestUserIDRejectsUnusableResponse(t *testing.T) {
	for name, tt := range map[string]struct{ body, message string }{
		"no data":     {`{}`, "no user ID"},
		"not JSON":    {`secret`, "no user ID"},
		"only errors": {`{"errors":[{"title":"Forbidden","detail":"No access","token":"secret"}]}`, "get the user ID: Forbidden: No access"},
		"not a digit": {`{"data":{"id":"7/../secret"}}`, "no user ID"},
		"too long":    {`{"data":{"id":"12345678901234567890"}}`, "no user ID"},
	} {
		t.Run(name, func(t *testing.T) {
			client, _ := newTestClient(t, respond(http.StatusOK, tt.body))
			id, err := (&timelineGateway{client: client}).UserID(context.Background(), "secret-access")
			if err == nil || id != "" || !strings.Contains(err.Error(), tt.message) {
				t.Fatalf("id = %q, err = %v, want %q", id, err, tt.message)
			}
			assertNoSecret(t, err)
		})
	}
}

func TestTimelineReportsHTTPFailure(t *testing.T) {
	const problem = `{"title":"The title","detail":"The detail","token":"secret"}`
	for call, run := range timelineCalls {
		for name, tt := range map[string]struct {
			status       int
			body         string
			authRequired bool
			message      string
		}{
			"redirect":         {http.StatusTemporaryRedirect, ``, false, "HTTP 307 from X"},
			"bad request":      {http.StatusBadRequest, problem, false, "HTTP 400 from X: The title: The detail"},
			"unauthorized":     {http.StatusUnauthorized, problem, true, "HTTP 401 from X"},
			"payment required": {http.StatusPaymentRequired, problem, false, "credits are insufficient"},
			"rate limit":       {http.StatusTooManyRequests, problem, false, "HTTP 429 from X: The title: The detail"},
			"server error":     {http.StatusInternalServerError, `<p>secret</p>`, false, "HTTP 500 from X"},
			"unavailable":      {http.StatusServiceUnavailable, problem, false, "HTTP 503 from X: The title"},
		} {
			t.Run(call+"/"+name, func(t *testing.T) {
				client, transport := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
					w.Header().Set("Location", "https://example.com/")
					respond(tt.status, tt.body)(w, r)
				})
				err := run(&timelineGateway{client: client})
				if err == nil || !strings.Contains(err.Error(), tt.message) {
					t.Fatalf("err = %v, want %q", err, tt.message)
				}
				if errors.Is(err, port.ErrAuthRequired) != tt.authRequired {
					t.Errorf("err = %v, want auth required = %v", err, tt.authRequired)
				}
				assertNoSecret(t, err)
				if len(transport.urls) != 1 {
					t.Errorf("sent %d requests, want 1", len(transport.urls))
				}
			})
		}
	}
}

func TestTimelineReportsConnectionFailure(t *testing.T) {
	for call, run := range timelineCalls {
		t.Run(call, func(t *testing.T) {
			server := httptest.NewServer(http.NotFoundHandler())
			transport := &toServer{host: strings.TrimPrefix(server.URL, "http://")}
			server.Close()

			err := run(&timelineGateway{client: &http.Client{Transport: transport}})
			if err == nil || errors.Is(err, port.ErrAuthRequired) {
				t.Fatalf("err = %v, want a connection error", err)
			}
			assertNoSecret(t, err)
		})
	}
}

// net/http repeats a GET by itself when a reused connection breaks.
func TestTimelineIsNotSentTwiceOnBrokenConnection(t *testing.T) {
	var received atomic.Int32
	client, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if received.Add(1) > 1 {
			panic(http.ErrAbortHandler)
		}
		respond(http.StatusOK, `{"meta":{"result_count":0}}`)(w, r)
	})
	g := &timelineGateway{client: client}
	if _, err := g.Page(context.Background(), "secret-access", testQuery); err != nil {
		t.Fatal(err)
	}
	if _, err := g.Page(context.Background(), "secret-access", testQuery); err == nil {
		t.Error("want an error from the broken connection")
	}
	if got := received.Load(); got != 2 {
		t.Errorf("the server received %d requests, want 2", got)
	}
}

func TestPageQuery(t *testing.T) {
	first := url.Values{
		"max_results": {"100"},
		"post.fields": {"created_at,note_post"},
		"start_time":  {"2027-01-01T15:00:00Z"},
		"end_time":    {"2027-01-02T15:00:00Z"},
	}
	untilNow := url.Values{
		"max_results":      {"100"},
		"post.fields":      {"created_at,note_post"},
		"start_time":       {"2027-01-01T15:00:00Z"},
		"pagination_token": {"a&b"},
	}
	for name, tt := range map[string]struct {
		query port.TimelineQuery
		want  url.Values
	}{
		"first page":        {testQuery, first},
		"next page, no end": {port.TimelineQuery{UserID: "7", Start: testStart, PageToken: "a&b"}, untilNow},
	} {
		t.Run(name, func(t *testing.T) {
			client, transport := newTestClient(t, respond(http.StatusOK, `{"meta":{"result_count":0}}`))
			if _, err := (&timelineGateway{client: client}).Page(context.Background(), "secret-access", tt.query); err != nil {
				t.Fatal(err)
			}
			if len(transport.urls) != 1 {
				t.Fatalf("requests = %v, want 1", transport.urls)
			}
			u, err := url.Parse(transport.urls[0])
			if err != nil {
				t.Fatal(err)
			}
			if got := u.Scheme + "://" + u.Host + u.Path; got != "https://api.x.com/2/users/7/tweets" {
				t.Errorf("endpoint = %s", got)
			}
			if !reflect.DeepEqual(u.Query(), tt.want) {
				t.Errorf("query = %v, want %v", u.Query(), tt.want)
			}
		})
	}
}

func TestPageRejectsWrongUserID(t *testing.T) {
	client, transport := newTestClient(t, respond(http.StatusOK, `{"meta":{}}`))
	_, err := (&timelineGateway{client: client}).Page(context.Background(), "secret-access", port.TimelineQuery{UserID: "../me"})
	if err == nil || len(transport.urls) != 0 {
		t.Errorf("err = %v, requests = %v, want no request", err, transport.urls)
	}
}

func TestPageParsesPosts(t *testing.T) {
	at := time.Date(2027, 1, 2, 0, 15, 0, 0, time.UTC)
	for name, tt := range map[string]struct {
		body     string
		posts    []port.TimelinePost
		next     string
		warnings []string
	}{
		"posts": {
			`{"data": [{"id":"2","text":"b &amp; c","created_at":"2027-01-02T00:15:00.000Z","new_field":[1]},` +
				`{"id":"1","text":"cut…","created_at":"2027-01-02T00:15:00.000Z","note_post":{"text":"the full text"}}],` +
				`"meta":{"result_count":2,"next_token":"more"}}`,
			[]port.TimelinePost{{ID: "2", Text: "b &amp; c", CreatedAt: at}, {ID: "1", Text: "the full text", CreatedAt: at}},
			"more", nil,
		},
		"no posts":                 {`{"meta":{"result_count":0}}`, nil, "", nil},
		"no posts but a next page": {`{"data":[],"meta":{"result_count":0,"next_token":"more"}}`, nil, "more", nil},
		"posts and errors": {
			`{"data":[{"id":"1","text":"a","created_at":"2027-01-02T00:15:00Z"}],"errors":[{"title":"Not Found","detail":"Gone"}],"meta":{}}`,
			[]port.TimelinePost{{ID: "1", Text: "a", CreatedAt: at}}, "", []string{"Not Found: Gone"},
		},
	} {
		t.Run(name, func(t *testing.T) {
			client, _ := newTestClient(t, respond(http.StatusOK, tt.body))
			page, err := (&timelineGateway{client: client}).Page(context.Background(), "secret-access", testQuery)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(page.Posts, tt.posts) || page.NextToken != tt.next || !reflect.DeepEqual(page.Warnings, tt.warnings) {
				t.Errorf("page = %+v", page)
			}
			if string(page.Response) != tt.body {
				t.Errorf("response = %s, want it unchanged", page.Response)
			}
		})
	}
}

func TestPageRejectsUnusableResponse(t *testing.T) {
	const post = `{"data":[{"id":"1","text":"a","created_at":"2027-01-02T00:15:00Z"},%],"meta":{}}`
	for name, tt := range map[string]struct{ body, message string }{
		"only errors":     {`{"errors":[{"title":"Forbidden","detail":"No access","token":"secret"}]}`, "get posts: Forbidden: No access"},
		"unexplained":     {`{"errors":[{"token":"secret"}]}`, "get posts: X reported an error without a reason"},
		"not JSON":        {`secret`, "unexpected response"},
		"cut JSON":        {`{"data":[{"id":"1","text":"secret`, "unexpected response"},
		"no meta":         {`{}`, "no meta"},
		"no ID":           {strings.Replace(post, "%", `{"text":"secret","created_at":"2027-01-02T00:15:00Z"}`, 1), "post 2"},
		"wrong ID":        {strings.Replace(post, "%", `{"id":"secret","text":"a","created_at":"2027-01-02T00:15:00Z"}`, 1), "post 2"},
		"no text":         {strings.Replace(post, "%", `{"id":"2","created_at":"2027-01-02T00:15:00Z"}`, 1), "post 2"},
		"no text in note": {strings.Replace(post, "%", `{"id":"2","text":"secret","note_post":{},"created_at":"2027-01-02T00:15:00Z"}`, 1), "post 2"},
		"no time":         {strings.Replace(post, "%", `{"id":"2","text":"secret"}`, 1), "post 2"},
		"wrong time":      {strings.Replace(post, "%", `{"id":"2","text":"a","created_at":"secret"}`, 1), "unexpected response"},
		"too large":       {`{"meta":{},"x":"` + strings.Repeat("a", maxTimelineSize) + `"}`, "larger than 16777216 bytes"},
	} {
		t.Run(name, func(t *testing.T) {
			client, _ := newTestClient(t, respond(http.StatusOK, tt.body))
			page, err := (&timelineGateway{client: client}).Page(context.Background(), "secret-access", testQuery)
			if err == nil || page != nil || !strings.Contains(err.Error(), tt.message) {
				t.Fatalf("err = %v, want %q", err, tt.message)
			}
			assertNoSecret(t, err)
		})
	}
}

func TestPageRejectsTruncatedBody(t *testing.T) {
	// The part that arrives is valid, so only the length reveals the loss.
	client, transport := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", "1000")
		respond(http.StatusOK, `{"meta":{"result_count":0}}`)(w, r)
	})
	_, err := (&timelineGateway{client: client}).Page(context.Background(), "secret-access", testQuery)
	if err == nil || !strings.Contains(err.Error(), "read response") {
		t.Fatalf("err = %v, want a read error", err)
	}
	if len(transport.urls) != 1 {
		t.Errorf("sent %d requests, want 1", len(transport.urls))
	}
}
