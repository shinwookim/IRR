package stream

import (
	"fmt"
	"net/url"
)

func ValidateURL(streamURL string) error {
	u, err := url.ParseRequestURI(streamURL)
	if err != nil {
		return fmt.Errorf("invalid stream_url: %w", err)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return fmt.Errorf("stream_url must use http or https")
	}
	if u.Host == "" {
		return fmt.Errorf("stream_url must include a host")
	}
	if u.User != nil {
		return fmt.Errorf("stream_url must not contain embedded credentials")
	}
	return nil
}
