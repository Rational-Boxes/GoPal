package site

import (
	"context"
	"log/slog"
	"slices"
	"strings"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/logger"
)

// This file is the container wiring of logger.factory (LoggerChannelFactory) with one
// logger, which writes to the site's slog.Logger as the syslog module writes to syslog:
// the message with its placeholders replaced, and the channel.

// buildLoggers is the logger.factory service.
func (s *Site) buildLoggers() {
	s.Loggers = logger.NewChannelFactory(nil)
	s.Loggers.AddLogger(slogLogger{s.cfg.Logger}, 0)
}

// logger is $this->logger($channel) / \Drupal::logger($channel).
func (s *Site) logger(channel string) *logger.Channel { return s.Loggers.Get(channel) }

// logError logs an error on the php channel, as the exception logging subscriber does.
func (s *Site) logError(ctx context.Context, message string, err error) {
	s.logger("php").Log(ctx, logger.Error, message, phparray.Of("error", err.Error()))
}

// slogLogger is a logger service writing to a slog.Logger: the message with its
// placeholders replaced (Syslog::log()), the channel, the severity when slog has no level
// for it, and the context entries that are neither placeholders nor the channel's own.
type slogLogger struct{ out *slog.Logger }

// channelContext are the context keys LoggerChannel::log() adds.
var channelContext = map[string]bool{"channel": true, "link": true, "uid": true, "request_uri": true, "referer": true, "ip": true, "timestamp": true}

// Log is log().
func (l slogLogger) Log(ctx context.Context, level logger.Level, message string, logContext *phparray.Array) {
	placeholders := logger.ParseMessagePlaceholders(&message, logContext)
	if placeholders.Len() > 0 {
		// strtr(): the longest placeholder wins.
		keys := make([]string, 0, placeholders.Len())
		for k := range placeholders.All() {
			keys = append(keys, phparray.ScalarString(k))
		}
		slices.SortStableFunc(keys, func(a, b string) int { return len(b) - len(a) })
		var pairs []string
		for _, k := range keys {
			pairs = append(pairs, k, phparray.ScalarString(placeholders.Value(k)))
		}
		message = strings.NewReplacer(pairs...).Replace(message)
	}
	attrs := []any{"channel", phparray.ScalarString(logContext.Value("channel"))}
	var slogLevel slog.Level
	switch {
	case level <= logger.Error:
		slogLevel = slog.LevelError
	case level == logger.Warning:
		slogLevel = slog.LevelWarn
	case level == logger.Notice:
		slogLevel = slog.LevelInfo
		attrs = append(attrs, "severity", "notice")
	case level == logger.Info:
		slogLevel = slog.LevelInfo
	default:
		slogLevel = slog.LevelDebug
	}
	for k, v := range logContext.All() {
		key := phparray.ScalarString(k)
		if channelContext[key] || placeholders.Has(key) || strings.HasPrefix(key, "@") || strings.HasPrefix(key, "%") || strings.HasPrefix(key, ":") {
			continue
		}
		attrs = append(attrs, key, v)
	}
	l.out.Log(ctx, slogLevel, message, attrs...)
}
