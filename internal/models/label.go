// -----------------------------------------------------------------------------
// Label Model
// -----------------------------------------------------------------------------
// Etiketleri temsil eder. Kartlara renk kodlu etiketler eklenebilir.
// Many-to-many ilişki ile kartlara bağlanır.
// -----------------------------------------------------------------------------

package models

import (
	"time"
)

// Label, bir etiketi temsil eder
type Label struct {
	BaseModel
	BoardID   int64      `json:"board_id" db:"board_id"`
	Name      string     `json:"name" db:"name"`
	Color     string     `json:"color" db:"color"` // Hex renk kodu (#FF0000 gibi)
	DeletedAt *time.Time `json:"-" db:"deleted_at"`

	// İlişkili veriler
	Board *Board `json:"board,omitempty" db:"-"`
}

// CardLabel, card-label ilişkisini temsil eder (pivot table)
type CardLabel struct {
	CardID  int64     `json:"card_id" db:"card_id"`
	LabelID int64     `json:"label_id" db:"label_id"`
	AddedAt time.Time `json:"added_at" db:"added_at"`
}

// Predefined colors for labels
var PredefinedLabelColors = []string{
	"#61BD4F", // Green
	"#F2D600", // Yellow
	"#FF9F1A", // Orange
	"#EB5A46", // Red
	"#C377E0", // Purple
	"#0079BF", // Blue
	"#00C2E0", // Sky Blue
	"#51E898", // Lime Green
	"#FF78CB", // Pink
	"#344563", // Black
}
