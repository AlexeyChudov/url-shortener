package response

// пакет, обобщающий статусы для всех обработчиков
type Response struct {
	Status string `json:"status"`
	Error  string `json:"error,omitempty"`
}

const (
	StatusOK    = "OK"
	StatusERROR = "ERROR"
)

func ResponseOK() Response {
	return Response{
		Status: StatusOK,
	}
}

func ResponseError() Response {
	return Response{
		Status: StatusERROR,
	}
}
