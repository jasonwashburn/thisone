package roku

import (
	"context"
	"encoding/xml"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// PlayerState represents the Roku media player state attribute.
type PlayerState string

const (
	// PlayerStatePlay indicates media is currently playing.
	PlayerStatePlay PlayerState = "play"
	// PlayerStatePause indicates media is paused.
	PlayerStatePause PlayerState = "pause"
	// PlayerStateBuffering indicates Roku is buffering media.
	PlayerStateBuffering PlayerState = "buffering"
	// PlayerStateStop indicates playback is stopped.
	PlayerStateStop PlayerState = "stop"
)

// MediaPlayerStatus captures information from /query/media-player.
type MediaPlayerStatus struct {
	State          PlayerState
	Error          bool
	Plugin         PluginInfo
	Format         FormatInfo
	PositionMillis int64
	DurationMillis int64
}

// PluginInfo describes the Roku channel providing playback.
type PluginInfo struct {
	ID        string
	Name      string
	Bandwidth string
}

// FormatInfo describes the media codecs in use.
type FormatInfo struct {
	Audio    string
	Video    string
	Captions string
	DRM      string
}

// MediaPlayer queries the Roku for current playback details.
func (c *Client) MediaPlayer(ctx context.Context) (_ *MediaPlayerStatus, err error) {
	rel := &url.URL{Path: "query/media-player"}
	endpoint := c.baseURL.ResolveReference(rel)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint.String(), http.NoBody)
	if err != nil {
		return nil, fmt.Errorf("create media player request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request media player: %w", err)
	}

	defer func() {
		if resp == nil || resp.Body == nil {
			return
		}
		if cerr := resp.Body.Close(); cerr != nil && err == nil {
			err = fmt.Errorf("close response body: %w", cerr)
		}
	}()

	switch resp.StatusCode {
	case http.StatusOK:
		var envelope mediaPlayerEnvelope
		if err := xml.NewDecoder(resp.Body).Decode(&envelope); err != nil {
			return nil, fmt.Errorf("decode media player response: %w", err)
		}
		status, err := envelope.toStatus()
		if err != nil {
			return nil, err
		}
		return status, nil
	case http.StatusNoContent:
		return nil, ErrMediaPlayerUnsupported
	case http.StatusNotFound:
		return nil, ErrMediaPlayerUnsupported
	default:
		if resp.StatusCode >= 500 {
			return nil, fmt.Errorf("%w: media player status %d", ErrUnavailable, resp.StatusCode)
		}
		return nil, fmt.Errorf("roku media player query failed: status %d", resp.StatusCode)
	}
}

type mediaPlayerEnvelope struct {
	XMLName  xml.Name       `xml:"player"`
	State    string         `xml:"state,attr"`
	Error    bool           `xml:"error,attr"`
	Plugin   pluginEnvelope `xml:"plugin"`
	Format   formatEnvelope `xml:"format"`
	Position string         `xml:"position"`
	Duration string         `xml:"duration"`
}

type pluginEnvelope struct {
	ID        string `xml:"id,attr"`
	Name      string `xml:"name,attr"`
	Bandwidth string `xml:"bandwidth,attr"`
}

type formatEnvelope struct {
	Audio    string `xml:"audio,attr"`
	Video    string `xml:"video,attr"`
	Captions string `xml:"captions,attr"`
	DRM      string `xml:"drm,attr"`
}

func (m mediaPlayerEnvelope) toStatus() (*MediaPlayerStatus, error) {
	position, err := parseMillis(m.Position)
	if err != nil {
		return nil, fmt.Errorf("parse position: %w", err)
	}

	duration, err := parseMillis(m.Duration)
	if err != nil {
		return nil, fmt.Errorf("parse duration: %w", err)
	}

	return &MediaPlayerStatus{
		State: PlayerState(strings.ToLower(m.State)),
		Error: m.Error,
		Plugin: PluginInfo{
			ID:        m.Plugin.ID,
			Name:      m.Plugin.Name,
			Bandwidth: m.Plugin.Bandwidth,
		},
		Format: FormatInfo{
			Audio:    m.Format.Audio,
			Video:    m.Format.Video,
			Captions: m.Format.Captions,
			DRM:      m.Format.DRM,
		},
		PositionMillis: position,
		DurationMillis: duration,
	}, nil
}

func parseMillis(value string) (int64, error) {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return 0, nil
	}

	parts := strings.Fields(trimmed)
	target := parts[0]
	target = strings.TrimSuffix(target, "ms")
	target = strings.TrimSuffix(target, "MS")

	millis, err := strconv.ParseInt(target, 10, 64)
	if err != nil {
		return 0, err
	}
	return millis, nil
}
