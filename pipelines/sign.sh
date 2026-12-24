#!/bin/sh
set -eu
sig=$(printf '%s' "$MIABI_VERSION|$MIABI_COMMIT|$MIABI_RUN_NUMBER|$TESTS" | openssl dgst -sha256 -hmac "$SIGNING_KEY" | sed 's/.* //')
printf '{"Version":"%s","Commit":"%s","Run":"%s","Tests":"%s","Signature":"%s"}\n' "$MIABI_VERSION" "$MIABI_COMMIT" "$MIABI_RUN_NUMBER" "$TESTS" "$sig"
