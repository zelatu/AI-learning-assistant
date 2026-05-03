package response

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type Envelope[T any] struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
	Data T      `json:"data"`
}

func OK[T any](ctx *gin.Context, data T) {
	ctx.JSON(http.StatusOK, Envelope[T]{
		Code: 0,
		Msg:  "ok",
		Data: data,
	})
}

func Error(ctx *gin.Context, httpStatus int, code int, msg string) {
	ctx.JSON(httpStatus, Envelope[any]{
		Code: code,
		Msg:  msg,
		Data: nil,
	})
}
