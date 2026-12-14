#!/bin/sh
set -eu

version=${1:?usage: homebrew.sh VERSION CHECKSUM_MANIFEST}
manifest=${2:?usage: homebrew.sh VERSION CHECKSUM_MANIFEST}
if ! printf '%s\n' "$version" | grep -Eq '^v[0-9]+\.[0-9]+\.[0-9]+(\+[0-9A-Za-z]+(\.[0-9A-Za-z]+)*)?$'; then
  echo "a stable release version is required" >&2
  exit 1
fi

checksum() {
  awk -v archive="$1" '
    $2 == archive {
      count++
      hash = $1
    }
    END {
      if (count != 1 || length(hash) != 64 || hash ~ /[^0-9a-f]/) exit 1
      print hash
    }
  ' "$manifest" || { echo "invalid or missing checksum for $1" >&2; return 1; }
}

arm_archive="expensor_${version}_darwin_arm64.tar.gz"
intel_archive="expensor_${version}_darwin_amd64.tar.gz"
arm_sha=$(checksum "$arm_archive")
intel_sha=$(checksum "$intel_archive")
release_url="https://github.com/ArionMiles/expensor/releases/download/$version"

cat <<FORMULA
class Expensor < Formula
  desc "Email-driven personal finance tracker"
  homepage "https://github.com/ArionMiles/expensor"
  version "${version#v}"
  license "AGPL-3.0-only"

  depends_on :macos

  on_arm do
    url "$release_url/$arm_archive"
    sha256 "$arm_sha"
  end

  on_intel do
    url "$release_url/$intel_archive"
    sha256 "$intel_sha"
  end

  def install
    bin.install "expensor"
    pkgshare.install "LICENSE", "NOTICE", "config.toml.example"
  end

  test do
    with_env(XDG_CONFIG_HOME: testpath.to_s) do
      system bin/"expensor", "init"
      assert_predicate testpath/"expensor/secret.key", :file?
    end
  end
end
FORMULA
