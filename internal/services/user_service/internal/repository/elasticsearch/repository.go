package elasticsearch

import (
	"github.com/alexey-dobry/medical-service/internal/pkg/elasticsearch"
	"github.com/alexey-dobry/medical-service/internal/pkg/logger"
)

type Repository struct {
	db     *elasticsearch.Elasticsearch
	index  string
	logger logger.Logger
}

func NewSearchRepository(db *elasticsearch.Elasticsearch, logger logger.Logger, index string) *Repository {
	return &Repository{
		db:     db,
		index:  index,
		logger: logger,
	}
}
