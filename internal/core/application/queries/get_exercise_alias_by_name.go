package queries

import (
	"context"
	"fmt"
	"strings"

	"github.com/cheezecakee/atlas/internal/core/domain/exercise"
)

type GetAliasByNameQuery struct {
	Name         string
	LanguageCode string
}

type GetAliasByNameResp struct {
	Alias exercise.Alias
}

func (qry *GetAliasByNameQuery) Handle(ctx context.Context) (any, error) {
	qry.Name = strings.TrimSpace(strings.ToLower(qry.Name))
	qry.LanguageCode = strings.TrimSpace(strings.ToLower(qry.LanguageCode))

	languageCode, err := exercise.NewLanguageCode(qry.LanguageCode)
	if err != nil {
		return GetAliasByNameResp{}, fmt.Errorf("invalid language code: %w", err)
	}

	alias, err := read.Exercise.Alias.GetByName(ctx, qry.Name, languageCode)
	if err != nil {
		return GetAliasByNameResp{}, fmt.Errorf("failed to get exercise alias: %w", err)
	}

	return GetAliasByNameResp{Alias: alias}, nil
}

func init() {
	register(&GetAliasByNameQuery{})
}
