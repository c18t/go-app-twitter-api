package port

import (
	"context"
	"time"
)

// TimelineQuery selects one page of the posts of a user.
type TimelineQuery struct {
	UserID string
	// Start is inclusive and End is exclusive. A zero End means up to now.
	Start, End time.Time
	// PageToken is the NextToken of the previous page, or empty for the first.
	PageToken string
}

// TimelinePost is a post as X returns it. Text is not unescaped.
type TimelinePost struct {
	ID        string
	Text      string
	CreatedAt time.Time
}

// TimelinePage is one page of posts, the newest first.
type TimelinePage struct {
	Posts []TimelinePost
	// NextToken is empty on the last page. A page without posts can have one.
	NextToken string
	// Warnings are the reasons X gives for leaving something out.
	Warnings []string
	// Response is the response body from X, unchanged.
	Response []byte
}

// TimelineGateway reads the posts of the authorized user. X bills each call by
// what it returns, so no method retries. Errors wrap ErrAuthRequired when X
// rejects the access token.
type TimelineGateway interface {
	// UserID returns the ID of the user that accessToken belongs to.
	UserID(ctx context.Context, accessToken string) (string, error)
	// Page fails when any post on the page cannot be read.
	Page(ctx context.Context, accessToken string, query TimelineQuery) (*TimelinePage, error)
}
