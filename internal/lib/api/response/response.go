package response

import (
	"fmt"
	"strings"

	"github.com/go-playground/validator"
)

// пакет, обобщающий статусы для всех обработчиков
type Response struct {
	Status string `json:"status"`
	Error  string `json:"error,omitempty"`
}

// TODO: maybe move to config
const (
	aliasLength = 5
)

const (
	StatusOK    = "OK"
	StatusERROR = "ERROR"
)

func ResponseOK() Response {
	return Response{
		Status: StatusOK,
	}
}

func ResponseError(errMsg string) Response {
	return Response{
		Status: StatusERROR,
		Error:  errMsg,
	}
}

func ValidateError(errs validator.ValidationErrors) Response {
	var errMsgs []string
	for _, err := range errs {
		switch err.ActualTag() {
		case "required":
			errMsgs = append(errMsgs, fmt.Sprintf("field  %s is required\n", err.Field()))
		case "url":
			errMsgs = append(errMsgs, fmt.Sprintf("field  %s is not valid url\n", err.Field()))
		default:
			errMsgs = append(errMsgs, fmt.Sprintf("field  %s is invalid\n", err.Field()))
		}
	}
	return Response{
		Status: StatusERROR,
		Error:  strings.Join(errMsgs, ", "),
	}
}
