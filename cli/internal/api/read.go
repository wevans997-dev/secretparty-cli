package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// Reader fetches raw responses for an export. It can only read: anything that
// is not a GET, or a POST to a "filter" listing, is refused before it is sent.
type Reader struct {
	client *Client
	// Pause is the wait before each request, to go easy on the API
	Pause time.Duration
	// RetryWait is the first wait after a failed request. It doubles each time.
	RetryWait time.Duration
}

const readAttempts = 4

// NewReader creates a read-only view of a client
func NewReader(client *Client) *Reader {
	return &Reader{client: client, Pause: 200 * time.Millisecond, RetryWait: 2 * time.Second}
}

// Get fetches a path and returns the response as received
func (r *Reader) Get(path string) (json.RawMessage, error) {
	return r.do(http.MethodGet, path, nil)
}

// Page fetches one page of an event's "tickets" or "invitations"
func (r *Reader) Page(eventID, kind string, page int) (json.RawMessage, error) {
	return r.do(http.MethodPost, fmt.Sprintf("/organize/%s/%s/filter", eventID, kind), map[string]interface{}{
		"filters": map[string]interface{}{},
		"page":    page,
		"limit":   100,
	})
}

func (r *Reader) do(method, path string, body interface{}) (json.RawMessage, error) {
	if method != http.MethodGet && !(method == http.MethodPost && strings.HasSuffix(path, "/filter")) {
		return nil, fmt.Errorf("refusing %s %s: an export only reads", method, path)
	}

	wait := r.RetryWait
	for attempt := 1; ; attempt++ {
		time.Sleep(r.Pause)
		resp, err := r.client.request(method, path, body)
		if err == nil {
			if !json.Valid(resp) {
				return nil, fmt.Errorf("%s did not return JSON", path)
			}
			return resp, nil
		}
		if attempt == readAttempts || !worthRetrying(err) {
			return nil, err
		}
		time.Sleep(wait)
		wait *= 2
	}
}

// worthRetrying is true for connection problems, rate limits and server errors
func worthRetrying(err error) bool {
	var status *StatusError
	if errors.As(err, &status) {
		return status.Code == http.StatusTooManyRequests || status.Code >= 500
	}
	return true
}

// IsUnauthorized reports whether the login is missing or has expired
func IsUnauthorized(err error) bool {
	var status *StatusError
	return errors.As(err, &status) && status.Code == http.StatusUnauthorized
}
