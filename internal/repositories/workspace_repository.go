// -----------------------------------------------------------------------------
// Workspace Repository
// -----------------------------------------------------------------------------
// Workspace CRUD işlemleri ve member yönetimi
// -----------------------------------------------------------------------------

package repositories

import (
	"database/sql"
	"time"

	"github.com/biyonik/task-management-api/internal/models"
	"github.com/biyonik/task-management-api/pkg/database"
)

type WorkspaceRepository struct {
	db      *sql.DB
	grammar database.Grammar
}

func NewWorkspaceRepository(db *sql.DB, grammar database.Grammar) *WorkspaceRepository {
	return &WorkspaceRepository{
		db:      db,
		grammar: grammar,
	}
}

func (r *WorkspaceRepository) newBuilder() *database.QueryBuilder {
	return database.NewBuilder(r.db, r.grammar)
}

// Create, yeni bir workspace oluşturur
func (r *WorkspaceRepository) Create(workspace *models.Workspace) (int64, error) {
	now := time.Now()
	workspace.CreatedAt = now
	workspace.UpdatedAt = now

	result, err := r.newBuilder().ExecInsert(map[string]interface{}{
		"name":        workspace.Name,
		"description": workspace.Description,
		"owner_id":    workspace.OwnerID,
		"is_active":   workspace.IsActive,
		"created_at":  workspace.CreatedAt,
		"updated_at":  workspace.UpdatedAt,
	})

	if err != nil {
		return 0, err
	}

	return result.LastInsertId()
}

// FindByID, ID'ye göre workspace bulur
func (r *WorkspaceRepository) FindByID(id int64) (*models.Workspace, error) {
	var workspace models.Workspace
	err := r.newBuilder().
		Table("workspaces").
		Where("id", "=", id).
		Where("deleted_at", "IS", nil).
		First(&workspace)

	if err != nil {
		return nil, err
	}

	return &workspace, nil
}

// GetByUser, kullanıcının üyesi olduğu workspace'leri getirir
func (r *WorkspaceRepository) GetByUser(userID int64) ([]models.Workspace, error) {
	var workspaces []models.Workspace

	query := `
		SELECT DISTINCT w.*
		FROM workspaces w
		LEFT JOIN workspace_members wm ON w.id = wm.workspace_id
		WHERE (w.owner_id = ? OR wm.user_id = ?)
		  AND w.deleted_at IS NULL
		ORDER BY w.created_at DESC
	`

	rows, err := r.db.Query(query, userID, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var ws models.Workspace
		err := rows.Scan(
			&ws.ID, &ws.CreatedAt, &ws.UpdatedAt,
			&ws.Name, &ws.Description, &ws.OwnerID, &ws.IsActive, &ws.DeletedAt,
		)
		if err != nil {
			return nil, err
		}
		workspaces = append(workspaces, ws)
	}

	return workspaces, nil
}

// Update, workspace'i günceller
func (r *WorkspaceRepository) Update(workspace *models.Workspace) error {
	workspace.UpdatedAt = time.Now()

	_, err := r.newBuilder().
		Table("workspaces").
		Where("id", "=", workspace.ID).
		ExecUpdate(map[string]interface{}{
			"name":        workspace.Name,
			"description": workspace.Description,
			"is_active":   workspace.IsActive,
			"updated_at":  workspace.UpdatedAt,
		})

	return err
}

// Delete, workspace'i soft delete yapar
func (r *WorkspaceRepository) Delete(id int64) error {
	_, err := r.newBuilder().
		Table("workspaces").
		Where("id", "=", id).
		ExecUpdate(map[string]interface{}{
			"deleted_at": time.Now(),
		})

	return err
}

// AddMember, workspace'e üye ekler
func (r *WorkspaceRepository) AddMember(workspaceID, userID int64, role models.MemberRole) error {
	_, err := r.db.Exec(
		"INSERT INTO workspace_members (workspace_id, user_id, role, joined_at) VALUES (?, ?, ?, ?)",
		workspaceID, userID, role, time.Now(),
	)
	return err
}

// RemoveMember, workspace'ten üye çıkarır
func (r *WorkspaceRepository) RemoveMember(workspaceID, userID int64) error {
	_, err := r.db.Exec(
		"DELETE FROM workspace_members WHERE workspace_id = ? AND user_id = ?",
		workspaceID, userID,
	)
	return err
}

// GetMembers, workspace üyelerini getirir
func (r *WorkspaceRepository) GetMembers(workspaceID int64) ([]models.WorkspaceMember, error) {
	var members []models.WorkspaceMember

	query := `
		SELECT id, workspace_id, user_id, role, joined_at
		FROM workspace_members
		WHERE workspace_id = ?
		ORDER BY joined_at DESC
	`

	rows, err := r.db.Query(query, workspaceID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var member models.WorkspaceMember
		err := rows.Scan(&member.ID, &member.WorkspaceID, &member.UserID, &member.Role, &member.JoinedAt)
		if err != nil {
			return nil, err
		}
		members = append(members, member)
	}

	return members, nil
}

// IsMember, kullanıcının workspace üyesi olup olmadığını kontrol eder
func (r *WorkspaceRepository) IsMember(workspaceID, userID int64) (bool, error) {
	var count int
	err := r.db.QueryRow(
		"SELECT COUNT(*) FROM workspace_members WHERE workspace_id = ? AND user_id = ?",
		workspaceID, userID,
	).Scan(&count)

	if err != nil {
		return false, err
	}

	return count > 0, nil
}

// GetMemberRole, kullanıcının workspace'teki rolünü getirir
func (r *WorkspaceRepository) GetMemberRole(workspaceID, userID int64) (*models.MemberRole, error) {
	var role models.MemberRole
	err := r.db.QueryRow(
		"SELECT role FROM workspace_members WHERE workspace_id = ? AND user_id = ?",
		workspaceID, userID,
	).Scan(&role)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return &role, nil
}
