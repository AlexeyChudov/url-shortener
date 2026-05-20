package main

import (
	"fmt"
	"log/slog"
	"net/http"
	"os"

	"github.com/AlexeyChudov/url-shortener/internal/config"
	"github.com/AlexeyChudov/url-shortener/internal/http-server/handlers/url/save"
	mwLogger "github.com/AlexeyChudov/url-shortener/internal/http-server/middleware/logger"
	sl "github.com/AlexeyChudov/url-shortener/internal/lib/logger/slog"
	storage "github.com/AlexeyChudov/url-shortener/internal/storage/sqlite"
	chi "github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	_ "github.com/mattn/go-sqlite3"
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
	router := chi.NewRouter()
	//чтоб иметь id запроса на случай, если нужно выяснить от какого запроса что сломалось
	router.Use(middleware.RequestID)
	router.Use(middleware.Logger)
	router.Use(mwLogger.New(log))
	//чтобы при панике в обработке запроса не падало все приложение
	router.Use(middleware.Recoverer)
	//для более удобной работы с url в хендлерах, привязка к chi
	router.Use(middleware.URLFormat)

	router.Post("/url", save.New(log, storage))

	log.Info("Server started on ", slog.String("address", config.Address))

	server := &http.Server{
		Addr:         config.Address,
		Handler:      router,
		ReadTimeout:  config.Timeout,
		WriteTimeout: config.Timeout,
		IdleTimeout:  config.IdleTimeout,
	}
	if err = server.ListenAndServe(); err != nil {
		log.Error("failed to start server", sl.Err(err))
	}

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
