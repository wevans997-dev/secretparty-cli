#!/bin/bash
# Fetch invitations for a Secret Party event
# Usage: SP_TOKEN="your-token" ./get_invitations.sh [event_id]
#
# To get your token from browser:
# 1. Open https://www.secretparty.io and login
# 2. Open DevTools (F12) -> Console
# 3. Run: localStorage.getItem("token")
# 4. Copy the token value

EVENT_ID="${1:-yV5MD0V6jL}"
API_BASE="https://api.secretparty.io"

if [ -z "$SP_TOKEN" ]; then
    echo "Error: SP_TOKEN environment variable not set"
    echo ""
    echo "To get your token:"
    echo "  1. Open https://www.secretparty.io and login"
    echo "  2. Open DevTools (F12) -> Console"
    echo "  3. Run: localStorage.getItem(\"token\")"
    echo "  4. Export it: export SP_TOKEN=\"your-token-here\""
    exit 1
fi

echo "Fetching invitations for event: $EVENT_ID"
echo ""

curl -s "${API_BASE}/organize/${EVENT_ID}/invitations/filter" \
    -H "Content-Type: application/json" \
    -H "x-access-token: ${SP_TOKEN}" \
    -d '{"filters":{},"page":1,"limit":100}' | jq .
