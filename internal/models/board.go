// -----------------------------------------------------------------------------
// Board Model
// -----------------------------------------------------------------------------
// Panoları temsil eder. Her board bir workspace'e aittir ve listeler içerir.
// Trello/Asana benzeri board yapısı.
// -----------------------------------------------------------------------------

package models

import (
	"time"
)

// Board, bir panoyu temsil eder
type Board struct {
	BaseModel
	WorkspaceID int64      `json:"workspace_id" db:"workspace_id"`
	Name        string     `json:"name" db:"name"`
	Description string     `json:"description,omitempty" db:"description"`
	Color       string     `json:"color,omitempty" db:"color"` // Hex renk kodu
	IsFavorite  bool       `json:"is_favorite" db:"is_favorite"`
	Position    int        `json:"position" db:"position"` // Sıralama için
	DeletedAt   *time.Time `json:"-" db:"deleted_at"`

	// İlişkili veriler
	Workspace *Workspace `json:"workspace,omitempty" db:"-"`
	Lists     []List     `json:"lists,omitempty" db:"-"`
}

// IsEmpty, board'un boş olup olmadığını kontrol eder
func (b *Board) IsEmpty() bool {
	return len(b.Lists) == 0
}
