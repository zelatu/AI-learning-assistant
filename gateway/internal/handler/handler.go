package handler

type Handler struct {
	Name string
}

func New(name string) Handler {
	return Handler{Name: name}
}
