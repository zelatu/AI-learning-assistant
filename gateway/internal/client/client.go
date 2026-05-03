package client

type Endpoint struct {
	Service string
	Address string
}

func Stub(service string, address string) Endpoint {
	return Endpoint{Service: service, Address: address}
}
