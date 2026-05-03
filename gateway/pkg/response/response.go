package response

type Envelope[T any] struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
	Data T      `json:"data"`
}

func OK[T any](data T) Envelope[T] {
	return Envelope[T]{Code: 0, Msg: "ok", Data: data}
}
