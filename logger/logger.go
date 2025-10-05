package logger

import (
	"log"
	"os"
)

var L MyLogger

type MyLogger struct {
	info *log.Logger
	warn *log.Logger
	err  *log.Logger
}

func CreateLogger() {
	infoLog := log.New(os.Stdout, "INFO: ", log.Ldate|log.Ltime|log.Lshortfile)
	warningLog := log.New(os.Stdout, "WARNING: ", log.Ldate|log.Ltime|log.Lshortfile)
	errorLog := log.New(os.Stderr, "ERROR: ", log.Ldate|log.Ltime|log.Lshortfile)

	L = MyLogger{
		info: infoLog,
		warn: warningLog,
		err:  errorLog,
	}
}

func Info(msg string) {
	L.info.Println(msg)
}

func Infof(format string, args ...any) {
	L.info.Printf(format, args...)
}

func Warn(msg string) {
	L.warn.Println(msg)
}

func Warnf(format string, args ...any) {
	L.warn.Printf(format, args...)
}

func Err(msg string) {
	L.err.Fatal(msg)
}

func Errf(format string, args ...any) {
	L.err.Fatalf(format, args...)
}
