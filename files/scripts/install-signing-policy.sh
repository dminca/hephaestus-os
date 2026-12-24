#!/usr/bin/env bash
set -euo pipefail

source_policy="${1:-/usr/share/containers/policy.json}"
destination_policy="${2:-/etc/containers/policy.json}"

jq -e --arg image "${IMAGE_REGISTRY}/${IMAGE_NAME}" '
  .default[0].type == "reject" and
  .transports.docker[""][0].type == "reject" and
  .transports.docker[$image] == null
' "$source_policy" >/dev/null

install -Dm644 "$source_policy" "$destination_policy"
