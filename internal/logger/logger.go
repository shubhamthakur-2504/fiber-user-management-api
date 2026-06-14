package logger

import (
    "go.uber.org/zap"
    "go.uber.org/zap/zapcore"
)

// New creates a sugared zap logger configured for production-style output.
func New() (*zap.SugaredLogger, error) {
    cfg := zap.NewProductionConfig()
    cfg.Encoding = "json"
    cfg.EncoderConfig.TimeKey = "ts"
    cfg.EncoderConfig.MessageKey = "msg"
    cfg.EncoderConfig.LevelKey = "level"
    cfg.EncoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
    cfg.EncoderConfig.EncodeLevel = zapcore.LowercaseLevelEncoder
    cfg.DisableStacktrace = true

    l, err := cfg.Build(zap.AddCaller(), zap.AddStacktrace(zapcore.FatalLevel))
    if err != nil {
        return nil, err
    }
    return l.Sugar(), nil
}
