#!/bin/sh
set -eu
root=$(cd "$(dirname "$0")/.." && pwd)
data=${XDG_DATA_HOME:-$HOME/.local/share}
entry=$data/applications/LocalOps.desktop
icons=$data/icons/hicolor

if [ "${1:-}" = remove ]; then
  rm -f "$entry" "$icons"/16x16/apps/localops.png "$icons"/24x24/apps/localops.png "$icons"/32x32/apps/localops.png "$icons"/scalable/apps/localops.svg
  echo "LocalOps is gone from your app menu."
  exit
fi
if [ ! -x "$root/localops-app" ]; then
  echo "Build localops-app first. documentation/DEVELOPMENT.md has the steps." >&2
  exit 1
fi

for size in 16 24 32; do
  mkdir -p "$icons/${size}x$size/apps"
  cp "$root/packaging/icon/$size.png" "$icons/${size}x$size/apps/localops.png"
done
mkdir -p "$icons/scalable/apps" "$data/applications"
cp "$root/packaging/icon/localops.svg" "$icons/scalable/apps/localops.svg"
touch "$icons"
while IFS= read -r line; do
  case $line in
    Exec=*) printf 'Exec="%s/localops-app"\n' "$root" ;;
    *) printf '%s\n' "$line" ;;
  esac
done < "$root/packaging/linux/LocalOps.desktop" > "$entry"
echo "LocalOps is in your app menu."
