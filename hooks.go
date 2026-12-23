// Copyright 2026 High Five Labs
// SPDX-License-Identifier: Apache-2.0

package extensions

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/highfivelabs/krm-rest-runtime/descriptor"
	"github.com/highfivelabs/krm-rest-runtime/reconciler"
	"github.com/highfivelabs/krm-rest-runtime/rest"
)

// Hooks are for what a descriptor can't say about a kind.
var Hooks = map[string][]reconciler.Hook{
	"ExternalUser": {registration},
}

// registration: OpenRouter registers an external user by the ID alone, and
// always active. An is_active of false is set right after.
func registration(_ context.Context, api *rest.Client, k *descriptor.Kind, params map[string]string, body map[string]any) error {
	client := *api.HTTP
	next := client.Transport
	if next == nil {
		next = http.DefaultTransport
	}
	inactive := body["is_active"] == false
	client.Transport = roundTrip(func(req *http.Request) (*http.Response, error) {
		if req.Method != http.MethodPost {
			return next.RoundTrip(req)
		}
		id, err := json.Marshal(map[string]string{"user": params["user"]})
		if err != nil {
			return nil, err
		}
		if req.Body != nil {
			_ = req.Body.Close()
		}
		req = req.Clone(req.Context())
		req.Body = io.NopCloser(bytes.NewReader(id))
		req.GetBody = func() (io.ReadCloser, error) { return io.NopCloser(bytes.NewReader(id)), nil }
		req.ContentLength = int64(len(id))
		req.Header.Del("Content-Length")
		resp, err := next.RoundTrip(req)
		if err != nil || !inactive || resp.StatusCode < 200 || resp.StatusCode > 299 {
			return resp, err
		}
		path, err := rest.Expand(k.Update.Path, params)
		if err == nil {
			_, err = api.Do(req.Context(), k.Update.Method, path, map[string]any{"is_active": false})
		}
		if err != nil {
			_ = resp.Body.Close()
			return nil, fmt.Errorf("registered, but still active: %w", err)
		}
		return resp, nil
	})
	api.HTTP = &client
	return nil
}

type roundTrip func(*http.Request) (*http.Response, error)

func (f roundTrip) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }
