

## 1) Health
- Method: GET
- Path: `/health`
- Auth: no
- Request: none
- Response (200):
```json
{
  "status": "ok",
  "service": "user-service",
  "version": "1.0.0"
}
```
- Example:
```bash
curl http://localhost:7202/health
```

---

## 2) Search users
- Method: GET
- Path: `/api/users/search`
- Auth: no
- Query params:
  - `q` (string) — search text (username/full_name/email)
  - `type` (string) — one of `buyer|seller|agent|developer|admin`
  - `page` (int, default 1)
  - `limit` (int, default 20, max 100)
- Response (200): pagination structure
```json
{
  "data": [ /* array of UserResponse objects */ ],
  "total": 123,
  "page": 1,
  "limit": 20,
  "total_pages": 7
}
```
- Example:
```bash
curl "http://localhost:7202/api/users/search?q=nirmal&page=1&limit=10"
```

---

## 3) Get user by username (public)
- Method: GET
- Path: `/api/users/:username`
- Auth: no
- Response (200):
```json
{
  "success": true,
  "data": {
    "id": "b6f4e873-bb61-49b2-8df8-a163ddfa685e",
    "username": "nirmal@example.com",
    "full_name": "Nirmal S",
    "avatar_url": "https://...",
    "user_type": "buyer",
    "is_verified_agent": false,
    "company_name": "",
    "created_at": "2025-11-18T14:05:17Z",
    "profile": { /* UserProfile object */ }
  }
}
```
- Example:
```bash
curl http://localhost:7202/api/users/nirmal@example.com
```

---

## 4) Get statistics
- Method: GET
- Path: `/api/users/stats`
- Auth: no (may be restricted later)
- Response (200):
```json
{
  "success": true,
  "data": {
    "total_buyers": 100,
    "total_sellers": 20,
    "total_agents": 10,
    "total_developers": 2,
    "total_users": 132
  }
}
```

---

# Protected routes (require `Authorization: Bearer <token>`)

> Note: the service expects a standard `Authorization: Bearer <JWT>` header for protected endpoints. The server-side middleware will parse the token and extract user claims; client applications only need to send the `Authorization` header.


## Models referenced in responses

### UserResponse (returned by several endpoints)
```json
{
  "id": "uuid",
  "username": "user@example.com",
  "email": "user@example.com",
  "full_name": "Full Name",
  "avatar_url": "https://...",
  "phone_number": "+94123456789",
  "user_type": "buyer",
  "is_verified": false,
  "is_phone_verified": false,
  "license_number": "",
  "company_name": "",
  "is_verified_agent": false,
  "created_at": "2025-11-18T14:05:17Z",
  "last_login_at": "2025-11-18T14:10:00Z",
  "settings": { /* UserSettings */ },
  "profile": { /* UserProfile */ }
}
```

### UserSettings
```json
{
  "user_id": "uuid",
  "email_notifications": true,
  "push_notifications": true,
  "sms_notifications": false,
  "new_listing_alerts": true,
  "price_drop_alerts": true,
  "saved_search_alerts": true,
  "profile_visibility": "public",
  "show_email": false,
  "show_phone": false,
  "show_listings": true,
  "theme": "system",
  "language": "en",
  "timezone": "UTC",
  "currency": "USD",
  "created_at": "2025-11-18T14:05:17Z",
  "updated_at": "2025-11-18T14:05:17Z"
}
```

### UserProfile
```json
{
  "user_id": "uuid",
  "bio": "Short bio...",
  "date_of_birth": "1990-01-01T00:00:00Z",
  "gender": "male",
  "address": "123 Street",
  "city": "Colombo",
  "state": "Western",
  "country": "Sri Lanka",
  "zip_code": "10000",
  "latitude": 6.9271,
  "longitude": 79.8612,
  "years_of_experience": 5,
  "specializations": "residential",
  "website": "https://agent.example.com",
  "social_links": {"facebook":"..."},
  "business_hours": {},
  "total_listings": 0,
  "total_sales": 0,
  "total_views": 0,
  "rating": 0,
  "review_count": 0,
  "created_at": "2025-11-18T14:05:17Z",
  "updated_at": "2025-11-18T14:05:17Z"
}
```

---

## 5) Validate
- Method: POST
- Path: `/api/user/validate`
- Auth: yes (`Authorization: Bearer <token>` required)
- Request:
  - Header: `Authorization: Bearer <JWT_TOKEN>` (standard Bearer token)
  - Body: arbitrary JSON
- Response (200):
```json
{
  "body": "{\"test\":\"value\"}",
  "headers": { /* request headers map */ },
  "user": { "id":"uuid", "username":"...", "email":"..." }
}
```
- Error (401): missing/invalid Authorization header or invalid token
- Error (500): user creation failure
- Example curl:
```bash
curl -X POST http://localhost:7202/api/user/validate \
  -H 'Content-Type: application/json' \
  -H 'Authorization: Bearer <JWT_TOKEN>' \
  -d '{"test":"value"}'
```

---

## 6) Get current user
- Method: GET
- Path: `/api/user/me`
- Auth: yes
- Response (200):
```json
{
  "success": true,
  "data": { /* full UserResponse object */ }
}
```
-- Example:
```bash
curl -H 'Authorization: Bearer <JWT_TOKEN>' http://localhost:7202/api/user/me
```

---

## 7) Update current user
- Method: PUT
- Path: `/api/user/me`
- Auth: yes
- Request body (UpdateUserRequest) — all optional:
```json
{
  "full_name": "Nirmal S",
  "phone_number": "+94123456789",
  "avatar_url": "https://..."
}
```
- Response (200): updated `UserResponse` in `data`

---

## 8) Get profile
- Method: GET
- Path: `/api/user/profile`
- Auth: yes
- Response (200):
```json
{
  "success": true,
  "data": { /* UserProfile object */ }
}
```

## 9) Update profile
- Method: PUT
- Path: `/api/user/profile`
- Auth: yes
- Request body (UpdateProfileRequest) — all optional; `date_of_birth` = `YYYY-MM-DD` string:
```json
{
  "bio":"Experienced agent",
  "date_of_birth":"1985-08-20",
  "gender":"male",
  "website":"https://agent.example.com",
  "years_of_experience":8
}
```
- Response (200): updated profile object

---

## 10) Get settings
- Method: GET
- Path: `/api/user/settings`
- Auth: yes
- Response (200):
```json
{
  "success": true,
  "data": { /* UserSettings object */ }
}
```

## 11) Update settings
- Method: PUT
- Path: `/api/user/settings`
- Auth: yes
- Request body (UpdateSettingsRequest) — optional fields:
```json
{
  "email_notifications": true,
  "push_notifications": true,
  "profile_visibility": "public",
  "theme": "system",
  "language": "en",
  "currency": "USD"
}
```
- Response (200): updated settings object

---

## 12) Saved searches
- GET `/api/user/saved-searches` — returns list (supports `page`/`limit` query)
- POST `/api/user/saved-searches` — CreateSavedSearchRequest:
```json
{
  "name": "My Search",
  "search_query": { "beds": 2, "max_price": 500000 }
}
```
- Response (201): created SavedSearch object
- PUT `/api/user/saved-searches/:id` — body: `{ "name": "...", "is_active": true }`
- DELETE `/api/user/saved-searches/:id` — deletes saved search

SavedSearch example (response):
```json
{
  "id": "uuid",
  "user_id": "uuid",
  "name": "Apartments Colombo",
  "search_query": "{\"beds\":2,\"max_price\":500000}",
  "is_active": true,
  "created_at": "2025-11-18T14:05:17Z",
  "updated_at": "2025-11-18T14:05:17Z"
}
```

> Note: `search_query` is stored as JSONB. The server currently returns it as a JSON string — client should parse it on receipt.

---

## 13) Activities
- GET `/api/user/activities` — supports `page` and `limit`
- Response: pagination of `UserActivity` objects

UserActivity example:
```json
{
  "id":"uuid",
  "user_id":"uuid",
  "activity_type":"profile_view",
  "ip_address":"127.0.0.1",
  "user_agent":"Mozilla/5.0 ...",
  "metadata": "{}",
  "created_at":"2025-11-18T14:10:00Z"
}
```

---

## Errors
- `400 Bad Request` — payload validation errors, returns `{ "error": "..." }`
-- `401 Unauthorized` — missing/invalid `Authorization` header or invalid token
- `404 Not Found` — resource not found
- `500 Internal Server Error` — DB or server errors

---

## Client integration tips
- Send a standard `Authorization: Bearer <JWT_TOKEN>` header for protected endpoints. For local testing you can use a placeholder token like `<JWT_TOKEN>`.
- For saved searches, send `search_query` as a JSON object; server stores it as JSONB.
- For updates, send only fields you want to change (all update DTO fields are optional).
- Confirm `CORS_ORIGIN` env var matches your frontend origin (defaults to `https://realestate.nirmalsavinda.online`).

---

If you want, I can convert this into an OpenAPI 3.0 YAML/JSON file or generate TypeScript fetch wrappers for these endpoints.
