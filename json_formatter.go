package logger

import (
	"encoding/json"
	"time"
)

type JSONFormatter struct {
	TimestampFormat string
}

func (f *JSONFormatter) Format(entry *Entry) ([]byte, error) {
	data := make(map[string]interface{})

	timestampFormat := f.TimestampFormat
	if timestampFormat == "" {
		timestampFormat = time.RFC3339
	}

	data["level"] = entry.Level.String()
	data["time"] = entry.Timestamp.Format(timestampFormat)
	data["message"] = entry.Message

	for k, v := range entry.Fields {
		data[k] = v
	}

	return json.Marshal(data)
}
