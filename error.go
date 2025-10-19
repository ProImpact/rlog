package rlog

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"runtime"
	"time"
)

type ErrorInfo struct {
	Message    string                 `json:"message"`
	Location   string                 `json:"location"`
	Timestamp  time.Time              `json:"timestamp"`
	Metadata   map[string]interface{} `json:"metadata,omitempty"`
	StackTrace []StackFrame           `json:"stack_trace,omitempty"`
	Cause      *ErrorInfo             `json:"cause,omitempty"`
}

type StackFrame struct {
	Function string `json:"function"`
	File     string `json:"file"`
	Line     int    `json:"line"`
}

func (e *ErrorInfo) LogValue() slog.Value {
	if e == nil {
		return slog.Value{}
	}

	attrs := []slog.Attr{
		slog.String("message", e.Message),
		slog.String("location", e.Location),
		slog.Time("timestamp", e.Timestamp),
	}

	if len(e.Metadata) > 0 {
		metadataAttrs := make([]any, 0, len(e.Metadata))
		for k, v := range e.Metadata {
			metadataAttrs = append(metadataAttrs, slog.Any(k, v))
		}
		attrs = append(attrs, slog.Group("metadata", metadataAttrs...))
	}

	if len(e.StackTrace) > 0 {
		stackGroups := make([]any, len(e.StackTrace))
		for i, frame := range e.StackTrace {
			stackGroups[i] = slog.Group("",
				slog.String("function", frame.Function),
				slog.String("file", frame.File),
				slog.Int("line", frame.Line),
			)
		}
		attrs = append(attrs, slog.Any("stack_trace", stackGroups))
	}

	if e.Cause != nil {
		attrs = append(attrs, slog.Any("cause", e.Cause))
	}

	return slog.GroupValue(attrs...)
}

func NewErr(message string) *ErrorInfo {
	_, file, line, ok := runtime.Caller(1)
	if !ok {
		panic("error trayiing to get the function info")
	}
	return &ErrorInfo{
		Message:   message,
		Location:  fmt.Sprintf("%s:%d", file, line),
		Timestamp: time.Now(),
		Metadata:  make(map[string]interface{}),
	}
}

func Wrap(err error, message string) *ErrorInfo {
	errorInfo := NewErr(message)

	if existingErrorInfo, ok := err.(*ErrorInfo); ok {
		errorInfo.Cause = existingErrorInfo
	} else {
		_, file, line, ok := runtime.Caller(1)
		if !ok {
			panic("error trayiing to get the function info")
		}

		errorInfo.Cause = &ErrorInfo{
			Message:   err.Error(),
			Location:  fmt.Sprintf("%s:%d", file, line),
			Timestamp: time.Now(),
		}
	}

	return errorInfo
}

func (e *ErrorInfo) WithMetadata(key string, value interface{}) *ErrorInfo {
	if e.Metadata == nil {
		e.Metadata = make(map[string]interface{})
	}
	e.Metadata[key] = value
	return e
}

func (e *ErrorInfo) Error() string {
	return e.Message
}

func (e *ErrorInfo) ToJSON() string {
	jsonBytes, err := json.Marshal(e)
	if err != nil {
		return fmt.Sprintf(`{"error": "Failed to marshal error: %s"}`, err.Error())
	}
	return string(jsonBytes)
}

func (e *ErrorInfo) String() string {
	return e.ToJSON()
}

func (e *ErrorInfo) Unwrap() error {
	if e.Cause != nil {
		return e.Cause
	}
	return nil
}

func FromError(err error) *ErrorInfo {
	if err == nil {
		return nil
	}

	if errorInfo, ok := err.(*ErrorInfo); ok {
		return errorInfo
	}

	return NewErr(err.Error())
}

func WithMetadata(err error, key string, value interface{}) *ErrorInfo {
	errorInfo := FromError(err)
	return errorInfo.WithMetadata(key, value)
}
