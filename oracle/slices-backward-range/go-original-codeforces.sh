#!/usr/bin/env bash
# Go-only original test runner, not admission or a new native test claim.
set -euo pipefail
[[ $# == 1 ]] || { echo 'usage: go-original-codeforces.sh /pinned/codeforces-go'; exit 2; }
cd "$1"
[[ $(git rev-parse HEAD) == 4985d12868461d0a26dfd61d60a4920e52611a83 ]]
p=leetcode/weekly/429/a
[[ $(git hash-object "$p/a.go") == e263db3e1011aed08758210a40a2a597f0164ba3 ]]
[[ $(git hash-object "$p/a_test.go") == 40da25db14e40d429989303c58a6206f5520c5be ]]
[[ $(git hash-object "$p/a.txt") == 4123dca057496e281b840cbb78bb719852a73658 ]]
# Requires the existing original module dependencies; no testutil stubs.
GOENV=off GOWORK=off GOTOOLCHAIN=local CGO_ENABLED=0 GOPROXY=off \
  go test -mod=readonly -buildvcs=false -count=1 -v "./$p" -run '^Test_a$'
