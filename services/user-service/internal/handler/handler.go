package handler

type AdminHandler struct {
	Enabled bool
}

func Default() AdminHandler {
	return AdminHandler{Enabled: false}
}
