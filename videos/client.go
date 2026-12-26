package videos

import (
	"context"
	"errors"
	"io"
	"mime"
	"net/http"
	"time"

	"go.laravel.com/httpclient"
)

var (
	ErrVideoNotFound = errors.New("video not found")
	ErrVideoNotReady = errors.New("video is not ready for download")
)

type Video struct {
	ID            string    `json:"id"`
	OriginalName  string    `json:"original_name"`
	Status        string    `json:"status"`
	FrameCount    int       `json:"frame_count"`
	FailureReason string    `json:"failure_reason,omitempty"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type Download struct {
	FileName string
	Content  io.ReadCloser
}

type Client struct {
	api    *httpclient.Client
	tokens Tokens
}

func NewClient(baseURL string, tokens Tokens) *Client {
	return &Client{
		api:    httpclient.BaseURL(baseURL).AcceptJSON().EnsureSuccessful(),
		tokens: tokens,
	}
}

func (c *Client) List(ctx context.Context, owner Owner) ([]Video, error) {
	api, err := c.authorized(owner)
	if err != nil {
		return nil, err
	}
	return api.GetJSON[[]Video](ctx, "/videos")
}

func (c *Client) Upload(ctx context.Context, owner Owner, files []httpclient.Attachment) error {
	api, err := c.authorized(owner)
	if err != nil {
		return err
	}
	for _, file := range files {
		api = api.Attach("videos", file)
	}
	_, err = api.Timeout(10*time.Minute).Post(ctx, "/videos")
	return err
}

func (c *Client) Download(ctx context.Context, owner Owner, videoID string) (*Download, error) {
	api, err := c.authorized(owner)
	if err != nil {
		return nil, err
	}
	res, err := api.Accept("application/zip").
		URLParameters("id", videoID).
		Stream(ctx, http.MethodGet, "/videos/{id}/download")
	if err != nil {
		return nil, downloadError(err)
	}
	return &Download{FileName: fileName(res.Header.Get("Content-Disposition")), Content: res.Body}, nil
}

func (c *Client) authorized(owner Owner) (*httpclient.Client, error) {
	token, err := c.tokens.Issue(owner, time.Now())
	if err != nil {
		return nil, err
	}
	return c.api.Token(token), nil
}

func fileName(contentDisposition string) string {
	_, params, err := mime.ParseMediaType(contentDisposition)
	if err != nil || params["filename"] == "" {
		return "frames.zip"
	}
	return params["filename"]
}

func downloadError(err error) error {
	var status *httpclient.StatusError
	if !errors.As(err, &status) {
		return err
	}
	switch status.Response.Status {
	case http.StatusNotFound:
		return ErrVideoNotFound
	case http.StatusConflict:
		return ErrVideoNotReady
	default:
		return err
	}
}
