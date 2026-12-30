#!/bin/sh
set -eu
here=$(cd "$(dirname "$0")" && pwd)
version=${1#v}
sum=$(awk -v file="localops_${version}_amd64.deb" '$2 == file { print $1 }' "$2")
test -n "$sum"
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
if [ -n "${AUR_KEY:-}" ]; then
  (umask 077; printf '%s\n' "$AUR_KEY" > "$work/key")
  export GIT_SSH_COMMAND="ssh -i $work/key -o IdentitiesOnly=yes -o StrictHostKeyChecking=yes -o UserKnownHostsFile=$here/known_hosts"
fi
git -c init.defaultBranch=master clone -q "${AUR_REPO:-ssh://aur@aur.archlinux.org/localops-bin.git}" "$work/aur"
sed -e "s/^pkgver=.*/pkgver=$version/" -e "s/^sha256sums=.*/sha256sums=($sum)/" "$here/PKGBUILD" > "$work/aur/PKGBUILD"
docker run --rm -v "$work/aur/PKGBUILD:/src/PKGBUILD:ro" archlinux:latest sh -c '
  install -d -o nobody /tmp/build && cp /src/PKGBUILD /tmp/build/ && cd /tmp/build &&
  setpriv --reuid nobody --clear-groups env HOME=/tmp/build sh -c "makepkg --verifysource --nodeps >&2 && makepkg --printsrcinfo"
' > "$work/aur/.SRCINFO"
cd "$work/aur"
git add PKGBUILD .SRCINFO
if git diff --cached --quiet; then
  echo "The AUR already has $version"
  exit 0
fi
git -c user.name=Aytida-dev -c user.email=Aytida-dev@users.noreply.github.com commit -q -m "Update to $version"
git push -q origin HEAD:master
echo "The AUR now has $version"
