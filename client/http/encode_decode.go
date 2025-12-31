package http

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
)

type EncodeRequestFunc func(context.Context, *http.Request, any) error

func EncodeRawRequest(c context.Context, r *http.Request, request any) error {
	return nil
}

func EncodeJSONRequest(c context.Context, r *http.Request, request any) error {
	r.Header.Set("Content-Type", "application/json; charset=utf-8")
	if header, ok := request.(Header); ok {
		for k := range header.Headers() {
			r.Header.Set(k, header.Headers().Get(k))
		}
	}
	var b bytes.Buffer
	r.Body = io.NopCloser(&b)
	return json.NewEncoder(&b).Encode(request)
}

type CreateRequestFunc func(context.Context, any) (*http.Request, error)

type DecodeResponseFunc func(context.Context, *http.Response) (response any, err error)

func DecodeNilResponse(context.Context, *http.Response) (response any, err error) {
	return nil, nil
}

type Header interface {
	Headers() http.Header
}
