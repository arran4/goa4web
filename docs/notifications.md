# Notifications

Goa4Web exposes a WebSocket live-event invalidation endpoint at `/ws/events`.
Clients must include their session cookie when connecting. When user state
changes (such as stored inbox notifications), the server sends a minimal JSON
invalidation signal (`{"kind":"notification","time":...}`), and clients fetch
updated HTML fragments from their `data-live-url` endpoints.
