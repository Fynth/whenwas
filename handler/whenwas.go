package handler

import (
	"encoding/json"
	"log"
	"net/http"
	"whenwas/service"
)

type WhenWasHandler struct {
	archiveService *service.ArchiveService
}

func NewWhenWasHandler(as *service.ArchiveService) *WhenWasHandler {
	return &WhenWasHandler{archiveService: as}
}

func (h *WhenWasHandler) Handle(w http.ResponseWriter, r *http.Request) {
	domain := r.URL.Query().Get("domain")
	if domain == "" {
		http.Error(w, "Параметр 'domain' обязателен", http.StatusBadRequest)
		return
	}
	date, err := h.archiveService.GetFirstAppearance(domain)
	if err != nil {
		log.Printf("Ошибка для домена %s: %v", domain, err)
		http.Error(w, "Не удалось найти сайт в архиве: "+err.Error(), http.StatusNotFound)
		return
	}
	response := map[string]interface{}{
		"domain":           domain,
		"first_appearance": date.Format("2006-01-02"),
		"timestamp":        date.Unix(),
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
