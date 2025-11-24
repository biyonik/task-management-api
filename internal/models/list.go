// -----------------------------------------------------------------------------
// List Model
// -----------------------------------------------------------------------------
// Listeleri temsil eder (ToDo, In Progress, Done gibi).
// Her liste bir board'a aittir ve kartlar içerir.
// -----------------------------------------------------------------------------

package models

import (
	"time"
)

// List, bir listeyi temsil eder
type List struct {
	BaseModel
	BoardID   int64      `json:"board_id" db:"board_id"`
	Name      string     `json:"name" db:"name"`
	Position  int        `json:"position" db:"position"` // Sıralama için
	DeletedAt *time.Time `json:"-" db:"deleted_at"`

	// İlişkili veriler
	Board *Board `json:"board,omitempty" db:"-"`
	Cards []Card `json:"cards,omitempty" db:"-"`
}

// CardCount, listedeki kart sayısını döndürür
func (l *List) CardCount() int {
	return len(l.Cards)
}

// IsEmpty, listenin boş olup olmadığını kontrol eder
func (l *List) IsEmpty() bool {
	return len(l.Cards) == 0
}
