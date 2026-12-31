#!/usr/bin/env bash
# Copyright 2026 High Five Labs
# SPDX-License-Identifier: Apache-2.0
# Download the vendor's OpenAPI specs at the commits vendor.yaml pins.
set -euo pipefail
cd "$(dirname "$0")"
mkdir -p specs
[ -s specs/openrouter.yaml ] || curl -fsSL -o specs/openrouter.yaml "https://raw.githubusercontent.com/OpenRouterTeam/typescript-sdk/edf40f0d7f298a0cc8799a7bb69ec3b52efe31a2/.speakeasy/in.openapi.yaml"
