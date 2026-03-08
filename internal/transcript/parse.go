package transcript

import (
	"fmt"
	"net/url"
	"regexp"
	"strings"
)

var videoIDRegex = regexp.MustCompile(`^[a-zA-Z0-9_-]{11}$`)

// ParseVideoID extracts a YouTube video ID from a URL or raw ID string.
func ParseVideoID(input string) (string, error) {
	if videoIDRegex.MatchString(input) {
		return input, nil
	}

	u, err := url.Parse(input)
	if err != nil {
		return "", fmt.Errorf("cannot parse URL %q: %w", input, err)
	}

	switch {
	case u.Host == "youtu.be":
		id := strings.TrimPrefix(u.Path, "/")
		if id == "" {
			return "", fmt.Errorf("no video ID in short URL")
		}
		return id, nil
	case strings.Contains(u.Host, "youtube.com"):
		if strings.HasPrefix(u.Path, "/embed/") {
			id := strings.TrimPrefix(u.Path, "/embed/")
			if idx := strings.Index(id, "/"); idx >= 0 {
				id = id[:idx]
			}
			return id, nil
		}
		id := u.Query().Get("v")
		if id == "" {
			return "", fmt.Errorf("no 'v' parameter in URL")
		}
		return id, nil
	default:
		return "", fmt.Errorf("unsupported URL host: %s", u.Host)
	}
}
