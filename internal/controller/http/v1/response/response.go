package response

import (
	"time"

	"github.com/labstack/echo/v4"
)

type Response struct {
	Data     any              `json:"data"`
	Metadata ResponseMetadata `json:"metadata"`
}
type ResponseMetadata struct {
	ResponseTime int64  `json:"response_time"`
	Err          string `json:"error,omitempty"`
	Msg          string `json:"msg,omitempty"`
}

func NewErrorResponse(ctx echo.Context, statusCode int, err error, msg ...string) error {
	var iMsg string
	if len(msg) > 0 {
		iMsg = msg[0]
	}

	var errStr string

	if err != nil {
		errStr = err.Error()
	}
	return ctx.JSON(statusCode, Response{
		Data: nil,
		Metadata: ResponseMetadata{
			ResponseTime: time.Now().UTC().Unix(),
			Err:          errStr,
			Msg:          iMsg,
		},
	})
}

func NewSuccessResponse(ctx echo.Context, data any, statusCode int) error {
	return ctx.JSON(statusCode, Response{
		Data: data,
		Metadata: ResponseMetadata{
			ResponseTime: time.Now().UTC().Unix(),
		},
	})
}
