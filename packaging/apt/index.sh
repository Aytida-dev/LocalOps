#!/bin/sh
set -eu
here=$(cd "$(dirname "$0")" && pwd)
cd "$1"
home=$(mktemp -d)
trap 'gpgconf --homedir "$home" --kill all; rm -rf "$home"' EXIT
printf '%s\n' "$APT_KEY" | gpg --homedir "$home" --batch --quiet --import
apt-ftparchive packages . > Packages
apt-ftparchive -o APT::FTPArchive::Release::Origin=LocalOps -o APT::FTPArchive::Release::Label=LocalOps -o APT::FTPArchive::Release::Suite=stable -o APT::FTPArchive::Release::Architectures=amd64 release . > "$home/Release"
gpg --homedir "$home" --batch --yes --clearsign --output InRelease "$home/Release"
cp "$here/localops.asc" .
gpg --homedir "$home" --batch --dearmor < localops.asc > "$home/public.gpg"
gpgv --keyring "$home/public.gpg" InRelease
