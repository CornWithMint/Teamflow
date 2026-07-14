package main

import (
	"Teamflow/internal/config"
	"log"
	"log/slog"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	config := config.NewConfig()

	logging := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		AddSource: true,
		Level:     slog.LevelInfo,
	}))
	slog.SetDefault(logging)

	r := gin.Default()

	slog.Info("Server started")
	err = r.Run(config.Server.TestServerHost + config.Server.ServerPort)
	if err == nil {
		slog.Info("Server started")
	} else {
		slog.Error("Server hasn`t started")
	}

}
