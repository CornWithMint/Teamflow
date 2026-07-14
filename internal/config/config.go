package config

import "os"

type Config struct {
	Server     Server
	DB         DB
	Jwt_secret string
	Log_level  string
}

type Server struct {
	ServerHost     string
	TestServerHost string
	ServerPort     string
	TestServerPort string
}

type DB struct {
	Host     string
	TestHost string
	Port     string
	TestPort string
}

func NewConfig() *Config {
	return &Config{
		Server: Server{
			ServerHost:     Getenv("SERVER_HOST", "0.0.0.0"),
			TestServerHost: Getenv("TEST_SERVER_HOST", "localhost:"),
			ServerPort:     Getenv("SERVER_PORT", "8080"),
			TestServerPort: Getenv("TEST_SERVER_PORT", "8080"),
		},
		DB: DB{
			Host:     Getenv("DB_HOST", "localhost:"),
			TestHost: Getenv("TEST_DB_HOST", "localhost:"),
			Port:     Getenv("DB_PORT", "5253"),
			TestPort: Getenv("TEST_DB_PORT", "5253"),
		},

		Jwt_secret: Getenv("JWT_SECRET", "change-me-in-production"),
		Log_level:  Getenv("LOG_LEVEL", "debug"),
	}
}

func Getenv(key, defaultval string) string {
	if val, ok := os.LookupEnv(key); ok {
		return val
	}
	return defaultval
}
