package roku

import "context"

// DefaultRestartSequence represents the key presses to restart a YouTube video.
var DefaultRestartSequence = []string{
	"Home",
	"Up",
	"Up",
	"Right",
	"Right",
	"Select",
}

// RestartYouTube restarts the current video using a keypress sequence.
func (c *Client) RestartYouTube(ctx context.Context) error {
	return c.SendSequence(ctx, DefaultRestartSequence)
}
