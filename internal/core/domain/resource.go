package domain

import (
	"bytes"
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	core_errors "github.com/Yodau1/graphics-platform/internal/core/errors"
	"github.com/google/uuid"
)

//определяем поля карточки, её начальное состояние и редактируемые поля

type ResourceStatus string

const (
	ResourceStatusDraft     ResourceStatus = "draft"
	ResourceStatusPending   ResourceStatus = "pending"
	ResourceStatusPublished ResourceStatus = "published"
	ResourceStatusRejected  ResourceStatus = "rejected"
	ResourceStatusHidden    ResourceStatus = "hidden"
	ResourceStatusArchived  ResourceStatus = "archived"
)

type Resource struct {
	ID               uuid.UUID
	Version          int64
	AuthorID         uuid.UUID
	CategoryID       uuid.UUID
	Title            string
	Description      string
	Status           ResourceStatus
	CreatedAt        time.Time
	UpdatedAt        *time.Time
	TagIDs           []uuid.UUID
	PublishedVersion *int64
}

func NewResource(
	id uuid.UUID,
	version int64,
	authorID uuid.UUID,
	categoryID uuid.UUID,
	title string,
	description string,
	status ResourceStatus,
	createdAt time.Time,
	updatedAt *time.Time,
) Resource {
	return Resource{
		ID:          id,
		Version:     version,
		AuthorID:    authorID,
		CategoryID:  categoryID,
		Title:       title,
		Description: description,
		Status:      status,
		CreatedAt:   createdAt,
		UpdatedAt:   updatedAt,
	}
}

func CreateResource(
	authorID uuid.UUID,
	categoryID uuid.UUID,
	title string,
	description string,
) Resource {
	now := time.Now().UTC()

	return NewResource(
		uuid.New(),
		1,
		authorID,
		categoryID,
		strings.TrimSpace(title),
		description,
		ResourceStatusDraft,
		now,
		nil,
	)
}

func (r *Resource) Validate() error {
	if r.AuthorID == uuid.Nil {
		return fmt.Errorf("resource author is required: %w", core_errors.ErrInvalidArgument)
	}

	if r.CategoryID == uuid.Nil {
		return fmt.Errorf("resource category is required: %w", core_errors.ErrInvalidArgument)
	}

	titleLength := utf8.RuneCountInString(strings.TrimSpace(r.Title))
	if titleLength < 1 || titleLength > 100 {
		return fmt.Errorf(
			"resource title must contain 1 to 100 characters: %w",
			core_errors.ErrInvalidArgument,
		)
	}

	return nil
}

type ResourcePatch struct {
	CategoryID  Nullable[uuid.UUID]
	Title       Nullable[string]
	Description Nullable[string]
	TagIDs      Nullable[[]uuid.UUID]
}

func NewResourcePatch(
	categoryID Nullable[uuid.UUID],
	title Nullable[string],
	description Nullable[string],
	tagIDs Nullable[[]uuid.UUID],
) ResourcePatch {
	return ResourcePatch{
		CategoryID:  categoryID,
		Title:       title,
		Description: description,
		TagIDs:      tagIDs,
	}
}

func (p *ResourcePatch) Validate() error {
	if !p.CategoryID.Set && !p.Title.Set && !p.Description.Set && !p.TagIDs.Set {
		return fmt.Errorf("resource patch must include a field: %w", core_errors.ErrInvalidArgument)
	}

	if p.CategoryID.Set && p.CategoryID.Value == nil {
		return fmt.Errorf("category_id cannot be set to null: %w", core_errors.ErrInvalidArgument)
	}

	if p.Title.Set && p.Title.Value == nil {
		return fmt.Errorf("title cannot be set to null: %w", core_errors.ErrInvalidArgument)
	}

	if p.Description.Set && p.Description.Value == nil {
		return fmt.Errorf("description cannot be set to null: %w", core_errors.ErrInvalidArgument)
	}

	if p.TagIDs.Set && p.TagIDs.Value == nil {
		return fmt.Errorf("tag_ids cannot be set to null: %w", core_errors.ErrInvalidArgument)
	}

	return nil
}

// ApplyPatch возвращает true, если содержимое карточки действительно изменилось.
func (r *Resource) ApplyPatch(patch ResourcePatch) (bool, error) {
	// Validate проверяет, что передано хотя бы одно поле и значения допустимы для PATCH
	if err := patch.Validate(); err != nil {
		return false, fmt.Errorf("validate resource patch: %w", err)
	}

	// Проверяем статус до применения правок.
	if err := r.ValidateContentEdit(); err != nil {
		return false, err
	}

	tmp := *r

	if patch.CategoryID.Set {
		tmp.CategoryID = *patch.CategoryID.Value // Применяем только переданную категорию
	}
	if patch.Title.Set {
		tmp.Title = strings.TrimSpace(*patch.Title.Value)
	}
	if patch.Description.Set {
		tmp.Description = *patch.Description.Value // Пустое описание тоже допустимо
	}

	if patch.TagIDs.Set {
		// Clone копирует срез, чтобы сортировка не меняла данные входящего патча
		tmp.TagIDs = slices.Clone(*patch.TagIDs.Value)

		// Сортируем UUID по байтам. В GetResource теги уже читаются в таком порядке
		slices.SortFunc(tmp.TagIDs, func(a, b uuid.UUID) int {
			return bytes.Compare(a[:], b[:])
		})

		// Compact убирает повторы, которые после сортировки стоят рядом
		tmp.TagIDs = slices.Compact(tmp.TagIDs)
	}

	// Validate проверяет карточку целиком после применения переданных полей
	if err := tmp.Validate(); err != nil {
		return false, fmt.Errorf("validate patched resource: %w", err)
	}

	// Сравниваем уже нормализованные значения.
	// При совпадении сохраняем исходный статус
	if tmp.CategoryID == r.CategoryID &&
		tmp.Title == r.Title &&
		tmp.Description == r.Description &&
		slices.Equal(tmp.TagIDs, r.TagIDs) {
		return false, nil
	}

	tmp.Status = ResourceStatusDraft
	updatedAt := time.Now().UTC()
	tmp.UpdatedAt = &updatedAt
	*r = tmp

	return true, nil
}

// ValidateContentEdit проверяет, можно ли менять поля и файлы карточки
func (r Resource) ValidateContentEdit() error {
	switch r.Status {
	case ResourceStatusDraft, ResourceStatusRejected, ResourceStatusPublished, ResourceStatusHidden:
		return nil // Из этих состояний правка может создать новую редакцию
	default:
		// В pending и archived содержимое менять нельзя
		return fmt.Errorf("resource content cannot be edited in status %s: %w", r.Status, core_errors.ErrConflict)
	}
}
