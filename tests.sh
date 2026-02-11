#!/bin/bash

API_URL="localhost:8080/events"

echo "Sending first event..."
curl -X POST "$API_URL" \
  -H "Content-Type: application/json" \
  -d '{
    "eventType": "play",
    "timestamp": "2026-02-08T12:34:56Z",
    "viewer": {
        "id": "viewer-456",
        "age": 28,
        "gender": "m"
    },
    "content": {
        "videoId": "video-123",
        "durationSeconds": 2100,
        "category": "reality"
    },
    "device": {
        "type": "desktop",
        "os": "windows",
        "appVersion": "6.1.0"
    }
}' \
  -w "\nHTTP Status: %{http_code}\n\n"

echo "Waiting 5 seconds..."
sleep 5

echo "Sending second event..."
curl -X POST "$API_URL" \
  -H "Content-Type: application/json" \
  -d '{
    "eventType": "play",
    "timestamp": "2026-02-09T12:34:56Z",
    "viewer": {
        "id": "viewer-123",
        "age": 34,
        "gender": "f"
    },
    "content": {
        "videoId": "video-987",
        "durationSeconds": 1800,
        "category": "news"
    },
    "device": {
        "type": "mobile",
        "os": "iOS",
        "appVersion": "5.12.0"
    }
}' \
  -w "\nHTTP Status: %{http_code}\n\n"

sleep 5

echo "Sending third event..."

curl -X POST "$API_URL" \
  -H "Content-Type: application/json" \
  -d '{
    "eblabl": "blabla",
    }
}' \
  -w "\nHTTP Status: %{http_code}\n\n"

echo "Done!"