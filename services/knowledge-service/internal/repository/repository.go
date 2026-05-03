package repository

type DocumentRepository struct {
	Backend string
}

func Default() DocumentRepository {
	return DocumentRepository{Backend: "not-configured"}
}
