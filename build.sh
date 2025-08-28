#! /usr/bin/env bash
set -euo pipefail

# ---- Build both architectures ----
GOOS=darwin GOARCH=amd64 go build -o fetch_repos_amd64 src/fetch_repos/fetch_repos.go
GOOS=darwin GOARCH=arm64 go build -o fetch_repos_arm64 src/fetch_repos/fetch_repos.go
lipo -create -output fetch_repos fetch_repos_amd64 fetch_repos_arm64

GOOS=darwin GOARCH=amd64 go build -o script_filter_amd64 src/script_filter/script_filter.go
GOOS=darwin GOARCH=arm64 go build -o script_filter_arm64 src/script_filter/script_filter.go
lipo -create -output script_filter script_filter_amd64 script_filter_arm64

# Clean up the per-arch binaries
rm -f fetch_repos_amd64 fetch_repos_arm64 script_filter_amd64 script_filter_arm64

# ---- Find Developer ID Application certificate (40-char uppercase hex) ----
CERT_ID="$(security find-identity -v \
  | grep 'Developer ID Application' \
  | grep -Eo '[A-F0-9]{40}' \
  | head -n 1 || true)"

if [[ -z "${CERT_ID}" ]]; then
  echo "Error: Could not find a 'Developer ID Application' identity (40-char uppercase hex) via 'security find-identity -v'."
  echo "Make sure your Developer ID cert is installed in your keychain."
  exit 1
fi

echo "Using Developer ID Application certificate: ${CERT_ID}"

# ---- Codesign the universal binaries ----
codesign -s "${CERT_ID}" -o runtime -v ./script_filter
codesign -s "${CERT_ID}" -o runtime -v ./fetch_repos

# ---- Zip the signed binaries (overwrite if they exist) ----
rm -f ./script_filter.zip ./fetch_repos.zip
zip -9 -q ./script_filter.zip ./script_filter
zip -9 -q ./fetch_repos.zip ./fetch_repos

xcrun notarytool submit --keychain-profile "notarytool" ./script_filter.zip --wait
xcrun notarytool submit --keychain-profile "notarytool" ./fetch_repos.zip --wait

rm ./script_filter.zip
rm ./fetch_repos.zip

echo "Done: built, signed, and zipped script_filter and fetch_repos."