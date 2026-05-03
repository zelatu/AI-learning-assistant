package model

type Health struct {
	Status string
}

func Ready() Health {
	return Health{Status: "ready"}
}
