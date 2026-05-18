package save

import (
	"log/slog"
	"net/http"
	"testing"
)

type URLSave interface {
	SaveURL(urlToSave string, alias string) (int64, error)
}

type Request struct {
	URL string `json:"url" validate:"required,url"`
	//omitempty пустой параметр будет отcутствовать в json
	Alias string `json:"alias,omitempty"`
}

type Response struct {
	Status string `json:"status"`
	Error  string `json:"error,omitempty"`
	Alias  string `json:"alias,omitempty"`
}
