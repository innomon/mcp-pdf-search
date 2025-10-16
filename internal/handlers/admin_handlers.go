package handlers

import (
	"encoding/json"
	"net/http"

	"mcp-pdf-search/internal/database"
	"mcp-pdf-search/internal/models"
)

// AdminHandler is a handler for admin-facing functions.
type AdminHandler struct {
	db *database.DB
}

// NewAdminHandler creates a new AdminHandler.
func NewAdminHandler(db *database.DB) *AdminHandler {
	return &AdminHandler{db: db}
}

// BlacklistUser is the handler for the blacklistUser service.
func (h *AdminHandler) BlacklistUser(w http.ResponseWriter, r *http.Request) {
	var input models.BlacklistUserInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	// TODO: Implement blacklistUser logic.
	json.NewEncoder(w).Encode(models.BlacklistUserOutput{Success: true})
}

// ResetTokenQuota is the handler for the resetTokenQuota service.
func (h *AdminHandler) ResetTokenQuota(w http.ResponseWriter, r *http.Request) {
	var input models.ResetTokenQuotaInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	// TODO: Implement resetTokenQuota logic.
	json.NewEncoder(w).Encode(models.ResetTokenQuotaOutput{Success: true})
}

// ShowUsage is the handler for the showUsage service.
func (h *AdminHandler) ShowUsage(w http.ResponseWriter, r *http.Request) {
	var input models.ShowUsageInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	// TODO: Implement showUsage logic.
	json.NewEncoder(w).Encode(models.ShowUsageOutput{Usage: 0})
}

// ListUsers is the handler for the listUsers service.
func (h *AdminHandler) ListUsers(w http.ResponseWriter, r *http.Request) {
	// TODO: Implement listUsers logic.
	json.NewEncoder(w).Encode(models.ListUsersOutput{Users: []models.User{}})
}
