curl -s -m 1400 -X POST http://127.0.0.1:17310/api/v1/run -H "Authorization: Bearer $KDEPS_API_AUTH_TOKEN" -H "Content-Type: application/json" -d '{"task": "Review the changes since main"}'
