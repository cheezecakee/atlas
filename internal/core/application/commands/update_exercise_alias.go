package commands

import (
	"context"
	"fmt"
	"strings"

	"github.com/cheezecakee/atlas/internal/core/domain/exercise"
	"github.com/cheezecakee/atlas/internal/core/ports"
)

type AliasReq struct {
	ExerciseID   int    `json:"exercise_id"`
	Name         string `json:"name"`
	LanguageCode string `json:"language_code"`
}

type UpdateAliasCommand struct {
	Remove     []AliasReq `json:"remove,omitempty"`
	Add        []AliasReq `json:"add,omitempty"`
	ExerciseID int        `json:"exercise_id"`
}

type UpdateAliasResp struct {
	Aliases []exercise.Alias
}

func (cmd *UpdateAliasCommand) Handle(ctx context.Context) (any, error) {
	_, err := read.Exercise.GetByID(ctx, cmd.ExerciseID)
	if err != nil {
		return UpdateAliasResp{}, err
	}

	aliases, err := read.Exercise.Alias.GetByExerciseID(ctx, cmd.ExerciseID)
	if err != nil {
		return UpdateAliasResp{}, err
	}

	type aliasKey struct {
		name         string
		languageCode string
	}

	aliasMap := make(map[aliasKey]exercise.Alias)

	for i := range aliases {
		name := strings.TrimSpace(strings.ToLower(aliases[i].Name))
		languageCode := strings.TrimSpace(strings.ToLower(aliases[i].LanguageCode.ToString()))

		key := aliasKey{name: name, languageCode: languageCode}

		aliasMap[key] = aliases[i]
	}

	var toRemove []exercise.Alias

	for _, a := range cmd.Remove {
		name := strings.TrimSpace(strings.ToLower(a.Name))
		languageCode := strings.TrimSpace(strings.ToLower(a.LanguageCode))

		key := aliasKey{name: name, languageCode: languageCode}
		if a, exists := aliasMap[key]; !exists {
			return nil, fmt.Errorf("%s - %s: %w", name, languageCode, ports.ErrExerciseAliasNotFound)
		} else {
			toRemove = append(toRemove, a)
			delete(aliasMap, key)
		}
	}

	var Aliases []exercise.Alias

	for _, a := range cmd.Add {
		name := strings.TrimSpace(strings.ToLower(a.Name))
		languageCode := strings.TrimSpace(strings.ToLower(a.LanguageCode))

		key := aliasKey{name: name, languageCode: languageCode}
		if _, exists := aliasMap[key]; exists {
			return UpdateAliasResp{}, fmt.Errorf("%s - %s: %w", name, languageCode, ports.ErrDuplicateExerciseAlias)
		}

		alias, err := exercise.NewAlias(cmd.ExerciseID, name, languageCode)
		if err != nil {
			return UpdateAliasResp{}, fmt.Errorf("failed to create exercise alias: %w", err)
		}

		found, err := read.Exercise.Alias.GetByName(ctx, alias.Name, alias.LanguageCode)
		if err == nil && found.ExerciseID != cmd.ExerciseID {
			return UpdateAliasResp{}, fmt.Errorf("%s - %s: %w", name, languageCode, ports.ErrDuplicateExerciseAlias)
		}

		Aliases = append(Aliases, alias)
		aliasMap[key] = alias
	}

	if len(cmd.Remove) != 0 {
		for i := range toRemove {
			if err := write.Exercise.Alias.Delete(ctx, toRemove[i].Name, toRemove[i].LanguageCode); err != nil {
				return UpdateAliasResp{}, fmt.Errorf("failed to delete exercise aliases: %w", err)
			}
		}
	}

	if len(cmd.Add) != 0 {
		aliasesResp, err := write.Exercise.Alias.Add(ctx, Aliases)
		if err != nil {
			return nil, fmt.Errorf("failed to insert aliases: %w", err)
		}

		return UpdateAliasResp{Aliases: aliasesResp}, nil
	}

	return UpdateAliasResp{}, nil
}

func init() {
	register(&UpdateAliasCommand{})
}
