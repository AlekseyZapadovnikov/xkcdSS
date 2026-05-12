package xkcd

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"time"

	"yadro.com/course/update/core"
)

const adapterOP = "xkcd adapter"

type Client struct {
	log    *slog.Logger
	client HTTPDoer
	url    string
}

type HTTPDoer interface {
	Do(*http.Request) (*http.Response, error)
}

func NewClient(url string, timeout time.Duration, log *slog.Logger) (*Client, error) {
	if url == "" {
		return nil, fmt.Errorf("empty base url specified")
	}

	localLog := log.With("adapter", adapterOP)
	return &Client{
		client: &http.Client{Timeout: timeout},
		log:    localLog,
		url:    url,
	}, nil
}

type xkcdResponse struct {
	ID          int    `json:"num"`
	URL         string `json:"img"`
	Title       string `json:"title"`
	SafeTitle   string `json:"safe_title"`
	Description string `json:"alt"`
	Transcript  string `json:"transcript"`
}

func (c *Client) Get(ctx context.Context, id int) (core.XKCDInfo, error) {
	log := c.log.With("method", "GET comics")

	reqURL := fmt.Sprintf("%s/%d/info.0.json", c.url, id)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL, nil)
	if err != nil {
		log.Error("create request failed", "error", err)
		return core.XKCDInfo{}, fmt.Errorf("create request: %w", err)
	}

	resp, err := c.client.Do(req)
	if err != nil {
		log.Error("send request failed", "error", err)
		return core.XKCDInfo{}, fmt.Errorf("fetch comics: %w", err)
	}
	defer closeOrLog(resp.Body, log)

	if resp.StatusCode != http.StatusOK {
		log.Error("request failed with status code", "code", resp.StatusCode)
		return core.XKCDInfo{}, fmt.Errorf("unexpected status: %s", resp.Status)
	}

	var xkcdResp xkcdResponse
	if err := json.NewDecoder(resp.Body).Decode(&xkcdResp); err != nil {
		log.Error("unmarshal response body failed", "error", err)
		return core.XKCDInfo{}, fmt.Errorf("decode response: %w", err)
	}

	resTitle := xkcdResp.Title
	if xkcdResp.SafeTitle != "" {
		resTitle = xkcdResp.SafeTitle
	}

	return core.XKCDInfo{
		ID:            xkcdResp.ID,
		URL:           xkcdResp.URL,
		Title:         resTitle,
		Description:   xkcdResp.Description,
		Transcription: xkcdResp.Transcript,
	}, nil
}

func (c *Client) LastID(ctx context.Context) (int, error) {
	log := c.log.With("method", "lastID")

	reqURL := fmt.Sprintf("%s/info.0.json", c.url)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL, nil)
	if err != nil {
		log.Error("create request failed", "error", err)
		return 0, fmt.Errorf("create request: %w", err)
	}

	resp, err := c.client.Do(req)
	if err != nil {
		log.Error("send request failed", "error", err)
		return 0, fmt.Errorf("fetch last id: %w", err)
	}
	defer closeOrLog(resp.Body, log)

	if resp.StatusCode != http.StatusOK {
		log.Error("request failed with status code", "code", resp.StatusCode)
		return 0, fmt.Errorf("unexpected status: %s", resp.Status)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Error("read response body failed", "error", err)
		return 0, fmt.Errorf("read response: %w", err)
	}

	var xkcdResp xkcdResponse
	if err := json.Unmarshal(body, &xkcdResp); err != nil {
		log.Error("unmarshal response body failed", "error", err)
		return 0, fmt.Errorf("decode response: %w", err)
	}

	return xkcdResp.ID, nil
}

func closeOrLog(closer io.Closer, logger *slog.Logger) {
	err := closer.Close()
	if err != nil {
		logger.Warn("close error", "err", err)
	}
}
