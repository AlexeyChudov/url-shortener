package save

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/AlexeyChudov/url-shortener/internal/lib/api/response"
	sl "github.com/AlexeyChudov/url-shortener/internal/lib/logger/slog"
	"github.com/AlexeyChudov/url-shortener/internal/lib/random"
	"github.com/AlexeyChudov/url-shortener/internal/storage"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/render"
	"github.com/go-playground/validator"
)

const aliasLength = 6

type URLSaver interface {
	SaveURL(urlToSave string, alias string) (int64, error)
}

type Request struct {
	// required - поле обязательно должно быть, url - проверяется корректность url
	URL string `json:"url" validate:"required,url"`
	//omitempty пустой параметр будет отcутствовать в json
	Alias string `json:"alias,omitempty"`
}

type Response struct {
	response.Response
	Alias string `json:"alias,omitempty"`
}

func New(log *slog.Logger, saver URLSaver) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		const op = "handlers.save.new"

		log = log.With(
			slog.String("op", op),
			slog.String("request_id", middleware.GetReqID(r.Context())),
		)

		var req Request
		err := render.DecodeJSON(r.Body, &req)
		if err != nil {
			log.Error("failed to decode request: %v", sl.Err(err))
			w.WriteHeader(http.StatusBadRequest)
			render.JSON(w, r, response.ResponseError("failed to decode request"))
			return
		}
		log.Info("request body decoded", slog.Any("request", req))

		if err := validator.New().Struct(req); err != nil {

			validationErr := err.(validator.ValidationErrors)

			log.Error("Invalid request: %v ", sl.Err)
			w.WriteHeader(http.StatusBadRequest)

			render.JSON(w, r, response.ValidateError(validationErr))
			return
		}

		alias := req.Alias
		if alias == "" {
			alias = random.NewRandomString(aliasLength)
		}

		id, err := saver.SaveURL(req.URL, alias)
		if err != nil {
			if errors.Is(err, storage.ErrURLExists) {
				log.Info("Url already exists: %v\n", slog.String("url", req.URL))

				render.JSON(w, r, response.ResponseError("url already exists"))
				return
			}
			w.WriteHeader(http.StatusInternalServerError)
			log.Info("failed to save url: %v\n", sl.Err(err))
			render.JSON(w, r, response.ResponseError("failed to save url"))
			return
		}
		log.Info(fmt.Sprintf("url %s with id %d saved with alias %s\n", req.URL, id, alias))

		render.JSON(w, r, Response{
			Response: response.ResponseOK(),
			Alias:    alias,
		})

	}
}
