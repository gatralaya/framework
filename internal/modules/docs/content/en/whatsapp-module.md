---
title: WhatsApp module
description: WhatsApp device pairing, OTP delivery, simple bot, and authenticated send API.
section: Features
order: 3
---

## Overview

`whatsapp` is a built-in module in `internal/modules/whatsapp/` that provides
WhatsApp device pairing, OTP delivery, a simple command bot, and an
authenticated send API.

- Pairing page: `/app` uses `/api/whatsapp/*`.
- Send API: `POST /{username}/api/whatsapp/send` (also available without the
  username prefix for session clients).
- Registration: `framework.RegisterModuleNamed("whatsapp", Register)`, followed
  by a blank import in `internal/framework/builtins/modules.go`.

## Send API authentication

The send endpoint requires a valid user JWT. The JWT can be sent through the
session cookie or the `Authorization: Bearer <token>` header. The user identity
comes from the JWT, so one user cannot send as another user.

The user must also own a WhatsApp device that is paired and connected. If no
device is ready, the request fails with a not-ready status.

## Supported message formats

The `type` field selects the message format. Required and optional fields:

- `to` (required): recipient phone number.
- `type` (required): `text`, `image`, `video`, `audio`, `document`, `sticker`,
  `location`, `contact`, or `reaction`.
- `text`: text body or caption.
- `media_url`: media source for media formats.
- `file_name`, `mime_type`: media metadata.
- `location`: object with `latitude` and `longitude`, plus optional `name` and
  `address`.
- `contact`: object with `display_name`, `phone`, and/or `vcard`.
- `reply_to`: quoted message ID, used for reactions.

## Request example

```json
{
  "to": "08123456789",
  "type": "text",
  "text": "Hello from the API"
}
```

Success response:

```json
{
  "message_id": "...",
  "status": "sent",
  "to": "628123456789",
  "type": "text"
}
```

## Token API

The user token can be obtained from application settings on the WhatsApp tab:

- `GET /api/whatsapp/token` or `GET /{username}/api/whatsapp/token` returns
  `{ "token": "...", "user_id": "..." }`.
- `POST /api/auth/token/regenerate` creates a new token, invalidates the old
  one, updates the session cookie, and returns `{ "token": "..." }`.

The old token becomes invalid after regenerate. In the UI, "Copy token" copies
the token and "Regenerate token" creates a new one.

## Bulk sending (blast)

The WhatsApp settings UI supports several recipients at once. Separate phone
numbers with commas. Recipients are validated before sending. Sending is serial
through the device queue (not parallel), so the per-device delay and hourly
limits still apply. The UI shows progress such as `0/10 pending`,
`1/10 sent`, up to `10/10 sent`.

## Files and media

Besides a media URL, the UI supports uploading a file from the device. The file
is converted to a data URL and sent as `media_url`. The endpoint also accepts
`media_url` as a data URL. Available formats: text, image, video, and document.

## Error statuses

- `401 Unauthorized`: missing, invalid, or expired JWT.
- `400 Bad Request`: invalid recipient or payload.
- `429 Too Many Requests`: send rate limit reached.
- `503 Service Unavailable`: WhatsApp device is not paired or not connected.
- `500 Internal Server Error`: send failure.

## Audit and rate limits

Every outbound API send is recorded in the `message_log` table with user,
device, recipient, format, and result. Sending follows the per-device delay and
hourly limits already used by WhatsApp.

## Related

- [Modules](modules) — module structure, registration, and conventions.
- [Workspaces module](workspaces-module) — collaborative data boundary.
