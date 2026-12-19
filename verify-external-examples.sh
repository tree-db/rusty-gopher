#!/usr/bin/env bash
# Historical public entry. New verifiers live under scripts/verify.
exec bash "$(dirname -- "$0")/scripts/verify/verify-external-examples.sh" "$@"
