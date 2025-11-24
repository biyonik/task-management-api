// -----------------------------------------------------------------------------
// Card Repository
// -----------------------------------------------------------------------------
// Card CRUD işlemleri ve ilişkili işlemler
// -----------------------------------------------------------------------------

package repositories

import (
	"database/sql"
	"time"

	"github.com/biyonik/task-management-api/internal/models"
	"github.com/biyonik/task-management-api/pkg/database"
)

type CardRepository struct {
	db      *sql.DB
	grammar database.Grammar
}

func NewCardRepository(db *sql.DB, grammar database.Grammar) *CardRepository {
	return &CardRepository{
		db:      db,
		grammar: grammar,
	}
}

func (r *CardRepository) newBuilder() *database.QueryBuilder {
	return database.NewBuilder(r.db, r.grammar)
}

// Create, yeni bir card oluşturur
func (r *CardRepository) Create(card *models.Card) (int64, error) {
	now := time.Now()
	card.CreatedAt = now
	card.UpdatedAt = now

	result, err := r.newBuilder().ExecInsert(map[string]interface{}{
		"list_id":      card.ListID,
		"title":        card.Title,
		"description":  card.Description,
		"position":     card.Position,
		"due_date":     card.DueDate,
		"priority":     card.Priority,
		"is_completed": card.IsCompleted,
		"created_at":   card.CreatedAt,
		"updated_at":   card.UpdatedAt,
	})

	if err != nil {
		return 0, err
	}

	return result.LastInsertId()
}

// FindByID, ID'ye göre card bulur
func (r *CardRepository) FindByID(id int64) (*models.Card, error) {
	var card models.Card
	err := r.newBuilder().
		Table("cards").
		Where("id", "=", id).
		Where("deleted_at", "IS", nil).
		First(&card)

	if err != nil {
		return nil, err
	}

	return &card, nil
}

// GetByList, liste göre card'ları getirir
func (r *CardRepository) GetByList(listID int64) ([]models.Card, error) {
	var cards []models.Card

	err := r.newBuilder().
		Table("cards").
		Where("list_id", "=", listID).
		Where("deleted_at", "IS", nil).
		OrderBy("position", "ASC").
		OrderBy("created_at", "DESC").
		Get(&cards)

	if err != nil {
		return nil, err
	}

	return cards, nil
}

// GetByAssignee, kullanıcıya atanmış card'ları getirir
func (r *CardRepository) GetByAssignee(userID int64) ([]models.Card, error) {
	var cards []models.Card

	query := `
		SELECT c.*
		FROM cards c
		INNER JOIN card_assignments ca ON c.id = ca.card_id
		WHERE ca.user_id = ? AND c.deleted_at IS NULL
		ORDER BY c.due_date ASC, c.created_at DESC
	`

	rows, err := r.db.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var card models.Card
		err := rows.Scan(
			&card.ID, &card.CreatedAt, &card.UpdatedAt,
			&card.ListID, &card.Title, &card.Description, &card.Position,
			&card.DueDate, &card.Priority, &card.IsCompleted, &card.CompletedAt, &card.DeletedAt,
		)
		if err != nil {
			return nil, err
		}
		cards = append(cards, card)
	}

	return cards, nil
}

// Update, card'ı günceller
func (r *CardRepository) Update(card *models.Card) error {
	card.UpdatedAt = time.Now()

	_, err := r.newBuilder().
		Table("cards").
		Where("id", "=", card.ID).
		ExecUpdate(map[string]interface{}{
			"title":        card.Title,
			"description":  card.Description,
			"position":     card.Position,
			"due_date":     card.DueDate,
			"priority":     card.Priority,
			"is_completed": card.IsCompleted,
			"completed_at": card.CompletedAt,
			"updated_at":   card.UpdatedAt,
		})

	return err
}

// Move, card'ı başka bir listeye taşır
func (r *CardRepository) Move(cardID, newListID int64, newPosition int) error {
	_, err := r.newBuilder().
		Table("cards").
		Where("id", "=", cardID).
		ExecUpdate(map[string]interface{}{
			"list_id":    newListID,
			"position":   newPosition,
			"updated_at": time.Now(),
		})

	return err
}

// Delete, card'ı soft delete yapar
func (r *CardRepository) Delete(id int64) error {
	_, err := r.newBuilder().
		Table("cards").
		Where("id", "=", id).
		ExecUpdate(map[string]interface{}{
			"deleted_at": time.Now(),
		})

	return err
}

// AssignUser, card'a kullanıcı atar
func (r *CardRepository) AssignUser(cardID, userID, assignedBy int64) error {
	_, err := r.db.Exec(
		"INSERT INTO card_assignments (card_id, user_id, assigned_at, assigned_by) VALUES (?, ?, ?, ?)",
		cardID, userID, time.Now(), assignedBy,
	)
	return err
}

// UnassignUser, card'tan kullanıcıyı çıkarır
func (r *CardRepository) UnassignUser(cardID, userID int64) error {
	_, err := r.db.Exec(
		"DELETE FROM card_assignments WHERE card_id = ? AND user_id = ?",
		cardID, userID,
	)
	return err
}

// GetAssignees, card'a atanmış kullanıcıları getirir
func (r *CardRepository) GetAssignees(cardID int64) ([]models.User, error) {
	var users []models.User

	query := `
		SELECT u.*
		FROM users u
		INNER JOIN card_assignments ca ON u.id = ca.user_id
		WHERE ca.card_id = ? AND u.deleted_at IS NULL
		ORDER BY ca.assigned_at DESC
	`

	rows, err := r.db.Query(query, cardID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var user models.User
		err := rows.Scan(
			&user.ID, &user.CreatedAt, &user.UpdatedAt,
			&user.Name, &user.Email, &user.Password, &user.Status,
			&user.EmailVerifiedAt, &user.RememberToken, &user.DeletedAt,
		)
		if err != nil {
			return nil, err
		}
		users = append(users, user)
	}

	return users, nil
}

// AddLabel, card'a label ekler
func (r *CardRepository) AddLabel(cardID, labelID int64) error {
	_, err := r.db.Exec(
		"INSERT INTO card_labels (card_id, label_id, added_at) VALUES (?, ?, ?)",
		cardID, labelID, time.Now(),
	)
	return err
}

// RemoveLabel, card'tan label çıkarır
func (r *CardRepository) RemoveLabel(cardID, labelID int64) error {
	_, err := r.db.Exec(
		"DELETE FROM card_labels WHERE card_id = ? AND label_id = ?",
		cardID, labelID,
	)
	return err
}

// GetLabels, card'ın label'larını getirir
func (r *CardRepository) GetLabels(cardID int64) ([]models.Label, error) {
	var labels []models.Label

	query := `
		SELECT l.*
		FROM labels l
		INNER JOIN card_labels cl ON l.id = cl.label_id
		WHERE cl.card_id = ? AND l.deleted_at IS NULL
		ORDER BY l.name ASC
	`

	rows, err := r.db.Query(query, cardID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var label models.Label
		err := rows.Scan(
			&label.ID, &label.CreatedAt, &label.UpdatedAt,
			&label.BoardID, &label.Name, &label.Color, &label.DeletedAt,
		)
		if err != nil {
			return nil, err
		}
		labels = append(labels, label)
	}

	return labels, nil
}

// Search, board içinde card arar
func (r *CardRepository) Search(boardID int64, query string) ([]models.Card, error) {
	var cards []models.Card

	sqlQuery := `
		SELECT c.*
		FROM cards c
		INNER JOIN lists l ON c.list_id = l.id
		WHERE l.board_id = ?
		  AND (c.title LIKE ? OR c.description LIKE ?)
		  AND c.deleted_at IS NULL
		ORDER BY c.created_at DESC
		LIMIT 50
	`

	searchTerm := "%" + query + "%"
	rows, err := r.db.Query(sqlQuery, boardID, searchTerm, searchTerm)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var card models.Card
		err := rows.Scan(
			&card.ID, &card.CreatedAt, &card.UpdatedAt,
			&card.ListID, &card.Title, &card.Description, &card.Position,
			&card.DueDate, &card.Priority, &card.IsCompleted, &card.CompletedAt, &card.DeletedAt,
		)
		if err != nil {
			return nil, err
		}
		cards = append(cards, card)
	}

	return cards, nil
}
