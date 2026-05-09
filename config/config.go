package config

import (
	"log"
	"os"

	"go.yaml.in/yaml/v3"
)

type Listener struct {
	Listen      string `yaml:"listen" default:"0.0.0.0"`
	Port        int    `yaml:"port" default:"8081"`
	NameService string `yaml:"nameService" default:"service-name"`
	Env         string `yaml:"env" default:"development"`
}

type SQL struct {
	Enable                   bool   `yaml:"enable" default:"false"`
	Host                     string `yaml:"host" default:"0.0.0.0"`
	Port                     int    `yaml:"port" default:"5432"`
	Username                 string `yaml:"username" default:"postgres"`
	Password                 string `yaml:"password" default:"development"`
	Database                 string `yaml:"database" default:"nvx-transaction"`
	Options                  string `yaml:"options" default:"sslmode=disable"`
	MaxConn                  int    `yaml:"max_conn" default:"20"`
	MinConn                  int    `yaml:"min_conn" default:"10"`
	MaxConnLifetime          int    `yaml:"max_conn_lifetime" default:"60"`
	MaxConnIdleTime          int    `yaml:"max_conn_idle_time" default:"30"`
	HealthCheckPeriodSeconds int    `yaml:"health_check_period_seconds" default:"15"`
	AutoReconnect            bool   `yaml:"auto_reconnect" default:"true"`
	UseMock                  bool   `yaml:"use_mock" default:"false"`
}

type RabbitMQConfig struct {
	Enable              bool   `yaml:"enable" default:"false" desc:"config:rabbitmq:enable"`
	Host                string `yaml:"host" default:"0.0.0.0" desc:"config:rabbitmq:host"`
	Port                int    `yaml:"port" default:"5672" desc:"config:rabbitmq:port"`
	Username            string `yaml:"username" default:"guest"  desc:"config:rabbitmq:username"`
	Password            string `yaml:"password" default:"guest" desc:"config:rabbitmq:password"`
	ReconnectDuration   int    `yaml:"reconnectDuration" default:"5" desc:"config:rabbitmq:reconnectDuration"`
	DedicatedConnection bool   `yaml:"dedicatedConnection" default:"false" desc:"config:rabbitmq:dedicatedConnection"`
	UseMock             bool   `yaml:"useMock" default:"false"  desc:"config:useMock"`
}

type Config struct {
	Listener Listener       `yaml:"listener"`
	SQL      SQL            `yaml:"sql"`
	RabbitMQ RabbitMQConfig `yaml:"rabbitmq"`
}

type AppConfig struct {
	cfg Config
}

func (c *AppConfig) GetConfig() Config {
	return c.cfg
}
func (c *AppConfig) EnvProd() bool {
	return c.GetConfig().Listener.Env == "production"
}

type AppConfigPort interface {
	GetConfig() Config
	EnvProd() bool
}

func NewConfig(filePath string) AppConfigPort {
	var c Config
	data, err := os.ReadFile(filePath)
	if err != nil {
		log.Fatal("failed to read config file: ", err)
	}

	// Unmarshal merges into the existing struct 'c'
	if err := yaml.Unmarshal(data, &c); err != nil {
		log.Fatal("failed to parse config file: ", err)
	}

	log.Println(c)

	return &AppConfig{
		cfg: c,
	}

}
