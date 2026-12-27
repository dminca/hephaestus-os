#!/usr/bin/env bash
set -euo pipefail

root="${1:-}"
image="${IMAGE_REGISTRY}/${IMAGE_NAME}"
key_name="${IMAGE_NAME//\//_}.pub"
key_path="/usr/share/pki/containers/${key_name}"
policy="${root}/usr/share/containers/policy.json"
source_key="${root}/etc/pki/containers/${key_name}"
registry_config="${root}/usr/share/containers/registries.d/${IMAGE_REGISTRY##*/}-${IMAGE_NAME//\//_}.yaml"

openssl pkey -pubin -in "$source_key" -noout >/dev/null
jq -e --arg image "$image" '
  .default[0].type == "reject" and
  .transports.docker[""][0].type == "reject" and
  ([.transports.docker | keys[] |
    select(startswith($image + ":") or startswith($image + "@"))] | length == 0)
' "$policy" >/dev/null || { echo "Secureblue signing policy is missing or unsafe" >&2; exit 1; }

temporary=$(mktemp "${policy}.XXXXXX")
trap 'rm -f "$temporary"' EXIT
jq --arg image "$image" --arg key_path "$key_path" '
  .transports.docker[$image] = [{
    "type": "sigstoreSigned",
    "keyPath": $key_path,
    "signedIdentity": {"type": "matchRepository"}
  }]
' "$policy" > "$temporary"
install -d "$(dirname "${root}${key_path}")" "$(dirname "$registry_config")"
install -m 0644 "$source_key" "${root}${key_path}"
printf 'docker:\n  %s:\n    use-sigstore-attachments: true\n' "$image" > "$registry_config"
chmod 0644 "$temporary" "$registry_config"
mv -f "$temporary" "$policy"
