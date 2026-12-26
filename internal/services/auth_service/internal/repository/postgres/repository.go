package postgres

type CredentialsRepository struct {
	db TxManager
}

func NewCredentialsRepository(tx TxManager) *CredentialsRepository {
	return &CredentialsRepository{db: tx}
}
