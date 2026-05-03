package repository

type UserRepository struct {
	Backend string
}

func Default() UserRepository {
	return UserRepository{Backend: "not-configured"}
}
