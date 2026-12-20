#!/bin/sh
set -eu

root=$(CDPATH= cd -- "$(dirname "$0")/../.." && pwd)
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT HUP INT TERM

mkdir -p "$tmp/input" "$tmp/first" "$tmp/second"
for target in linux_amd64 linux_arm64 darwin_amd64 darwin_arm64; do
  printf 'binary-%s\n' "$target" >"$tmp/input/expensor_$target"
  chmod 0755 "$tmp/input/expensor_$target"
done
for arch in amd64 arm64; do
  printf 'binary-windows_%s\n' "$arch" >"$tmp/input/expensor_windows_$arch.exe"
done

package() {
  output=$1
  go run "$root/scripts/release/archive.go" \
    -input "$tmp/input" \
    -output "$output" \
    -version v1.2.3 \
    -config "$root/deploy/config.toml.example" \
    -license "$root/LICENSE" \
    -notice "$root/NOTICE"
}

package "$tmp/first"
package "$tmp/second"

for target in linux_amd64 linux_arm64 darwin_amd64 darwin_arm64; do
  archive="expensor_v1.2.3_${target}.tar.gz"
  test -f "$tmp/first/$archive"
  cmp "$tmp/first/$archive" "$tmp/second/$archive"

  tar -tzf "$tmp/first/$archive" | LC_ALL=C sort >"$tmp/archive-files"
  printf '%s\n' LICENSE NOTICE config.toml.example expensor >"$tmp/expected-files"
  diff -u "$tmp/expected-files" "$tmp/archive-files"

  mkdir "$tmp/extract"
  tar -xzf "$tmp/first/$archive" -C "$tmp/extract"
  cmp "$tmp/input/expensor_$target" "$tmp/extract/expensor"
  test -x "$tmp/extract/expensor"
  rm -rf "$tmp/extract"
done

for arch in amd64 arm64; do
  archive="expensor_v1.2.3_windows_$arch.zip"
  cmp "$tmp/first/$archive" "$tmp/second/$archive"
  unzip -Z1 "$tmp/first/$archive" | LC_ALL=C sort >"$tmp/archive-files"
  printf '%s\n' LICENSE NOTICE config.toml.example expensor.exe >"$tmp/expected-files"
  diff -u "$tmp/expected-files" "$tmp/archive-files"
  unzip -p "$tmp/first/$archive" expensor.exe >"$tmp/extracted.exe"
  cmp "$tmp/input/expensor_windows_$arch.exe" "$tmp/extracted.exe"
done

manifest="$tmp/first/expensor_v1.2.3_checksums.txt"
test -f "$manifest"
test "$(wc -l <"$manifest" | tr -d ' ')" -eq 6
(cd "$tmp/first" && shasum -a 256 -c "$(basename "$manifest")")
cmp "$manifest" "$tmp/second/$(basename "$manifest")"

formula="$tmp/expensor.rb"
"$root/scripts/release/homebrew.sh" v1.2.3 "$manifest" >"$formula"
for arch in amd64 arm64; do
  archive="expensor_v1.2.3_darwin_$arch.tar.gz"
  sha=$(awk -v archive="$archive" '$2 == archive { print $1 }' "$manifest")
  grep -Fq "url \"https://github.com/ArionMiles/expensor/releases/download/v1.2.3/$archive\"" "$formula"
  grep -Fq "sha256 \"$sha\"" "$formula"
done

cat "$manifest" "$manifest" >"$tmp/duplicate-checksums.txt"
if "$root/scripts/release/homebrew.sh" v1.2.3 "$tmp/duplicate-checksums.txt" >/dev/null; then
  echo "Homebrew formula accepted duplicate checksums" >&2
  exit 1
fi
