package handlers

import (
	"github.com/geneowak/cinehold/internal/database"
	"github.com/geneowak/cinehold/internal/validator"
)

func newTestValidator(querier database.Querier) *validator.Validator {
	return validator.New(querier)
}
