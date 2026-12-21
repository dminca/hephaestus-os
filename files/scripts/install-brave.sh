#!/usr/bin/env bash
set -euo pipefail

dnf5 install --assumeyes --best --setopt=install_weak_deps=False --enable-repo=brave-browser brave-browser
rpm -q brave-browser
if [[ ! -x /usr/bin/brave-browser || ! -f /usr/share/applications/brave-browser.desktop ]]; then
  printf '%s\n' 'Brave Browser executable or desktop entry is missing.' >&2
  exit 1
fi
