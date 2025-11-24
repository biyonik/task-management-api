// -----------------------------------------------------------------------------
// Board Repository
// -----------------------------------------------------------------------------
// Board CRUD işlemleri
// -----------------------------------------------------------------------------

package repositories

import (
	"database/sql"
	"time"

	"github.com/biyonik/task-management-api/internal/models"
	"github.com/biyonik/task-management-api/pkg/database"
)

type BoardRepository struct {
	db      *sql.DB
	grammar database.Grammar
}

func NewBoardRepository(db *sql.DB, grammar database.Grammar) *BoardRepository {
	return &BoardRepository{
		db:      db,
		grammar: grammar,
	}
}

func (r *BoardRepository) newBuilder() *database.QueryBuilder {
	return database.NewBuilder(r.db, r.grammar)
}

// Create, yeni bir board oluşturur
func (r *BoardRepository) Create(board *models.Board) (int64, error) {
	now := time.Now()
	board.CreatedAt = now
	board.UpdatedAt = now

	result, err := r.newBuilder().ExecInsert(map[string]interface{}{
		"workspace_id": board.WorkspaceID,
		"name":         board.Name,
		"description":  board.Description,
		"color":        board.Color,
		"is_favorite":  board.IsFavorite,
		"position":     board.Position,
		"created_at":   board.CreatedAt,
		"updated_at":   board.UpdatedAt,
	})

	if err != nil {
		return 0, err
	}

	return result.LastInsertId()
}

// FindByID, ID'ye göre board bulur
func (r *BoardRepository) FindByID(id int64) (*models.Board, error) {
	var board models.Board
	err := r.newBuilder().
		Table("boards").
		Where("id", "=", id).
		Where("deleted_at", "IS", nil).
		First(&board)

	if err != nil {
		return nil, err
	}

	return &board, nil
}

// GetByWorkspace, workspace'e ait board'ları getirir
func (r *BoardRepository) GetByWorkspace(workspaceID int64) ([]models.Board, error) {
	var boards []models.Board

	err := r.newBuilder().
		Table("boards").
		Where("workspace_id", "=", workspaceID).
		Where("deleted_at", "IS", nil).
		OrderBy("position", "ASC").
		OrderBy("created_at", "DESC").
		Get(&boards)

	if err != nil {
		return nil, err
	}

	return boards, nil
}

// Update, board'u günceller
func (r *BoardRepository) Update(board *models.Board) error {
	board.UpdatedAt = time.Now()

	_, err := r.newBuilder().
		Table("boards").
		Where("id", "=", board.ID).
		ExecUpdate(map[string]interface{}{
			"name":        board.Name,
			"description": board.Description,
			"color":       board.Color,
			"is_favorite": board.IsFavorite,
			"position":    board.Position,
			"updated_at":  board.UpdatedAt,
		})

	return err
}

// Delete, board'u soft delete yapar
func (r *BoardRepository) Delete(id int64) error {
	_, err := r.newBuilder().
		Table("boards").
		Where("id", "=", id).
		ExecUpdate(map[string]interface{}{
			"deleted_at": time.Now(),
		})

	return err
}

// UpdatePositions, board'ların sıralamasını günceller (drag-drop için)
func (r *BoardRepository) UpdatePositions(positions map[int64]int) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	for boardID, position := range positions {
		_, err := tx.Exec("UPDATE boards SET position = ?, updated_at = ? WHERE id = ?",
			position, time.Now(), boardID)
		if err != nil {
			return err
		}
	}

	return tx.Commit()
}
