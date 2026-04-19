package main

import (
	"fmt"
	"github.com/AlexeyChudov/url-shortener/internal/config"
	sl "github.com/AlexeyChudov/url-shortener/internal/lib/logger/slog"
	storage "github.com/AlexeyChudov/url-shortener/internal/storage/sqlite"
	_ "github.com/mattn/go-sqlite3"
	"log/slog"
	"os"
)

const (
	envLocal = "local"
	envDev   = "dev"
	envProd  = "prod"
)

func main() {
	config := config.MustLoad()
	fmt.Println(config)

	log := setupLogger(config.Env)

	//добавить параметр переменный ко всем логам
	//log.With(slog.String("env", config.Env))
	log.Info("staring service ", slog.String("env", config.Env))
	log.Debug("debug message")

	storage, err := storage.New(config.Storagepath)
	if err != nil {
		log.Error("error creating storage", sl.Err(err))
		os.Exit(1)
	}
	_ = storage
}

func setupLogger(env string) *slog.Logger {
	var log *slog.Logger
	switch env {
	case envLocal:
		log = slog.New(
			slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}))
	case envDev:
		log = slog.New(
			slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}))
	case envProd:
		log = slog.New(
			slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	}
	return log
}
