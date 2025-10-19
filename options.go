package rlog

import "time"

type Option func(l *FileLogRotation)

func WithMainLogFile(name string) Option {
	return func(l *FileLogRotation) {
		l.mainLogFile = name
	}
}

func WithMaxLogBytes(maxBytes int64) Option {
	return func(l *FileLogRotation) {
		l.maxBytes = maxBytes
	}
}

func WithOutputPath(path string) Option {
	return func(l *FileLogRotation) {
		l.outputPath = path
	}
}

func WithMaxLogFiles(count int) Option {
	return func(l *FileLogRotation) {
		l.maxRotationFiles = count
	}
}

func WithTimeLayout(layout string) Option {
	return func(l *FileLogRotation) {
		l.timeLayout = layout
	}
}

func NewFileRotation(opts ...Option) *FileLogRotation {
	base := &FileLogRotation{
		mainLogFile:      "current",
		outputPath:       "logs",
		maxRotationFiles: 10,
		maxBytes:         10 * 1024 * 1024, // 10MB
		timeLayout:       time.ANSIC,
	}
	for _, opt := range opts {
		opt(base)
	}
	f, err := newFileRotation(
		base.mainLogFile,
		base.outputPath,
		base.maxRotationFiles,
		base.maxBytes,
		base.timeLayout,
	)
	if err != nil {
		panic(err)
	}
	return f
}
