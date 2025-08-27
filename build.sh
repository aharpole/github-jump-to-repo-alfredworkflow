#! /usr/bin/env bash

GOOS=darwin GOARCH=amd64 go build -o fetch_repos_amd64 src/fetch_repos/fetch_repos.go
GOOS=darwin GOARCH=arm64 go build -o fetch_repos_arm64 src/fetch_repos/fetch_repos.go
lipo -create -output fetch_repos fetch_repos_amd64 fetch_repos_arm64
GOOS=darwin GOARCH=amd64 go build -o script_filter_amd64 src/script_filter/script_filter.go
GOOS=darwin GOARCH=arm64 go build -o script_filter_arm64 src/script_filter/script_filter.go
lipo -create -output script_filter script_filter_amd64 script_filter_arm64
rm fetch_repos_amd64 fetch_repos_arm64 script_filter_amd64 script_filter_arm64