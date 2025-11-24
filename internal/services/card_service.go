// -----------------------------------------------------------------------------
// Card Service
// -----------------------------------------------------------------------------
// Card business logic katmanı.
// Assignment, labels, move gibi tüm karmaşık işlemler burada.
// -----------------------------------------------------------------------------

package services

import (
	"errors"
	"fmt"
	"time"

	"github.com/biyonik/task-management-api/internal/models"
	"github.com/biyonik/task-management-api/internal/repositories"
)

type CardService struct {
	cardRepo      *repositories.CardRepository
	workspaceRepo *repositories.WorkspaceRepository
}

func NewCardService(
	cardRepo *repositories.CardRepository,
	workspaceRepo *repositories.WorkspaceRepository,
) *CardService {
	return &CardService{
		cardRepo:      cardRepo,
		workspaceRepo: workspaceRepo,
	}
}

// Create, yeni card oluşturur
func (s *CardService) Create(listID int64, title, description string, priority models.Priority, dueDate *time.Time, userID int64) (*models.Card, error) {
	// Validation
	if title == "" {
		return nil, errors.New("kart başlığı boş olamaz")
	}

	// TODO: List'in varlığını ve kullanıcının erişim yetkisini kontrol et

	// Card oluştur
	card := &models.Card{
		ListID:      listID,
		Title:       title,
		Description: description,
		Priority:    priority,
		DueDate:     dueDate,
		Position:    0, // Default position
		IsCompleted: false,
	}

	cardID, err := s.cardRepo.Create(card)
	if err != nil {
		return nil, fmt.Errorf("kart oluşturulamadı: %w", err)
	}

	card.ID = cardID

	// TODO: Activity log ekle (CardCreated event)

	return card, nil
}

// GetByID, card'ı getirir (yetki kontrolü ile)
func (s *CardService) GetByID(cardID, userID int64) (*models.Card, error) {
	card, err := s.cardRepo.FindByID(cardID)
	if err != nil {
		return nil, fmt.Errorf("kart bulunamadı: %w", err)
	}

	// TODO: Kullanıcının erişim yetkisini kontrol et

	// İlişkili verileri yükle
	card.Assignees, _ = s.cardRepo.GetAssignees(cardID)
	card.Labels, _ = s.cardRepo.GetLabels(cardID)

	return card, nil
}

// Update, card'ı günceller
func (s *CardService) Update(cardID, userID int64, title, description string, priority models.Priority, dueDate *time.Time) error {
	// TODO: Yetki kontrolü (CanEdit)

	// Card'ı getir
	card, err := s.cardRepo.FindByID(cardID)
	if err != nil {
		return fmt.Errorf("kart bulunamadı: %w", err)
	}

	// Güncelle
	card.Title = title
	card.Description = description
	card.Priority = priority
	card.DueDate = dueDate

	err = s.cardRepo.Update(card)
	if err != nil {
		return fmt.Errorf("kart güncellenemedi: %w", err)
	}

	// TODO: Activity log ekle (CardUpdated event)

	return nil
}

// Move, card'ı başka bir listeye taşır
func (s *CardService) Move(cardID, newListID int64, newPosition int, userID int64) error {
	// TODO: Yetki kontrolü

	// Card'ı getir
	_, err := s.cardRepo.FindByID(cardID)
	if err != nil {
		return fmt.Errorf("kart bulunamadı: %w", err)
	}

	// TODO: newListID'nin geçerli olduğunu kontrol et

	// Taşı
	err = s.cardRepo.Move(cardID, newListID, newPosition)
	if err != nil {
		return fmt.Errorf("kart taşınamadı: %w", err)
	}

	// TODO: Activity log ekle (CardMoved event)

	return nil
}

// Delete, card'ı siler
func (s *CardService) Delete(cardID, userID int64) error {
	// TODO: Yetki kontrolü

	// Card'ı getir
	_, err := s.cardRepo.FindByID(cardID)
	if err != nil {
		return fmt.Errorf("kart bulunamadı: %w", err)
	}

	err = s.cardRepo.Delete(cardID)
	if err != nil {
		return fmt.Errorf("kart silinemedi: %w", err)
	}

	// TODO: Activity log ekle (CardDeleted event)

	return nil
}

// Complete, card'ı tamamlar
func (s *CardService) Complete(cardID, userID int64) error {
	// TODO: Yetki kontrolü

	// Card'ı getir
	card, err := s.cardRepo.FindByID(cardID)
	if err != nil {
		return fmt.Errorf("kart bulunamadı: %w", err)
	}

	if card.IsCompleted {
		return errors.New("kart zaten tamamlanmış")
	}

	// Tamamla
	card.Complete()

	err = s.cardRepo.Update(card)
	if err != nil {
		return fmt.Errorf("kart güncellenemedi: %w", err)
	}

	// TODO: Activity log ekle (CardCompleted event)

	return nil
}

// Reopen, tamamlanmış card'ı yeniden açar
func (s *CardService) Reopen(cardID, userID int64) error {
	// TODO: Yetki kontrolü

	// Card'ı getir
	card, err := s.cardRepo.FindByID(cardID)
	if err != nil {
		return fmt.Errorf("kart bulunamadı: %w", err)
	}

	if !card.IsCompleted {
		return errors.New("kart zaten açık")
	}

	// Yeniden aç
	card.Uncomplete()

	err = s.cardRepo.Update(card)
	if err != nil {
		return fmt.Errorf("kart güncellenemedi: %w", err)
	}

	// TODO: Activity log ekle (CardReopened event)

	return nil
}

// AssignUser, card'a kullanıcı atar
func (s *CardService) AssignUser(cardID, assigneeID, assignedBy int64) error {
	// TODO: Yetki kontrolü

	// Card'ı getir
	_, err := s.cardRepo.FindByID(cardID)
	if err != nil {
		return fmt.Errorf("kart bulunamadı: %w", err)
	}

	// TODO: assigneeID'nin geçerli bir kullanıcı olduğunu kontrol et

	// Ata
	err = s.cardRepo.AssignUser(cardID, assigneeID, assignedBy)
	if err != nil {
		return fmt.Errorf("kullanıcı atanamadı: %w", err)
	}

	// TODO: Activity log ekle (CardAssigned event)
	// TODO: Email notification gönder (queue ile)

	return nil
}

// UnassignUser, card'tan kullanıcıyı çıkarır
func (s *CardService) UnassignUser(cardID, assigneeID, userID int64) error {
	// TODO: Yetki kontrolü

	// Card'ı getir
	_, err := s.cardRepo.FindByID(cardID)
	if err != nil {
		return fmt.Errorf("kart bulunamadı: %w", err)
	}

	// Çıkar
	err = s.cardRepo.UnassignUser(cardID, assigneeID)
	if err != nil {
		return fmt.Errorf("kullanıcı çıkarılamadı: %w", err)
	}

	// TODO: Activity log ekle (CardUnassigned event)

	return nil
}

// AddLabel, card'a label ekler
func (s *CardService) AddLabel(cardID, labelID, userID int64) error {
	// TODO: Yetki kontrolü

	// Card'ı getir
	_, err := s.cardRepo.FindByID(cardID)
	if err != nil {
		return fmt.Errorf("kart bulunamadı: %w", err)
	}

	// TODO: labelID'nin geçerli olduğunu kontrol et

	// Ekle
	err = s.cardRepo.AddLabel(cardID, labelID)
	if err != nil {
		return fmt.Errorf("etiket eklenemedi: %w", err)
	}

	// TODO: Activity log ekle (LabelAdded event)

	return nil
}

// RemoveLabel, card'tan label çıkarır
func (s *CardService) RemoveLabel(cardID, labelID, userID int64) error {
	// TODO: Yetki kontrolü

	// Card'ı getir
	_, err := s.cardRepo.FindByID(cardID)
	if err != nil {
		return fmt.Errorf("kart bulunamadı: %w", err)
	}

	// Çıkar
	err = s.cardRepo.RemoveLabel(cardID, labelID)
	if err != nil {
		return fmt.Errorf("etiket çıkarılamadı: %w", err)
	}

	// TODO: Activity log ekle (LabelRemoved event)

	return nil
}

// GetAssignedCards, kullanıcıya atanmış kartları getirir
func (s *CardService) GetAssignedCards(userID int64) ([]models.Card, error) {
	cards, err := s.cardRepo.GetByAssignee(userID)
	if err != nil {
		return nil, fmt.Errorf("kartlar getirilemedi: %w", err)
	}

	// Her kart için ilişkili verileri yükle
	for i := range cards {
		cards[i].Assignees, _ = s.cardRepo.GetAssignees(cards[i].ID)
		cards[i].Labels, _ = s.cardRepo.GetLabels(cards[i].ID)
	}

	return cards, nil
}

// Search, board içinde card arar
func (s *CardService) Search(boardID int64, query string, userID int64) ([]models.Card, error) {
	// TODO: Yetki kontrolü (board'a erişim)

	return s.cardRepo.Search(boardID, query)
}
