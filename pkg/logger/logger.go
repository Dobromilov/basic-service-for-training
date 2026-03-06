package logger

import (
	"log"
	"os"
)

type Logger struct {
	*log.Logger
	level string
}

func New(level string) *Logger {
	return &Logger{
		Logger: log.New(os.Stdout, "", log.LstdFlags|log.Lshortfile),
		level:  level,
	}
}

func (l *Logger) Info(v ...interface{}) {
	l.Println("[INFO]", v)
}

func (l *Logger) Error(v ...interface{}) {
	l.Println("[ERROR]", v)
}

func (l *Logger) Debug(v ...interface{}) {
	if l.level == "debug" {
		l.Println("[DEBUG]", v)
	}
}
