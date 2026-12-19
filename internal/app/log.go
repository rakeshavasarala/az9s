package app

import (
	"io"
	"log/slog"

	tuicfg "github.com/rakeshavasarala/tui9s/config"
)

func setupLogger(path, level string) (*slog.Logger, io.Closer, error) {
	return tuicfg.SetupLogger(path, level)
}
