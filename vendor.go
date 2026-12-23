// Copyright 2026 High Five Labs
// SPDX-License-Identifier: Apache-2.0

package extensions

import (
	"cmp"
	"net/http"

	"github.com/highfivelabs/krm-rest-runtime/rest"
)

// Vendor is how the manager reaches OpenRouter's API, which takes a key as a
// bearer token: the management API a Management API key (managementKey), and a
// workspace's files an ordinary API key of it (apiKey). A Connection holds one
// of the two.
var Vendor = &rest.Vendor{
	Name:           "openrouter",
	DefaultBaseURL: "https://openrouter.ai/api/v1",
	// AllowedHosts: under the "public" endpoint policy (--endpoints), only
	// these.
	AllowedHosts:      []string{"openrouter.ai"},
	CredentialKeys:    []string{"managementKey"},
	AltCredentialKeys: [][]string{{"apiKey"}},
	Authorize: func(r *http.Request, c map[string]string) {
		r.Header.Set("Authorization", "Bearer "+cmp.Or(c["managementKey"], c["apiKey"]))
	},
}
