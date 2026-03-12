package config

import (
	"fmt"
	"os"

	"github.com/ilyakaznacheev/cleanenv"
)

type (
	// Config -.
	Config struct {
		App    `yaml:"app"`
		HTTP   `yaml:"http"`
		Log    `yaml:"logger"`
		PG     `yaml:"postgres"`
		Twilio `yaml:"twilio"`
		Smtp   `yaml:"smtp"`
		Auth   `yaml:"auth"`
		GRPC   `yaml:"grpc"`
		Worker `yaml:"worker"`
	}

	// App -.
	App struct {
		Name    string `env-required:"true" yaml:"name"    env:"APP_NAME"`
		Version string `env-required:"true" yaml:"version" env:"APP_VERSION"`
	}

	// HTTP -.
	HTTP struct {
		Port string `env-required:"true" yaml:"port" env:"HTTP_PORT"`
	}

	// Log -.
	Log struct {
		Level           string `env-required:"true" yaml:"log_level"   env:"LOG_LEVEL"`
		LogFileLocation string `env-required:"true" yaml:"log_file_location" env:"LOG_FILE_LOCATION"`
	}

	// PG -.
	PG struct {
		PoolMax int    `env-required:"true" yaml:"pool_max" env:"PG_POOL_MAX"`
		URL     string `env-required:"false"                env:"PG_URL"`
	}

	GRPC struct {
		Port           int `env-required:"true" yaml:"grpc_server_port" env:"GRPC_SERVER_PORT"`
		DefaultTimeout int `env-required:"true" yaml:"grpc_default_timeout" env:"GRPC_DEFAULT_TIMEOUT"`
	}

	Twilio struct {
		SID        string `env-required:"true" yaml:"sid" env:"TWILIO_SID"`
		Auth_Token string `env-required:"true" yaml:"auth_token" env:"TWILIO_AUTH_TOKEN"`
		Endpoint   string `env-required:"true" yaml:"endpoint" env:"TWILIO_ENDPOINT"`
		Number     string `env-required:"true" yaml:"number" env:"TWILIO_NUMBER"`
	}
	Smtp struct {
		Host           string `env-required:"true" yaml:"host" env:"SMTP_HOST"`
		Port           string `env-required:"true" yaml:"port" env:"SMTP_PORT"`
		User           string `env-required:"true" yaml:"user" env:"SMTP_USER"`
		Password       string `env-required:"true" yaml:"password" env:"SMTP_PASSWORD"`
		AttachmentPath string `env-required:"true" yaml:"attachment_path" env:"ATTACHMENT_PATH"`
	}
	Auth struct {
		ClientId string `env-required:"true" yaml:"client_id" env:"CLIENT_ID"`
	}
	Worker struct {
		JobCount         int `env-required:"false" yaml:"job_count" env:"JOB_COUNT"`
		WorkerCount      int `env-required:"false" yaml:"worker_count" env:"WORKER_COUNT"`
		RetryEventsAfter int `env-required:"false" yaml:"retry_events_after" env:"RETRY_EVENT_AFTER"`
	}
)

// NewConfig returns app config.
func NewConfig() (*Config, error) {
	cfg := &Config{}

	err := cleanenv.ReadConfig(os.Getenv("CONFIG_FILE_LOCATION"), cfg)
	if err != nil {
		return nil, fmt.Errorf("config error: %w", err)
	}

	err = cleanenv.ReadEnv(cfg)
	if err != nil {
		return nil, err
	}

	return cfg, nil
}
