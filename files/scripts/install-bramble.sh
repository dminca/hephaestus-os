#!/usr/bin/env bash
set -euo pipefail

dnf5 install --assumeyes --setopt=install_weak_deps=False --enable-repo=bramble bramble
rpm -q bramble
if [[ ! -x /usr/bin/bramble-desktop || ! -f /usr/share/applications/Bramble.desktop ]]; then
  printf '%s\n' 'Bramble Desktop executable or desktop entry is missing.' >&2
  exit 1
fi
