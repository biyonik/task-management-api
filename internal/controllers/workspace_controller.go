// -----------------------------------------------------------------------------
// Workspace Controller (THIN!)
// -----------------------------------------------------------------------------
// Sadece HTTP request/response handling yapar.
// Tüm business logic WorkspaceService'te.
// -----------------------------------------------------------------------------

package controllers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/biyonik/task-management-api/internal/http/response"
	"github.com/biyonik/task-management-api/internal/services"
	"github.com/biyonik/task-management-api/pkg/auth"
)

type WorkspaceController struct {
	workspaceService *services.WorkspaceService
}

func NewWorkspaceController(workspaceService *services.WorkspaceService) *WorkspaceController {
	return &WorkspaceController{
		workspaceService: workspaceService,
	}
}

// Create - POST /api/workspaces
func (ctrl *WorkspaceController) Create(w http.ResponseWriter, r *http.Request) {
	// 1. Auth kontrolü
	user, ok := r.Context().Value(auth.UserContextKey).(auth.User)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "Yetkilendirme gerekli")
		return
	}

	// 2. Request parse
	var req struct {
		Name        string `json:"name"`
		Description string `json:"description"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Geçersiz istek")
		return
	}

	// 3. Service çağır (tüm business logic burada)
	workspace, err := ctrl.workspaceService.Create(req.Name, req.Description, user.GetID())
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	// 4. Response döndür
	response.JSON(w, http.StatusCreated, map[string]interface{}{
		"success": true,
		"message": "Workspace başarıyla oluşturuldu",
		"data":    workspace,
	})
}

// Index - GET /api/workspaces
func (ctrl *WorkspaceController) Index(w http.ResponseWriter, r *http.Request) {
	// 1. Auth kontrolü
	user, ok := r.Context().Value(auth.UserContextKey).(auth.User)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "Yetkilendirme gerekli")
		return
	}

	// 2. Service çağır
	workspaces, err := ctrl.workspaceService.GetUserWorkspaces(user.GetID())
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Workspace'ler getirilemedi")
		return
	}

	// 3. Response döndür
	response.JSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"data":    workspaces,
	})
}

// Show - GET /api/workspaces/{id}
func (ctrl *WorkspaceController) Show(w http.ResponseWriter, r *http.Request) {
	// 1. Auth kontrolü
	user, ok := r.Context().Value(auth.UserContextKey).(auth.User)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "Yetkilendirme gerekli")
		return
	}

	// 2. URL parametresini parse et
	workspaceIDStr := r.URL.Query().Get("id")
	workspaceID, err := strconv.ParseInt(workspaceIDStr, 10, 64)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Geçersiz workspace ID")
		return
	}

	// 3. Service çağır (yetki kontrolü service'te)
	workspace, err := ctrl.workspaceService.GetByID(workspaceID, user.GetID())
	if err != nil {
		response.Error(w, http.StatusNotFound, err.Error())
		return
	}

	// 4. Response döndür
	response.JSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"data":    workspace,
	})
}

// Update - PUT /api/workspaces/{id}
func (ctrl *WorkspaceController) Update(w http.ResponseWriter, r *http.Request) {
	// 1. Auth kontrolü
	user, ok := r.Context().Value(auth.UserContextKey).(auth.User)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "Yetkilendirme gerekli")
		return
	}

	// 2. URL parametresini parse et
	workspaceIDStr := r.URL.Query().Get("id")
	workspaceID, err := strconv.ParseInt(workspaceIDStr, 10, 64)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Geçersiz workspace ID")
		return
	}

	// 3. Request parse
	var req struct {
		Name        string `json:"name"`
		Description string `json:"description"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Geçersiz istek")
		return
	}

	// 4. Service çağır (yetki kontrolü service'te)
	err = ctrl.workspaceService.Update(workspaceID, user.GetID(), req.Name, req.Description)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	// 5. Response döndür
	response.JSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"message": "Workspace başarıyla güncellendi",
	})
}

// Delete - DELETE /api/workspaces/{id}
func (ctrl *WorkspaceController) Delete(w http.ResponseWriter, r *http.Request) {
	// 1. Auth kontrolü
	user, ok := r.Context().Value(auth.UserContextKey).(auth.User)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "Yetkilendirme gerekli")
		return
	}

	// 2. URL parametresini parse et
	workspaceIDStr := r.URL.Query().Get("id")
	workspaceID, err := strconv.ParseInt(workspaceIDStr, 10, 64)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Geçersiz workspace ID")
		return
	}

	// 3. Service çağır (yetki kontrolü service'te)
	err = ctrl.workspaceService.Delete(workspaceID, user.GetID())
	if err != nil {
		response.Error(w, http.StatusForbidden, err.Error())
		return
	}

	// 4. Response döndür
	response.JSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"message": "Workspace başarıyla silindi",
	})
}

// AddMember - POST /api/workspaces/{id}/members
func (ctrl *WorkspaceController) AddMember(w http.ResponseWriter, r *http.Request) {
	// 1. Auth kontrolü
	user, ok := r.Context().Value(auth.UserContextKey).(auth.User)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "Yetkilendirme gerekli")
		return
	}

	// 2. URL parametresini parse et
	workspaceIDStr := r.URL.Query().Get("id")
	workspaceID, err := strconv.ParseInt(workspaceIDStr, 10, 64)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Geçersiz workspace ID")
		return
	}

	// 3. Request parse
	var req struct {
		UserID int64  `json:"user_id"`
		Role   string `json:"role"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Geçersiz istek")
		return
	}

	// 4. Service çağır
	err = ctrl.workspaceService.AddMember(workspaceID, user.GetID(), req.UserID, models.MemberRole(req.Role))
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	// 5. Response döndür
	response.JSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"message": "Üye başarıyla eklendi",
	})
}

// GetMembers - GET /api/workspaces/{id}/members
func (ctrl *WorkspaceController) GetMembers(w http.ResponseWriter, r *http.Request) {
	// 1. Auth kontrolü
	user, ok := r.Context().Value(auth.UserContextKey).(auth.User)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "Yetkilendirme gerekli")
		return
	}

	// 2. URL parametresini parse et
	workspaceIDStr := r.URL.Query().Get("id")
	workspaceID, err := strconv.ParseInt(workspaceIDStr, 10, 64)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Geçersiz workspace ID")
		return
	}

	// 3. Service çağır
	members, err := ctrl.workspaceService.GetMembers(workspaceID, user.GetID())
	if err != nil {
		response.Error(w, http.StatusForbidden, err.Error())
		return
	}

	// 4. Response döndür
	response.JSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"data":    members,
	})
}
