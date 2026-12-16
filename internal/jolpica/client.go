package jolpica

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"golang.org/x/time/rate"
)

const baseURL = "https://api.jolpi.ca/ergast/f1"

type Client struct {
	http    *http.Client
	limiter *rate.Limiter
}

func New() *Client {
	return &Client{
		http:    &http.Client{Timeout: 20 * time.Second},
		limiter: rate.NewLimiter(rate.Every(time.Second), 1),
	}
}

func (c *Client) get(ctx context.Context, path string, q url.Values, out any) error {
	u := baseURL + path
	if len(q) > 0 {
		u += "?" + q.Encode()
	}

	const maxAttempts = 6

	var lastErr error

	for attempt := 1; attempt <= maxAttempts; attempt++ {
		if err := c.limiter.Wait(ctx); err != nil {
			return err
		}

		req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
		if err != nil {
			return err
		}

		resp, err := c.http.Do(req)

		if err != nil {
			lastErr = err
		} else {
			body, readErr := io.ReadAll(resp.Body)
			retryAfter := resp.Header.Get("Retry-After")
			status := resp.StatusCode
			resp.Body.Close()

			if readErr != nil {
				lastErr = readErr
			} else if status == http.StatusOK {
				if err := json.Unmarshal(body, out); err != nil {
					return fmt.Errorf("decode response from %s: %w", u, err)
				}
				return nil
			} else if status == http.StatusTooManyRequests || status >= 500 {
				lastErr = fmt.Errorf("GET %s: status %d", u, status)

				if attempt == maxAttempts {
					break
				}

				delay := time.Duration(1<<attempt) * time.Second

				if seconds, err := strconv.Atoi(strings.TrimSpace(retryAfter)); err == nil && seconds > 0 {
					delay = time.Duration(seconds) * time.Second
				}

				select {
				case <-time.After(delay):
				case <-ctx.Done():
					return ctx.Err()
				}

				continue
			} else {
				return fmt.Errorf("GET %s: unexpected status %d: %s", u, status, string(body))
			}
		}

		if attempt == maxAttempts {
			break
		}

		delay := time.Duration(1<<attempt) * time.Second

		select {
		case <-time.After(delay):
		case <-ctx.Done():
			return ctx.Err()
		}
	}

	return fmt.Errorf("GET %s failed after %d attempts: %w", u, maxAttempts, lastErr)
}
