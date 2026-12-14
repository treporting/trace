package routers

import (
	model "github.com/treporting/trace/storage"
)

// AccessLogHandler records something worth knowing about a request.
//
//	It used to sit in events.go, where it appended the message to a list held
//	in memory and handed it to the server-sent-events stream that
//	/api/v1/events/listen served. The list could be read back through
//	GET /api/v1/events; no viewer in this repository ever asked. Both were an
//	attempt at an event logger written before prometheus and opentelemetry
//	were on the table, and they were removed on 2026-08-26 together with
//	POST /api/v1/events.
//
//	The name and the signature stay so that the call sites do not have to
//	change, but the destination is now the logger the service configures. The
//	messages are visible for the first time.
//
//	Through the service's one logger since 2026-12-10 - slog, see
//	model.GetLogger, whose level the flags set. It went through logrus
//	until then, past that level: an access line at INFO stood in the log of a
//	service started at WARN.
//
// @implements SR_67@1.2.1
func AccessLogHandler(level, source, message string) {

	entry := model.GetLogger().With("source", source)

	switch level {
	case "error":
		entry.Error(message)
	case "warning":
		entry.Warn(message)
	default:
		entry.Info(message)
	}
}
