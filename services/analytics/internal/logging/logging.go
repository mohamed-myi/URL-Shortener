package logging

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/rs/zerolog"
)

// New creates a structured JSON logger for the named service. When filePath
// is non-empty, output is teed to both stdout and the file. The returned
// closer should be deferred to flush the file handle.
func New(serviceName, level, filePath string) (zerolog.Logger, func() error, error) {
	zerolog.TimeFieldFormat = zerolog.TimeFormatUnixMs

	var writer io.Writer = os.Stdout
	closeFn := func() error { return nil }

	if filePath != "" {
		if err := os.MkdirAll(filepath.Dir(filePath), 0o755); err != nil {
			fmt.Fprintf(os.Stderr, "warning: unable to create log directory for %q: %v; continuing with stdout logging\n", filePath, err)
		} else {
			file, err := os.OpenFile(filePath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
			if err != nil {
				fmt.Fprintf(os.Stderr, "warning: unable to open log file %q: %v; continuing with stdout logging\n", filePath, err)
			} else {
				writer = io.MultiWriter(os.Stdout, file)
				closeFn = file.Close
			}
		}
	}

	logLevel := parseLevel(level)
	logger := zerolog.New(writer).Level(logLevel).With().Timestamp().Str("service", serviceName).Logger()
	return logger, closeFn, nil
}

func parseLevel(value string) zerolog.Level {
	switch strings.ToLower(value) {
	case "debug":
		return zerolog.DebugLevel
	case "warn":
		return zerolog.WarnLevel
	case "error":
		return zerolog.ErrorLevel
	default:
		return zerolog.InfoLevel
	}
}
