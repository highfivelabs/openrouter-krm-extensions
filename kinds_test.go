// Copyright 2026 High Five Labs
// SPDX-License-Identifier: Apache-2.0

package extensions

import (
	"maps"
	"testing"

	"github.com/highfivelabs/krm-rest-runtime/kindtest"
	"github.com/highfivelabs/krm-rest-runtime/reconciler"
)

// Every kind, against the fake API built from types.yaml: create, update,
// drift repair, delete. It proves the descriptors and the controller agree;
// it does not prove OpenRouter's API behaves as the descriptors say.
func TestEveryKindOnFake(t *testing.T) {
	kindtest.EveryKind(t, Types, Vendor, fakeHooks)
}

// fakeHooks: the fake API keeps what a create sends, where OpenRouter starts
// a registration as active. TestRegistrationSendsTheIDAlone has the real calls.
var fakeHooks = func() map[string][]reconciler.Hook {
	hooks := maps.Clone(Hooks)
	delete(hooks, "ExternalUser")
	return hooks
}()
