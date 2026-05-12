package xkcd

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"yadro.com/course/update/mocks"
)

func dummyLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func jsonResponse(statusCode int, status string, body string) *http.Response {
	return &http.Response{
		StatusCode: statusCode,
		Status:     status,
		Body:       io.NopCloser(strings.NewReader(body)),
	}
}

func TestNewClientRejectsEmptyBaseURL(t *testing.T) {
	t.Parallel()
	client, err := NewClient("", time.Second, dummyLogger())

	require.Error(t, err)
	assert.Nil(t, client)
}

func TestClient_Get(t *testing.T) {
	t.Parallel()
	httpClient := mocks.NewMockHTTPDoer(t)
	client := &Client{
		log:    dummyLogger(),
		client: httpClient,
		url:    "https://xkcd.test",
	}

	httpClient.EXPECT().Do(mock.MatchedBy(func(req *http.Request) bool {
		return req.Method == http.MethodGet && req.URL.String() == "https://xkcd.test/123/info.0.json"
	})).Return(jsonResponse(http.StatusOK, "200 OK", `{
		"num": 123,
		"img": "https://imgs.xkcd.com/comics/test.png",
		"title": "Raw title",
		"safe_title": "Safe title",
		"alt": "Alt text",
		"transcript": "Transcript"
	}`), nil)

	info, err := client.Get(context.Background(), 123)

	require.NoError(t, err)
	assert.Equal(t, 123, info.ID)
	assert.Equal(t, "https://imgs.xkcd.com/comics/test.png", info.URL)
	assert.Equal(t, "Safe title", info.Title)
	assert.Equal(t, "Alt text", info.Description)
	assert.Equal(t, "Transcript", info.Transcription)
}

func TestClient_GetUsesTitleWhenSafeTitleIsEmpty(t *testing.T) {
	t.Parallel()
	httpClient := mocks.NewMockHTTPDoer(t)
	client := &Client{log: dummyLogger(), client: httpClient, url: "https://xkcd.test"}

	httpClient.EXPECT().Do(mock.Anything).Return(jsonResponse(http.StatusOK, "200 OK", `{
		"num": 7,
		"img": "https://imgs.xkcd.com/comics/test.png",
		"title": "Raw title",
		"safe_title": "",
		"alt": "Alt text",
		"transcript": "Transcript"
	}`), nil)

	info, err := client.Get(context.Background(), 7)

	require.NoError(t, err)
	assert.Equal(t, "Raw title", info.Title)
}

func TestClient_GetErrors(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name      string
		response  *http.Response
		clientErr error
	}{
		{name: "do error", clientErr: errors.New("network error")},
		{name: "non ok status", response: jsonResponse(http.StatusInternalServerError, "500 Internal Server Error", `{}`)},
		{name: "invalid json", response: jsonResponse(http.StatusOK, "200 OK", `{`)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			httpClient := mocks.NewMockHTTPDoer(t)
			client := &Client{log: dummyLogger(), client: httpClient, url: "https://xkcd.test"}
			httpClient.EXPECT().Do(mock.Anything).Return(tt.response, tt.clientErr)

			info, err := client.Get(context.Background(), 1)

			require.Error(t, err)
			assert.Zero(t, info)
		})
	}
}

func TestClient_LastID(t *testing.T) {
	t.Parallel()
	httpClient := mocks.NewMockHTTPDoer(t)
	client := &Client{
		log:    dummyLogger(),
		client: httpClient,
		url:    "https://xkcd.test",
	}

	httpClient.EXPECT().Do(mock.MatchedBy(func(req *http.Request) bool {
		return req.Method == http.MethodGet && req.URL.String() == "https://xkcd.test/info.0.json"
	})).Return(jsonResponse(http.StatusOK, "200 OK", `{"num": 321}`), nil)

	id, err := client.LastID(context.Background())

	require.NoError(t, err)
	assert.Equal(t, 321, id)
}

func TestClient_LastIDErrors(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name      string
		response  *http.Response
		clientErr error
	}{
		{name: "do error", clientErr: errors.New("network error")},
		{name: "non ok status", response: jsonResponse(http.StatusInternalServerError, "500 Internal Server Error", `{}`)},
		{name: "invalid json", response: jsonResponse(http.StatusOK, "200 OK", `{`)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			httpClient := mocks.NewMockHTTPDoer(t)
			client := &Client{log: dummyLogger(), client: httpClient, url: "https://xkcd.test"}
			httpClient.EXPECT().Do(mock.Anything).Return(tt.response, tt.clientErr)

			id, err := client.LastID(context.Background())

			require.Error(t, err)
			assert.Zero(t, id)
		})
	}
}
