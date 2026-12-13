package storage

import (
	"log/slog"
	"os"
	"sync"
)

// design decission for slog over zerolog to use as much go internal packages as possible
// good useage examples at https://betterstack.com/community/guides/logging/zerolog/
//
// to be able to change the logLevel at run time we need a global logger
// @todo: add event handler to propagate to microservice
var loggerOnce sync.Once
var logger *slog.Logger
var logLevel = new(slog.LevelVar)

// get logger or initialize one for the first time
//
// @implements SR_47@1.1.1
func GetLogger() *slog.Logger {
	loggerOnce.Do(func() {

		// create a global slog-logger to stdout with changeable logLevel
		logLevel.Set(slog.LevelInfo)
		opts := slog.HandlerOptions{
			AddSource: false,    // can't be set dynamically
			Level:     logLevel, // can be set dynamically
		}
		textHandler := slog.NewTextHandler(stdoutNow{}, &opts)
		logger = slog.New(textHandler)
	})

	return logger
}

// set logLevel
func SetLogLevel(newLogLevel slog.Level) {
	logLevel.Set(newLogLevel)
}

// stdoutNow writes to os.Stdout as it is when a line is written, not as it
// was when the logger was made - a test that takes the console over by
// swapping os.Stdout sees the lines then. Since 2026-12-10, when the
// generator's console went through this logger.
type stdoutNow struct{}

func (stdoutNow) Write(p []byte) (int, error) {
	return os.Stdout.Write(p)
}
