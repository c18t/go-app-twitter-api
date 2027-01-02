package core

import "time"

// Clock returns the current time in the time zone of the user.
type Clock func() time.Time
