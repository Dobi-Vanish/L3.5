package logger

import (
	"context"
	"fmt"

	wbflog "github.com/wb-go/wbf/logger"
)

type Logger = wbflog.Logger

var log wbflog.Logger

func Init(level, appName, env string) error {
	lvl, err := parseLevel(level)
	if err != nil {
		return err
	}
	opts := []wbflog.Option{wbflog.WithLevel(lvl)}
	logger, err := wbflog.InitLogger(wbflog.SlogEngine, appName, env, opts...)
	if err != nil {
		return err
	}
	log = logger
	return nil
}

func parseLevel(level string) (wbflog.Level, error) {
	switch level {
	case "debug":
		return wbflog.DebugLevel, nil
	case "info":
		return wbflog.InfoLevel, nil
	case "warn":
		return wbflog.WarnLevel, nil
	case "error":
		return wbflog.ErrorLevel, nil
	default:
		return wbflog.InfoLevel, fmt.Errorf("unknown log level: %s", level)
	}
}

func Ctx(ctx context.Context) wbflog.Logger { return log.Ctx(ctx) }
