// -----------------------------------------------------------------------------
// Workspace Model
// -----------------------------------------------------------------------------
// Çalışma alanlarını temsil eder. Her workspace birden fazla board içerebilir.
// Workspace'e üyeler davet edilebilir ve farklı roller atanabilir.
// -----------------------------------------------------------------------------

package models

import (
	"time"
)

// Workspace, bir çalışma alanını temsil eder
type Workspace struct {
	BaseModel
	Name        string     `json:"name" db:"name"`
	Description string     `json:"description,omitempty" db:"description"`
	OwnerID     int64      `json:"owner_id" db:"owner_id"`
	IsActive    bool       `json:"is_active" db:"is_active"`
	DeletedAt   *time.Time `json:"-" db:"deleted_at"`

	// İlişkili veriler
	Owner   *User              `json:"owner,omitempty" db:"-"`
	Members []WorkspaceMember  `json:"members,omitempty" db:"-"`
	Boards  []Board            `json:"boards,omitempty" db:"-"`
}

// WorkspaceMember, workspace-user ilişkisini temsil eder
type WorkspaceMember struct {
	ID          int64      `json:"id" db:"id"`
	WorkspaceID int64      `json:"workspace_id" db:"workspace_id"`
	UserID      int64      `json:"user_id" db:"user_id"`
	Role        MemberRole `json:"role" db:"role"`
	JoinedAt    time.Time  `json:"joined_at" db:"joined_at"`

	// İlişkili veriler
	User *User `json:"user,omitempty" db:"-"`
}

// MemberRole, workspace'teki üye rolünü temsil eder
type MemberRole string

const (
	MemberRoleOwner  MemberRole = "owner"
	MemberRoleAdmin  MemberRole = "admin"
	MemberRoleMember MemberRole = "member"
	MemberRoleViewer MemberRole = "viewer"
)

// IsOwner, kullanıcının workspace owner'ı olup olmadığını kontrol eder
func (w *Workspace) IsOwner(userID int64) bool {
	return w.OwnerID == userID
}

// CanManage, kullanıcının workspace'i yönetebilip yönetemeyeceğini kontrol eder
func (m *WorkspaceMember) CanManage() bool {
	return m.Role == MemberRoleOwner || m.Role == MemberRoleAdmin
}

// CanEdit, kullanıcının düzenleme yapıp yapamayacağını kontrol eder
func (m *WorkspaceMember) CanEdit() bool {
	return m.Role != MemberRoleViewer
}
