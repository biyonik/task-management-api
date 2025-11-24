// -----------------------------------------------------------------------------
// Comment Model
// -----------------------------------------------------------------------------
// Kart yorumlarını temsil eder. Kullanıcılar kartlara yorum yapabilir.
// -----------------------------------------------------------------------------

package models

import (
	"time"
)

// Comment, bir yorumu temsil eder
type Comment struct {
	BaseModel
	CardID    int64      `json:"card_id" db:"card_id"`
	UserID    int64      `json:"user_id" db:"user_id"`
	Content   string     `json:"content" db:"content"`
	DeletedAt *time.Time `json:"-" db:"deleted_at"`

	// İlişkili veriler
	Card *Card `json:"card,omitempty" db:"-"`
	User *User `json:"user,omitempty" db:"-"`
}

// IsOwner, yorumun sahibi olup olmadığını kontrol eder
func (c *Comment) IsOwner(userID int64) bool {
	return c.UserID == userID
}
