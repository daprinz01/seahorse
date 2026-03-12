package logger

import (
	"io"
	"os"

	log "github.com/sirupsen/logrus"
	"gopkg.in/natefinch/lumberjack.v2"
	"persianblack.com/seahorse/config"
)

// New -.
func New(cfg config.Log) {

	// Configure Logging
	log.SetFormatter(&log.JSONFormatter{
		FieldMap: log.FieldMap{
			log.FieldKeyTime: "@timestamp",
			log.FieldKeyMsg:  "message",
			log.FieldKeyFunc: "function",
		},
	})
	fields := log.Fields{"event.dataset": "swiftbon.seahorse.service", "microservice": "swiftbon.seahorse.service", "function": "Logger.New", "application": "Infra"}
	log.WithFields(fields)
	log.SetLevel(log.InfoLevel)

	logFileLocation := cfg.LogFileLocation
	if logFileLocation != "" {
		lumberjackLogger := &lumberjack.Logger{
			Filename:   logFileLocation,
			MaxSize:    50, // megabytes
			MaxBackups: 3,
			MaxAge:     28,   //days
			Compress:   true, // disabled by default
		}
		multiWriter := io.MultiWriter(os.Stderr, lumberjackLogger)
		log.SetOutput(multiWriter)
	} else {
		log.Fatal("Log file location not found in environment variables")
		log.SetOutput(os.Stdout)
	}
	log.WithFields(fields).Info("Successfully initialized logs...")
}
