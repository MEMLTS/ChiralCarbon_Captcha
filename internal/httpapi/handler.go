package httpapi

import (
	"encoding/json"
	"log"
	"net/http"

	"chiralcarboncaptcha/internal/captcha"
)

type Handler struct {
	service *captcha.Service
}

func NewHandler(service *captcha.Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("/captcha/chiralCarbon/getChiralCarbonCaptcha", h.getChiralCarbonCaptcha)
}

func (h *Handler) getChiralCarbonCaptcha(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, responseResult{
			Status:  false,
			Code:    http.StatusMethodNotAllowed,
			Message: "method not allowed",
			Data:    map[string]any{},
		})
		return
	}
	var query captcha.Query
	if err := json.NewDecoder(r.Body).Decode(&query); err != nil {
		writeJSON(w, http.StatusBadRequest, responseResult{
			Status:  false,
			Code:    http.StatusBadRequest,
			Message: "bad request",
			Data:    map[string]any{},
		})
		return
	}
	dto, err := h.service.GetChiralCarbonCaptcha(query)
	if err != nil {
		log.Printf("get chiral carbon captcha: %v", err)
		writeJSON(w, http.StatusInternalServerError, responseResult{
			Status:  false,
			Code:    http.StatusInternalServerError,
			Message: "error",
			Data:    map[string]any{},
		})
		return
	}
	writeJSON(w, http.StatusOK, responseResult{
		Status:  true,
		Code:    http.StatusOK,
		Message: "success",
		Data: map[string]any{
			"data": dto,
		},
	})
}

type responseResult struct {
	Status  bool           `json:"status"`
	Code    int            `json:"code"`
	Message string         `json:"message"`
	Data    map[string]any `json:"data"`
}

func writeJSON(w http.ResponseWriter, status int, body responseResult) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}
