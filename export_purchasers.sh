#!/bin/bash
set -e

EVENT_ID="${1:-yV5MD0V6jL}"
API_BASE="https://api.secretparty.io"
OUTPUT_FILE="purchasers_${EVENT_ID}_$(date +%Y%m%d_%H%M%S).csv"

if [ -z "$SP_TOKEN" ]; then
    echo "Error: SP_TOKEN environment variable not set"
    echo "Run: export SP_TOKEN=\"your-token-here\""
    exit 1
fi

echo "Fetching invitations with purchases for event: $EVENT_ID"

page=1
all_purchasers="[]"

while true; do
    response=$(curl -s "${API_BASE}/organize/${EVENT_ID}/invitations/filter" \
        -H "Content-Type: application/json" \
        -H "x-access-token: ${SP_TOKEN}" \
        -d "{\"filters\":{},\"page\":${page},\"limit\":100}")
    
    invitations=$(echo "$response" | jq '.invitations')
    total_pages=$(echo "$response" | jq '.grid.pages')
    
    purchasers=$(echo "$invitations" | jq '[.[] | select(.claimed_ticket_count > 0)]')
    all_purchasers=$(echo "$all_purchasers $purchasers" | jq -s 'add')
    
    echo "Page $page/$total_pages - Found $(echo "$purchasers" | jq 'length') purchasers"
    
    if [ "$page" -ge "$total_pages" ]; then
        break
    fi
    page=$((page + 1))
done

count=$(echo "$all_purchasers" | jq 'length')
echo ""
echo "Total purchasers found: $count"

if [ "$count" -gt 0 ]; then
    echo "first_name,last_name,email,code,tickets,amount,invitation_url" > "$OUTPUT_FILE"
    
    echo "$all_purchasers" | jq -r --arg eid "$EVENT_ID" '.[] | [
        .first_name,
        .last_name,
        .email,
        .code,
        (.claimed_ticket_count | tostring),
        .purchase_amount,
        "https://www.secretparty.io/e/\($eid)/\(.code)"
    ] | @csv' >> "$OUTPUT_FILE"
    
    echo "Exported to: $OUTPUT_FILE"
else
    echo "No purchasers found."
fi
