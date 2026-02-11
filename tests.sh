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
    "eblabl": "blabla"
}' \
  -w "\nHTTP Status: %{http_code}\n\n"

sleep 5

echo "Sending fourth event (minimal payload)..."
curl -X POST "$API_URL" \
  -H "Content-Type: application/json" \
  -d '{
    "eventType": "pause",
    "timestamp": "2026-02-10T09:00:00Z",
    "viewer": { "id": "viewer-999" }
}' \
  -w "\nHTTP Status: %{http_code}\n\n"

sleep 5

echo "Sending fifth event (large payload)..."
curl -X POST "$API_URL" \
  -H "Content-Type: application/json" \
  -d '{
    "eventType": "play",
    "timestamp": "2026-02-10T10:15:30Z",
    "viewer": {
        "id": "viewer-777",
        "age": 41,
        "gender": "m",
        "region": "EU",
        "preferences": {
            "languages": ["en", "no", "de"],
            "favoriteCategories": ["documentary", "science", "history"],
            "notificationsEnabled": true
        }
    },
    "content": {
        "videoId": "video-555",
        "durationSeconds": 5400,
        "category": "documentary",
        "tags": ["nature", "wildlife", "ocean"],
        "producer": {
            "name": "Nature Studio",
            "country": "UK",
            "releaseYear": 2024
        }
    },
    "device": {
        "type": "smart_tv",
        "os": "tizen",
        "appVersion": "7.0.2",
        "network": {
            "connectionType": "wifi",
            "bandwidthMbps": 85
        }
    },
    "playback": {
        "positionSeconds": 120,
        "quality": "4k",
        "subtitlesEnabled": true
    }
}' \
  -w "\nHTTP Status: %{http_code}\n\n"

sleep 5

echo "Sending sixth event (medium payload with arrays)..."
curl -X POST "$API_URL" \
  -H "Content-Type: application/json" \
  -d '{
    "eventType": "seek",
    "timestamp": "2026-02-10T11:22:10Z",
    "viewer": {
        "id": "viewer-321",
        "age": 22
    },
    "content": {
        "videoId": "video-222",
        "category": "gaming"
    },
    "device": {
        "type": "tablet",
        "os": "android"
    },
    "seek": {
        "fromSeconds": 45,
        "toSeconds": 600,
        "reasons": ["skip_intro", "resume"]
    }
}' \
  -w "\nHTTP Status: %{http_code}\n\n"

echo "Done!"
