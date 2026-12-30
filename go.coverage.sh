#!/usr/bin/env bash

set -e

# Coverage instruments the full generated layer surface via -coverpkg=./...;
# serialize package builds/tests so hosted runners stay within memory limits.
go test -p=1 -v -coverpkg=./... -coverprofile=profile_all.out ./...

# Filter most generated code.
# Reduces size from 864M to 29M.
grep -v -P 'tl_.+_gen\.go' profile_all.out > profile.out
rm profile_all.out
