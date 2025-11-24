// -----------------------------------------------------------------------------
// Workspace Service
// -----------------------------------------------------------------------------
// Workspace business logic katmanı.
// Controller'ları thin tutmak için tüm iş mantığı burada.
// -----------------------------------------------------------------------------

package services

import (
	"errors"
	"fmt"

	"github.com/biyonik/task-management-api/internal/models"
	"github.com/biyonik/task-management-api/internal/repositories"
)

type WorkspaceService struct {
	workspaceRepo *repositories.WorkspaceRepository
}

func NewWorkspaceService(workspaceRepo *repositories.WorkspaceRepository) *WorkspaceService {
	return &WorkspaceService{
		workspaceRepo: workspaceRepo,
	}
}

// Create, yeni workspace oluşturur ve owner'ı otomatik ekler
func (s *WorkspaceService) Create(name, description string, ownerID int64) (*models.Workspace, error) {
	// Validation
	if name == "" {
		return nil, errors.New("workspace adı boş olamaz")
	}

	// Workspace oluştur
	workspace := &models.Workspace{
		Name:        name,
		Description: description,
		OwnerID:     ownerID,
		IsActive:    true,
	}

	workspaceID, err := s.workspaceRepo.Create(workspace)
	if err != nil {
		return nil, fmt.Errorf("workspace oluşturulamadı: %w", err)
	}

	workspace.ID = workspaceID

	// Owner'ı otomatik üye olarak ekle
	err = s.workspaceRepo.AddMember(workspaceID, ownerID, models.MemberRoleOwner)
	if err != nil {
		return nil, fmt.Errorf("owner üye olarak eklenemedi: %w", err)
	}

	return workspace, nil
}

// GetByID, workspace'i getirir ve kullanıcının erişim yetkisini kontrol eder
func (s *WorkspaceService) GetByID(workspaceID, userID int64) (*models.Workspace, error) {
	// Workspace'i getir
	workspace, err := s.workspaceRepo.FindByID(workspaceID)
	if err != nil {
		return nil, fmt.Errorf("workspace bulunamadı: %w", err)
	}

	// Kullanıcının erişim yetkisi var mı kontrol et
	hasAccess, err := s.HasAccess(workspaceID, userID)
	if err != nil {
		return nil, err
	}

	if !hasAccess {
		return nil, errors.New("bu workspace'e erişim yetkiniz yok")
	}

	return workspace, nil
}

// GetUserWorkspaces, kullanıcının tüm workspace'lerini getirir
func (s *WorkspaceService) GetUserWorkspaces(userID int64) ([]models.Workspace, error) {
	return s.workspaceRepo.GetByUser(userID)
}

// Update, workspace'i günceller (yetki kontrolü ile)
func (s *WorkspaceService) Update(workspaceID, userID int64, name, description string) error {
	// Yetki kontrolü
	canManage, err := s.CanManage(workspaceID, userID)
	if err != nil {
		return err
	}

	if !canManage {
		return errors.New("bu workspace'i güncelleme yetkiniz yok")
	}

	// Workspace'i getir
	workspace, err := s.workspaceRepo.FindByID(workspaceID)
	if err != nil {
		return fmt.Errorf("workspace bulunamadı: %w", err)
	}

	// Güncelle
	workspace.Name = name
	workspace.Description = description

	return s.workspaceRepo.Update(workspace)
}

// Delete, workspace'i siler (sadece owner silebilir)
func (s *WorkspaceService) Delete(workspaceID, userID int64) error {
	// Workspace'i getir
	workspace, err := s.workspaceRepo.FindByID(workspaceID)
	if err != nil {
		return fmt.Errorf("workspace bulunamadı: %w", err)
	}

	// Sadece owner silebilir
	if !workspace.IsOwner(userID) {
		return errors.New("sadece workspace owner'ı silebilir")
	}

	return s.workspaceRepo.Delete(workspaceID)
}

// AddMember, workspace'e yeni üye ekler (admin/owner yetkisi gerekir)
func (s *WorkspaceService) AddMember(workspaceID, userID, newMemberID int64, role models.MemberRole) error {
	// Yetki kontrolü
	canManage, err := s.CanManage(workspaceID, userID)
	if err != nil {
		return err
	}

	if !canManage {
		return errors.New("üye ekleme yetkiniz yok")
	}

	// Zaten üye mi kontrol et
	isMember, err := s.workspaceRepo.IsMember(workspaceID, newMemberID)
	if err != nil {
		return err
	}

	if isMember {
		return errors.New("kullanıcı zaten bu workspace'in üyesi")
	}

	// Üye ekle
	return s.workspaceRepo.AddMember(workspaceID, newMemberID, role)
}

// RemoveMember, workspace'ten üye çıkarır
func (s *WorkspaceService) RemoveMember(workspaceID, userID, memberID int64) error {
	// Yetki kontrolü
	canManage, err := s.CanManage(workspaceID, userID)
	if err != nil {
		return err
	}

	if !canManage {
		return errors.New("üye çıkarma yetkiniz yok")
	}

	// Workspace'i getir
	workspace, err := s.workspaceRepo.FindByID(workspaceID)
	if err != nil {
		return err
	}

	// Owner kendini çıkaramaz
	if workspace.IsOwner(memberID) {
		return errors.New("workspace owner'ı çıkarılamaz")
	}

	// Üye çıkar
	return s.workspaceRepo.RemoveMember(workspaceID, memberID)
}

// GetMembers, workspace üyelerini getirir
func (s *WorkspaceService) GetMembers(workspaceID, userID int64) ([]models.WorkspaceMember, error) {
	// Kullanıcının erişim yetkisi var mı kontrol et
	hasAccess, err := s.HasAccess(workspaceID, userID)
	if err != nil {
		return nil, err
	}

	if !hasAccess {
		return nil, errors.New("bu workspace'e erişim yetkiniz yok")
	}

	return s.workspaceRepo.GetMembers(workspaceID)
}

// HasAccess, kullanıcının workspace'e erişim yetkisi olup olmadığını kontrol eder
func (s *WorkspaceService) HasAccess(workspaceID, userID int64) (bool, error) {
	// Owner mı kontrol et
	workspace, err := s.workspaceRepo.FindByID(workspaceID)
	if err != nil {
		return false, err
	}

	if workspace.IsOwner(userID) {
		return true, nil
	}

	// Üye mi kontrol et
	return s.workspaceRepo.IsMember(workspaceID, userID)
}

// CanManage, kullanıcının workspace'i yönetip yönetemeyeceğini kontrol eder
func (s *WorkspaceService) CanManage(workspaceID, userID int64) (bool, error) {
	// Owner mı kontrol et
	workspace, err := s.workspaceRepo.FindByID(workspaceID)
	if err != nil {
		return false, err
	}

	if workspace.IsOwner(userID) {
		return true, nil
	}

	// Admin mi kontrol et
	role, err := s.workspaceRepo.GetMemberRole(workspaceID, userID)
	if err != nil {
		return false, err
	}

	if role == nil {
		return false, nil
	}

	return *role == models.MemberRoleAdmin, nil
}
