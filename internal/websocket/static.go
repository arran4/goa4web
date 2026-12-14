package websocket

import (
	"github.com/arran4/goa4web/core/templates"
	"github.com/arran4/goa4web/handlers"
)

// LiveEventsJS serves the JavaScript used for WebSocket live-event updates.
var LiveEventsJS = handlers.StaticAssetHandler("live-events.js", "application/javascript", templates.GetLiveEventsJSData)
