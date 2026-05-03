package service

type ProfileService struct {
	Source string
}

func Default() ProfileService {
	return ProfileService{Source: "in-memory-placeholder"}
}
