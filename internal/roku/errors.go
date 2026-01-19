// Package roku contains helpers for interacting with Roku ECP endpoints.
package roku

import "errors"

// ErrUnavailable indicates the Roku device could not be reached after retries.
var ErrUnavailable = errors.New("roku unavailable")

// ErrMediaPlayerUnsupported indicates the Roku firmware/channel combination
// does not expose the /query/media-player endpoint.
var ErrMediaPlayerUnsupported = errors.New("media player unsupported")
