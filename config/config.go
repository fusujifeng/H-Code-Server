package config

import (
	"github.com/spf13/viper"
)

type Config struct {
	Server    ServerConfig
	Websocket WebsocketConfig
	Pair      PairConfig
	Buffer    BufferConfig
	DB        DBConfig
}

type ServerConfig struct {
	Port int
}

type WebsocketConfig struct {
	HeartbeatInterval int `mapstructure:"heartbeat_interval"`
	HeartbeatTimeout  int `mapstructure:"heartbeat_timeout"`
}

type PairConfig struct {
	CodeLength    int `mapstructure:"code_length"`
	ExpireSeconds int `mapstructure:"expire_seconds"`
}

type BufferConfig struct {
	MaxSize          int `mapstructure:"max_size"`
	MessageTTLSeconds int `mapstructure:"message_ttl_seconds"`
}

type DBConfig struct {
	Path string
}

func Load() *Config {
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath(".")
	viper.SetDefault("server.port", 8080)
	viper.SetDefault("websocket.heartbeat_interval", 30)
	viper.SetDefault("websocket.heartbeat_timeout", 90)
	viper.SetDefault("pair.code_length", 4)
	viper.SetDefault("pair.expire_seconds", 259200)
	viper.SetDefault("buffer.max_size", 200)
	viper.SetDefault("buffer.message_ttl_seconds", 3600)
	viper.SetDefault("db.path", "./data/hcode.db")
	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			panic(err)
		}
	}
	var cfg Config
	if err := viper.Unmarshal(&cfg); err != nil {
		panic(err)
	}
	return &cfg
}
