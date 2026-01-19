package roku

import "errors"

// ErrUnavailable indicates the Roku device could not be reached after retries.
var ErrUnavailable = errors.New("roku unavailable")
