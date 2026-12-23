// Copyright 2026 High Five Labs
// SPDX-License-Identifier: Apache-2.0

package extensions

import (
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/highfivelabs/krm-rest-runtime/descriptor"
	"github.com/highfivelabs/krm-rest-runtime/rest"
)

// OpenRouter takes nothing but the ID when it registers a user.
func TestRegistrationSendsTheIDAlone(t *testing.T) {
	f, err := descriptor.Parse(Types)
	if err != nil {
		t.Fatal(err)
	}
	i := slices.IndexFunc(f.Kinds, func(k descriptor.Kind) bool { return k.Kind == "ExternalUser" })
	for _, c := range []struct {
		active bool
		want   []string
	}{
		{true, []string{`POST /external-users {"user":"a/b"}`}},
		{false, []string{`POST /external-users {"user":"a/b"}`, `PATCH /external-users/a%2Fb {"is_active":false}`}},
	} {
		var got []string
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			body, _ := io.ReadAll(r.Body)
			got = append(got, r.Method+" "+r.URL.EscapedPath()+" "+string(body))
			_, _ = io.WriteString(w, `{"data":{"user":"a/b","is_active":true}}`)
		}))
		api := rest.New(Vendor, srv.URL, map[string]string{"managementKey": "k"})
		spec := map[string]any{"user": "a/b", "is_active": c.active}
		if err := Hooks["ExternalUser"][0](t.Context(), api, &f.Kinds[i], map[string]string{"user": "a/b"}, spec); err != nil {
			t.Fatal(err)
		}
		if _, err := api.Do(t.Context(), http.MethodPost, "/external-users", spec); err != nil {
			t.Fatal(err)
		}
		srv.Close()
		for i := range got {
			got[i] = strings.TrimSpace(got[i])
		}
		if !slices.Equal(got, c.want) {
			t.Errorf("active %v: sent %q, want %q", c.active, got, c.want)
		}
	}
}
