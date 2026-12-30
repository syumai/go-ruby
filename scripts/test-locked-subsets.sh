#!/bin/sh
# Fail before fetching any gem or running its build script.
set -eu
gruby="$PWD/bin/gruby"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
cd "$tmp"
export GRUBY_OFFLINE=1 GRUBY_GEM_CACHE="$tmp/cache"
reject() {
  if "$gruby" ext build -lock Gemfile.lock -o forbidden.grubyext "$1" >result 2>&1; then
    echo "unexpected success for $1" >&2
    exit 1
  fi
  grep -F "$2" result
  test ! -e forbidden.grubyext
}
printf 'GEM\n  specs:\n    prism (2.3.0)\n' >Gemfile.lock
reject nio4r 'expected one locked version of nio4r'
reject unknown 'unknown native SDK gem'
printf '    prism (2.3.1)\n' >>Gemfile.lock
reject prism 'expected one locked version of prism'
printf '    openssl (4.0.0)\n' >>Gemfile.lock
reject openssl 'requires 4.1.0, lockfile has 4.0.0'
printf '\nCHECKSUMS\n  nio4r (2.8.1) sha256=%064d\n' 0 >checksum
printf 'GEM\n  specs:\n    nio4r (2.8.1)\n' >Gemfile.lock
cat checksum >>Gemfile.lock
reject nio4r 'unexpected source checksum for nio4r'
