#!/usr/bin/env bash
# Copyright 2026 High Five Labs
# SPDX-License-Identifier: Apache-2.0
# Download the vendor's OpenAPI specs at the commits vendor.yaml pins.
set -euo pipefail
cd "$(dirname "$0")"
mkdir -p specs
[ -s specs/openrouter.yaml ] || curl -fsSL -o specs/openrouter.yaml "https://raw.githubusercontent.com/OpenRouterTeam/typescript-sdk/0df29f48811b0b5b8bf1dd528aec0fc2bf0035fc/.speakeasy/in.openapi.yaml"
