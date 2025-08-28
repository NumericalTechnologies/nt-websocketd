package ntlog

import (
	"fmt"
	"io"
	"os"
	"strconv"
	"time"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/diode"
)

var (
	pid    int
	sid    int
	Writer io.Writer
	zc     zerolog.ConsoleWriter
	logger zerolog.Logger
)

const (
	LogFormat   string = "LOG_FORMAT"
	Text        string = "text"
	TextNoColor string = "text_nocolor"
	JSON        string = "json"
)

func init() {
	zerolog.TimeFieldFormat = "2006-01-02T15:04:05.999Z"
	zerolog.TimestampFunc = func() time.Time {
		return time.Now().UTC()
	}
	pid = os.Getpid()

	Writer = diode.NewWriter(os.Stdout, 1000, 10*time.Millisecond, func(missed int) {
		fmt.Printf("Logger dropped %d messages", missed)
	})
	noColor := os.Getenv(LogFormat) == TextNoColor
	zc = zerolog.ConsoleWriter{Out: Writer, TimeFormat: zerolog.TimeFieldFormat, NoColor: noColor}
	initLogger()
	logger = logger.With().Str("serviceName", "nt-websocketd listener").Logger()
}

func initLogger() {
	if os.Getenv(LogFormat) == JSON {
		logger = zerolog.New(Writer)
	} else {
		logger = zerolog.New(zc)
	}
	logger = logger.With().Timestamp().Str("PID", strconv.Itoa(pid)).Logger()
}

func SetSid(s int) {
	sid = s
	initLogger()
	logger = logger.With().Str("serviceName", "nt-websocketd session").Str("SID", strconv.Itoa(sid)).Logger()
}

func LogPanicf(format string, args ...interface{}) {
	logger.WithLevel(zerolog.PanicLevel).Msgf(format, args...)
}

func LogPanic(msg string) {
	LogPanicf(msg)
}

func LogFatalf(format string, args ...interface{}) {
	logger.WithLevel(zerolog.FatalLevel).Msgf(format, args...)
}

func LogFatal(msg string, err error) {
	logger.WithLevel(zerolog.FatalLevel).Err(err).Msg(msg)
}

func LogErrorf(format string, args ...interface{}) {
	logger.Error().Msgf(format, args...)
}

func LogError(msg string, err error) {
	logger.Error().Err(err).Msg(msg)
}

func LogWarnf(format string, args ...interface{}) {
	logger.Warn().Msgf(format, args...)
}

func LogWarn(msg string) {
	LogWarnf(msg)
}

func LogInfof(format string, args ...interface{}) {
	logger.Info().Msgf(format, args...)
}

func LogInfo(msg string) {
	LogInfof(msg)
}

func LogDebugf(format string, args ...interface{}) {
	logger.Debug().Msgf(format, args...)
}

func LogDebug(msg string) {
	LogDebugf(msg)
}

func LogTracef(format string, args ...interface{}) {
	logger.Trace().Msgf(format, args...)
}

func LogTrace(msg string) {
	LogTracef(msg)
}

func LogJson(level zerolog.Level, json []byte) {
	logger.WithLevel(level).RawJSON("json", json).Msg("")
}
