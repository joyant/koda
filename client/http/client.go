package http

import (
	"context"
	"io"
	"net/http"
	"net/url"
)

type HTTPClient interface {
	Do(req *http.Request) (*http.Response, error)
}

type Client struct {
	client         HTTPClient
	enc            EncodeRequestFunc
	dec            DecodeResponseFunc
	before         []RequestFunc
	after          []ClientResponseFunc
	finalizer      []ClientFinalizerFunc
	bufferedStream bool
}

func NewClient(options ...ClientOption) *Client {
	c := &Client{
		client: http.DefaultClient,
		enc:    EncodeRawRequest,
		dec:    DecodeNilResponse,
	}
	for _, option := range options {
		option(c)
	}
	return c
}

func (c Client) GET(ctx context.Context, tgt string, request any) (any, error) {
	u, err := url.Parse(tgt)
	if err != nil {
		return nil, err
	}
	return c.do(ctx, http.MethodGet, u, request)
}

func (c Client) POST(ctx context.Context, tgt string, request any) (any, error) {
	u, err := url.Parse(tgt)
	if err != nil {
		return nil, err
	}
	return c.do(ctx, http.MethodPost, u, request)
}

func (c Client) do(ctx context.Context, method string, tgt *url.URL, request any) (any, error) {
	ctx, cancel := context.WithCancel(ctx)

	var (
		resp *http.Response
		err  error
	)
	if c.finalizer != nil {
		defer func() {
			if resp != nil {
				ctx = context.WithValue(ctx, ContextKeyResponseHeaders, resp.Header)
				ctx = context.WithValue(ctx, ContextKeyResponseSize, resp.ContentLength)
			}
			for _, f := range c.finalizer {
				f(ctx, err)
			}
		}()
	}

	req, err := http.NewRequest(method, tgt.String(), nil)
	if err != nil {
		cancel()
		return nil, err
	}

	if err = c.enc(ctx, req, request); err != nil {
		cancel()
		return nil, err
	}

	for _, f := range c.before {
		ctx = f(ctx, req)
	}

	resp, err = c.client.Do(req.WithContext(ctx))
	if err != nil {
		cancel()
		return nil, err
	}

	// If the caller asked for a buffered stream, we don't cancel the
	// context when the endpoint returns. Instead, we should call the
	// cancel func when closing the response body.
	if c.bufferedStream {
		resp.Body = bodyWithCancel{ReadCloser: resp.Body, cancel: cancel}
	} else {
		defer resp.Body.Close()
		defer cancel()
	}

	for _, f := range c.after {
		ctx = f(ctx, resp)
	}

	response, err := c.dec(ctx, resp)
	if err != nil {
		return nil, err
	}

	return response, nil
}

// bodyWithCancel is a wrapper for an io.ReadCloser with also a
// cancel function which is called when the Close is used
type bodyWithCancel struct {
	io.ReadCloser

	cancel context.CancelFunc
}

func (bwc bodyWithCancel) Close() error {
	bwc.ReadCloser.Close()
	bwc.cancel()
	return nil
}

type ClientFinalizerFunc func(ctx context.Context, err error)
