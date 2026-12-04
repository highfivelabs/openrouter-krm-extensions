// Copyright 2026 High Five Labs
// SPDX-License-Identifier: Apache-2.0

package extensions

import (
	"net/http"

	"github.com/highfivelabs/krm-rest-runtime/rest"
)

// Vendor is how the manager reaches OpenRouter's management API, which
// takes a Management API key as a bearer token.
var Vendor = &rest.Vendor{
	Name:           "openrouter",
	DefaultBaseURL: "https://openrouter.ai/api/v1",
	// AllowedHosts: under the "public" endpoint policy (--endpoints), only
	// these.
	AllowedHosts:   []string{"openrouter.ai"},
	CredentialKeys: []string{"managementKey"},
	Authorize:      func(r *http.Request, c map[string]string) { r.Header.Set("Authorization", "Bearer "+c["managementKey"]) },
}
