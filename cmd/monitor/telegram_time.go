package main

import "time"

// Telegram is a presentation boundary. Keep event storage, queue scheduling
// and retry calculations in Unix seconds. Use UTC+8 independent of host TZ
// and without requiring the router/server to install a timezone database.
var telegramDisplayZone = time.FixedZone("UTC+8", 8*60*60)

func telegramEventTime(unix int64) string {
 return time.Unix(unix,0).In(telegramDisplayZone).Format("2006-01-02 15:04:05")
}
