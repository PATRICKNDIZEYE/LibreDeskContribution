#!/bin/bash

# LibreDesk Widget Webhook Test Script
# Usage: ./test_widget.sh <inbox_id> <webhook_secret>

if [ "$#" -ne 2 ]; then
    echo "Usage: $0 <inbox_id> <webhook_secret>"
    echo ""
    echo "Example:"
    echo "  $0 1 your-webhook-secret-here"
    exit 1
fi

INBOX_ID=$1
WEBHOOK_SECRET=$2
BASE_URL="${BASE_URL:-http://localhost:9000}"

# Test payload
PAYLOAD='{
  "message": "Hello! I need help with my order #12345.",
  "customer": {
    "email": "customer@example.com",
    "first_name": "John",
    "last_name": "Doe",
    "custom_attributes": {
      "company": "Example Corp",
      "plan": "premium"
    }
  },
  "metadata": {
    "source": "widget",
    "page_url": "https://example.com/support"
  }
}'

# Generate HMAC-SHA256 signature
SIGNATURE=$(echo -n "$PAYLOAD" | openssl dgst -sha256 -hmac "$WEBHOOK_SECRET" | sed 's/^.* //')

echo "=========================================="
echo "LibreDesk Widget Webhook Test"
echo "=========================================="
echo "Inbox ID: $INBOX_ID"
echo "Base URL: $BASE_URL"
echo "Webhook Secret: $WEBHOOK_SECRET (first 8 chars: ${WEBHOOK_SECRET:0:8}...)"
echo ""
echo "Payload:"
echo "$PAYLOAD" | jq '.' 2>/dev/null || echo "$PAYLOAD"
echo ""
echo "Signature: sha256=$SIGNATURE"
echo "=========================================="
echo ""
echo "Sending request..."
echo ""

# Send the webhook request
RESPONSE=$(curl -s -w "\nHTTP_CODE:%{http_code}" -X POST "$BASE_URL/api/v1/widget/webhook/$INBOX_ID" \
  -H "Content-Type: application/json" \
  -H "X-Widget-Signature: sha256=$SIGNATURE" \
  -d "$PAYLOAD")

# Extract HTTP code and body
HTTP_CODE=$(echo "$RESPONSE" | grep "HTTP_CODE:" | cut -d: -f2)
BODY=$(echo "$RESPONSE" | sed '/HTTP_CODE:/d')

echo "Response:"
echo "HTTP Status: $HTTP_CODE"
echo "Body:"
echo "$BODY" | jq '.' 2>/dev/null || echo "$BODY"
echo ""

if [ "$HTTP_CODE" = "200" ]; then
    echo "✅ Success! Message received and processed."
    exit 0
else
    echo "❌ Error! HTTP Status: $HTTP_CODE"
    exit 1
fi

