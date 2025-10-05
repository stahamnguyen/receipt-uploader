#!/bin/bash

# Example script to list all receipts for a user

API_URL="http://localhost:8080"
API_KEY="${1:-test-api-key-user1}"

echo "Fetching receipts for user..."

curl -s "$API_URL/api/receipts" \
    -H "Authorization: Bearer $API_KEY" \
    | jq '.'
