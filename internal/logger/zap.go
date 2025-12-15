package logger

import (
	"go.uber.org/zap"
)

var (
	log *zap.Logger
)

func Init() (*zap.Logger, error) {
	cfg := zap.NewProductionConfig()
	cfg.Level = zap.NewAtomicLevelAt(zap.InfoLevel)
	l, err := cfg.Build()
	if err != nil {
		return nil, err
	}
	log = l
	return log, nil
}

func Logger() *zap.Logger {
	if log == nil {
		log, _ = zap.NewProduction()
	}
	return log
}

func Close() error {
	if log != nil {
		return log.Sync()
	}
	return nil
}
