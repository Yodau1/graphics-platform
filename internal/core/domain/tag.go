package domain

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"

	core_errors "github.com/Yodau1/graphics-platform/internal/core/errors"
)

type Tag struct {
	ID      uuid.UUID
	Name    string
	Version int64
}

func NewTag(id uuid.UUID, name string, version int64) Tag {
	return Tag{
		ID:      id,
		Name:    name,
		Version: version,
	}
}

func CreateTag(name string) Tag {
	return NewTag(uuid.New(), strings.TrimSpace(name), 1)
}

func (t *Tag) Validate() error {
	nameLength := utf8.RuneCountInString(t.Name)
	if nameLength < 1 || nameLength > 100 {
		return fmt.Errorf("tag name must contain 1 to 100 characters: %w", core_errors.ErrInvalidArgument)
	}

	return nil
}

type TagPatch struct {
	Name Nullable[string]
}

func NewTagPatch(name Nullable[string]) TagPatch {
	return TagPatch{Name: name}
}

func (p *TagPatch) Validate() error {
	if !p.Name.Set {
		return fmt.Errorf("tag patch must include name: %w", core_errors.ErrInvalidArgument)
	}

	// Поле было в JSON, но его значение — null.
	if p.Name.Value == nil {
		return fmt.Errorf("name cannot be set to null: %w", core_errors.ErrInvalidArgument)
	}

	return nil
}

func (t *Tag) ApplyPatch(patch TagPatch) error {
	if err := patch.Validate(); err != nil {
		return fmt.Errorf("validate tag patch: %w", err)
	}

	updated := *t
	updated.Name = strings.TrimSpace(*patch.Name.Value)

	// Проверяем длину имени после удаления пробелов.
	if err := updated.Validate(); err != nil {
		return fmt.Errorf("validate patched tag: %w", err)
	}

	*t = updated
	return nil
}
