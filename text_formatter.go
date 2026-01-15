package logger

import (
	"bytes"
	"fmt"
	"sort"
	"strings"
	"time"
)

const (
	ColorRed    = "\033[31m"
	ColorGreen  = "\033[32m"
	ColorYellow = "\033[33m"
	ColorBlue   = "\033[34m"
	ColorPurple = "\033[35m"
	ColorCyan   = "\033[36m"
	ColorGray   = "\033[37m"
	ColorReset  = "\033[0m"
)

type TextFormatter struct {
	TimestampFormat string
	DisableColors   bool
	LevelColors     map[Level]string
}

func (f *TextFormatter) Format(entry *Entry) ([]byte, error) {
	b := &bytes.Buffer{}

	timestampFormat := f.TimestampFormat
	if timestampFormat == "" {
		timestampFormat = time.RFC3339
	}

	timestamp := entry.Timestamp.Format(timestampFormat)
	levelColor := f.getLevelColor(entry.Level)
	levelText := strings.ToUpper(entry.Level.String())

	if !f.DisableColors {
		fmt.Fprintf(b, "%s[%s]%s %s %s%s%s ", levelColor, levelText, ColorReset, timestamp, levelColor, entry.Message, ColorReset)
	} else {
		fmt.Fprintf(b, "[%s] %s %s ", levelText, timestamp, entry.Message)
	}

	// Sort fields for consistent output
	if len(entry.Fields) > 0 {
		keys := make([]string, 0, len(entry.Fields))
		for k := range entry.Fields {
			keys = append(keys, k)
		}
		sort.Strings(keys)

		for _, k := range keys {
			v := entry.Fields[k]
			if !f.DisableColors {
				fmt.Fprintf(b, "%s%s=%v%s ", ColorPurple, k, v, ColorReset)
			} else {
				fmt.Fprintf(b, "%s=%v ", k, v)
			}
		}
	}

	b.WriteByte('\n')
	return b.Bytes(), nil
}

func (f *TextFormatter) getLevelColor(level Level) string {
	if f.LevelColors != nil {
		if color, ok := f.LevelColors[level]; ok {
			return color
		}
	}

	switch level {
	case DebugLevel:
		return ColorGray
	case InfoLevel:
		return ColorGreen
	case WarnLevel:
		return ColorYellow
	case ErrorLevel:
		return ColorRed
	case FatalLevel:
		return ColorPurple
	default:
		return ColorReset
	}
}
