// Copyright 2026 High Five Labs
// SPDX-License-Identifier: Apache-2.0

package extensions

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// A Connection holds a Management API key or an ordinary API key.
func TestEitherKeySignsIn(t *testing.T) {
	for _, key := range []string{"managementKey", "apiKey"} {
		if missing := Vendor.MissingKeys(map[string][]byte{key: []byte("k")}); missing != "" {
			t.Errorf("%s alone: missing %s", key, missing)
		}
		r := httptest.NewRequest(http.MethodGet, "/", nil)
		Vendor.Authorize(r, map[string]string{key: "k"})
		if got := r.Header.Get("Authorization"); got != "Bearer k" {
			t.Errorf("%s: Authorization %q", key, got)
		}
	}
	if Vendor.MissingKeys(nil) == "" {
		t.Error("no key: nothing missing")
	}
}
