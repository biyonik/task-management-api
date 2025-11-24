// -----------------------------------------------------------------------------
// Card Model
// -----------------------------------------------------------------------------
// Görev kartlarını temsil eder. Her kart bir listeye aittir.
// Kullanıcılara atanabilir, etiketlenebilir, yorumlanabilir.
// -----------------------------------------------------------------------------

package models

import (
	"time"
)

// Card, bir görev kartını temsil eder
type Card struct {
	BaseModel
	ListID      int64      `json:"list_id" db:"list_id"`
	Title       string     `json:"title" db:"title"`
	Description string     `json:"description,omitempty" db:"description"`
	Position    int        `json:"position" db:"position"` // Liste içindeki sıra
	DueDate     *time.Time `json:"due_date,omitempty" db:"due_date"`
	Priority    Priority   `json:"priority" db:"priority"`
	IsCompleted bool       `json:"is_completed" db:"is_completed"`
	CompletedAt *time.Time `json:"completed_at,omitempty" db:"completed_at"`
	DeletedAt   *time.Time `json:"-" db:"deleted_at"`

	// İlişkili veriler
	List        *List        `json:"list,omitempty" db:"-"`
	Assignees   []User       `json:"assignees,omitempty" db:"-"`
	Labels      []Label      `json:"labels,omitempty" db:"-"`
	Comments    []Comment    `json:"comments,omitempty" db:"-"`
	Attachments []Attachment `json:"attachments,omitempty" db:"-"`
	Checklist   []CheckItem  `json:"checklist,omitempty" db:"-"`
}

// Priority, kartın öncelik seviyesini temsil eder
type Priority string

const (
	PriorityLow    Priority = "low"
	PriorityMedium Priority = "medium"
	PriorityHigh   Priority = "high"
	PriorityUrgent Priority = "urgent"
)

// CardAssignment, card-user atama ilişkisini temsil eder
type CardAssignment struct {
	CardID     int64     `json:"card_id" db:"card_id"`
	UserID     int64     `json:"user_id" db:"user_id"`
	AssignedAt time.Time `json:"assigned_at" db:"assigned_at"`
	AssignedBy int64     `json:"assigned_by" db:"assigned_by"`
}

// CheckItem, checklist öğesini temsil eder
type CheckItem struct {
	ID          int64     `json:"id" db:"id"`
	CardID      int64     `json:"card_id" db:"card_id"`
	Title       string    `json:"title" db:"title"`
	IsCompleted bool      `json:"is_completed" db:"is_completed"`
	Position    int       `json:"position" db:"position"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
}

// IsOverdue, kartın süresi geçmiş mi kontrol eder
func (c *Card) IsOverdue() bool {
	if c.DueDate == nil || c.IsCompleted {
		return false
	}
	return time.Now().After(*c.DueDate)
}

// HasAssignees, karta atanmış kullanıcı var mı kontrol eder
func (c *Card) HasAssignees() bool {
	return len(c.Assignees) > 0
}

// IsAssignedTo, kartın belirli bir kullanıcıya atanıp atanmadığını kontrol eder
func (c *Card) IsAssignedTo(userID int64) bool {
	for _, assignee := range c.Assignees {
		if assignee.ID == userID {
			return true
		}
	}
	return false
}

// Complete, kartı tamamlanmış olarak işaretler
func (c *Card) Complete() {
	c.IsCompleted = true
	now := time.Now()
	c.CompletedAt = &now
}

// Uncomplete, kartın tamamlanma işaretini kaldırır
func (c *Card) Uncomplete() {
	c.IsCompleted = false
	c.CompletedAt = nil
}
