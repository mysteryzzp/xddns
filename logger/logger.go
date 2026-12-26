package logger

import "log"

var debug bool

// SetDebug enables or disables debug logging.
func SetDebug(v bool) {
	debug = v
}

// Debugf writes a debug log line only when --debug is enabled.
func Debugf(format string, args ...any) {
	if debug {
		log.Printf(format, args...)
	}
}
