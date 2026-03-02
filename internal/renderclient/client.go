package renderclient

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"
)

var ErrServiceUnavailable = errors.New("render service unavailable")

type RenderRequest struct {
	URL              string `json:"url"`
	WaitMS           int    `json:"wait_ms,omitempty"`
	Scroll           bool   `json:"scroll,omitempty"`
	UserAgentProfile string `json:"user_agent_profile,omitempty"`
}

type RenderResponse struct {
	RequestURL  string `json:"request_url"`
	FinalURL    string `json:"final_url"`
	Status      int    `json:"status"`
	ContentType string `json:"content_type"`
	Title       string `json:"title"`
	HTML        string `json:"html"`
}

type Client struct {
	endpoint   string
	httpClient *http.Client
	retryMax   int
	backoff    time.Duration
}

func New(endpoint string, timeout time.Duration, retryMax int) *Client {
	return &Client{
		endpoint: endpoint,
		httpClient: &http.Client{
			Timeout: timeout,
		},
		retryMax: retryMax,
		backoff:  250 * time.Millisecond,
	}
}

func (c *Client) Render(ctx context.Context, req RenderRequest) (RenderResponse, error) {
	var lastErr error
	for attempt := 0; attempt <= c.retryMax; attempt++ {
		resp, retry, err := c.doOnce(ctx, req)
		if err == nil {
			return resp, nil
		}
		lastErr = err
		if !retry || attempt == c.retryMax {
			return RenderResponse{}, lastErr
		}
		timer := time.NewTimer(c.backoff * time.Duration(attempt+1))
		select {
		case <-ctx.Done():
			timer.Stop()
			return RenderResponse{}, ctx.Err()
		case <-timer.C:
		}
	}
	return RenderResponse{}, lastErr
}

func (c *Client) doOnce(ctx context.Context, req RenderRequest) (RenderResponse, bool, error) {
	body, err := json.Marshal(req)
	if err != nil {
		return RenderResponse{}, false, fmt.Errorf("marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.endpoint, bytes.NewReader(body))
	if err != nil {
		return RenderResponse{}, false, fmt.Errorf("create request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")

	httpResp, err := c.httpClient.Do(httpReq)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
			return RenderResponse{}, true, fmt.Errorf("render request timeout: %w", err)
		}
		return RenderResponse{}, true, fmt.Errorf("%w: endpoint=%s: %v", ErrServiceUnavailable, c.endpoint, err)
	}
	defer httpResp.Body.Close()

	data, readErr := io.ReadAll(httpResp.Body)
	if readErr != nil {
		return RenderResponse{}, true, fmt.Errorf("read response body: %w", readErr)
	}

	switch {
	case httpResp.StatusCode >= 500:
		return RenderResponse{}, true, fmt.Errorf("render service 5xx: status=%d body=%s", httpResp.StatusCode, string(data))
	case httpResp.StatusCode >= 400:
		return RenderResponse{}, false, fmt.Errorf("render service 4xx: status=%d body=%s", httpResp.StatusCode, string(data))
	}

	var out RenderResponse
	if err := json.Unmarshal(data, &out); err != nil {
		return RenderResponse{}, false, fmt.Errorf("decode response: %w", err)
	}
	return out, false, nil
}
