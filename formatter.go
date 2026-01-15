package logger

// Formatter interfaces turn a log entry into a byte array
type Formatter interface {
	Format(entry *Entry) ([]byte, error)
}
