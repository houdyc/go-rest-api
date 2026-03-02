package logger

import (
	"fmt"
	"log"
	"strings"
	"time"
)

type Logger struct{}

type Field string

func New() *Logger {
	return &Logger{}
}

func (l *Logger) Info(msg string, fields ...Field) {
	log.Printf("[%s] INFO %s%s", 
		time.Now().Format("2006-01-02 15:04:05"), 
		msg, 
		fieldsString(fields))
}

func (l *Logger) Error(msg string, fields ...Field) {
	log.Printf("[%s] ERROR %s%s", 
		time.Now().Format("2006-01-02 15:04:05"), 
		msg, 
		fieldsString(fields))
}

func (l *Logger) Fatal(msg string, fields ...Field) {
	log.Fatalf("[%s] FATAL %s%s", 
		time.Now().Format("2006-01-02 15:04:05"), 
		msg, 
		fieldsString(fields))
}

func (l *Logger) Field(key string, value any) Field {
	return Field(fmt.Sprintf("%s=%v", key, value))
}

func fieldsString(fields []Field) string {
	if len(fields) == 0 {
		return ""
	}
	
	var sb strings.Builder
	for _, f := range fields {
		sb.WriteString(" ")
		sb.WriteString(string(f))
	}
	return sb.String()
}
