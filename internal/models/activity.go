// -----------------------------------------------------------------------------
// Activity Model
// -----------------------------------------------------------------------------
// Aktivite loglarını temsil eder. Kim ne yaptı takibi için.
// Tüm önemli işlemler (kart oluşturma, taşıma, atama vb.) loglanır.
// -----------------------------------------------------------------------------

package models

import (
	"time"
)

// Activity, bir aktivite kaydını temsil eder
type Activity struct {
	ID          int64        `json:"id" db:"id"`
	WorkspaceID int64        `json:"workspace_id" db:"workspace_id"`
	BoardID     *int64       `json:"board_id,omitempty" db:"board_id"`
	CardID      *int64       `json:"card_id,omitempty" db:"card_id"`
	UserID      int64        `json:"user_id" db:"user_id"`
	Action      ActivityType `json:"action" db:"action"`
	EntityType  string       `json:"entity_type" db:"entity_type"` // card, board, list vb.
	EntityID    int64        `json:"entity_id" db:"entity_id"`
	OldValue    *string      `json:"old_value,omitempty" db:"old_value"`
	NewValue    *string      `json:"new_value,omitempty" db:"new_value"`
	CreatedAt   time.Time    `json:"created_at" db:"created_at"`

	// İlişkili veriler
	User      *User      `json:"user,omitempty" db:"-"`
	Workspace *Workspace `json:"workspace,omitempty" db:"-"`
	Board     *Board     `json:"board,omitempty" db:"-"`
	Card      *Card      `json:"card,omitempty" db:"-"`
}

// ActivityType, aktivite tipini temsil eder
type ActivityType string

const (
	// Card activities
	ActivityCardCreated   ActivityType = "card_created"
	ActivityCardUpdated   ActivityType = "card_updated"
	ActivityCardMoved     ActivityType = "card_moved"
	ActivityCardDeleted   ActivityType = "card_deleted"
	ActivityCardCompleted ActivityType = "card_completed"
	ActivityCardReopened  ActivityType = "card_reopened"

	// Assignment activities
	ActivityCardAssigned   ActivityType = "card_assigned"
	ActivityCardUnassigned ActivityType = "card_unassigned"

	// Label activities
	ActivityLabelAdded   ActivityType = "label_added"
	ActivityLabelRemoved ActivityType = "label_removed"

	// Comment activities
	ActivityCommentAdded   ActivityType = "comment_added"
	ActivityCommentUpdated ActivityType = "comment_updated"
	ActivityCommentDeleted ActivityType = "comment_deleted"

	// Attachment activities
	ActivityAttachmentAdded   ActivityType = "attachment_added"
	ActivityAttachmentDeleted ActivityType = "attachment_deleted"

	// List activities
	ActivityListCreated ActivityType = "list_created"
	ActivityListUpdated ActivityType = "list_updated"
	ActivityListDeleted ActivityType = "list_deleted"

	// Board activities
	ActivityBoardCreated ActivityType = "board_created"
	ActivityBoardUpdated ActivityType = "board_updated"
	ActivityBoardDeleted ActivityType = "board_deleted"

	// Workspace activities
	ActivityWorkspaceCreated ActivityType = "workspace_created"
	ActivityWorkspaceUpdated ActivityType = "workspace_updated"
	ActivityMemberAdded      ActivityType = "member_added"
	ActivityMemberRemoved    ActivityType = "member_removed"
	ActivityMemberRoleChanged ActivityType = "member_role_changed"
)

// IsCardActivity, aktivitenin kart ile ilgili olup olmadığını kontrol eder
func (a *Activity) IsCardActivity() bool {
	return a.EntityType == "card"
}

// IsBoardActivity, aktivitenin board ile ilgili olup olmadığını kontrol eder
func (a *Activity) IsBoardActivity() bool {
	return a.EntityType == "board"
}
