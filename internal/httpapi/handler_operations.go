package httpapi

import (
	"encoding/json"
	"errors"
	"github.com/go-chi/chi/v5"
	"net/http"
	"transitmesh/internal/operations"
)

func (s *Server) operationsToken(r *http.Request) string {
	token := r.Header.Get("Authorization")
	if len(token) >= 7 && token[:7] == "Bearer " {
		return token[7:]
	}
	return token
}
func (s *Server) operationsError(w http.ResponseWriter, err error) {
	status := http.StatusBadRequest
	if errors.Is(err, operations.ErrNotFound) {
		status = http.StatusNotFound
	}
	if err.Error() == "forbidden" {
		status = http.StatusForbidden
	}
	http.Error(w, `{"code":"operations_request_failed","message":"`+err.Error()+`"}`, status)
}
func (s *Server) CreateOperationsStation(w http.ResponseWriter, r *http.Request) {
	var v operations.Station
	if json.NewDecoder(r.Body).Decode(&v) != nil {
		http.Error(w, "invalid JSON", 400)
		return
	}
	out, err := s.operationsSvc.CreateStation(r.Context(), s.operationsToken(r), v)
	if err != nil {
		s.operationsError(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(out)
}
func (s *Server) ListOperationsStations(w http.ResponseWriter, r *http.Request) {
	items, total, err := s.store.ListStations(r.Context(), 20, 0)
	if err != nil {
		s.operationsError(w, err)
		return
	}
	_ = json.NewEncoder(w).Encode(map[string]any{"items": items, "total": total})
}
func (s *Server) ReportOperationsHazard(w http.ResponseWriter, r *http.Request) {
	var v operations.Hazard
	if json.NewDecoder(r.Body).Decode(&v) != nil {
		http.Error(w, "invalid JSON", 400)
		return
	}
	out, err := s.operationsSvc.ReportHazard(r.Context(), s.operationsToken(r), v)
	if err != nil {
		s.operationsError(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(out)
}
func (s *Server) AssignOperationsHazard(w http.ResponseWriter, r *http.Request) {
	var v struct {
		OperatorID string `json:"operator_id"`
	}
	_ = json.NewDecoder(r.Body).Decode(&v)
	err := s.operationsSvc.AssignHazard(r.Context(), s.operationsToken(r), chi.URLParam(r, "id"), v.OperatorID)
	if err != nil {
		s.operationsError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
func (s *Server) RectifyOperationsHazard(w http.ResponseWriter, r *http.Request) {
	var v struct {
		Evidence string `json:"evidence"`
	}
	_ = json.NewDecoder(r.Body).Decode(&v)
	err := s.operationsSvc.RectifyHazard(r.Context(), s.operationsToken(r), chi.URLParam(r, "id"), v.Evidence)
	if err != nil {
		s.operationsError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
func (s *Server) VerifyOperationsHazard(w http.ResponseWriter, r *http.Request) {
	var v struct {
		Evidence string `json:"evidence"`
	}
	_ = json.NewDecoder(r.Body).Decode(&v)
	err := s.operationsSvc.VerifyHazard(r.Context(), s.operationsToken(r), chi.URLParam(r, "id"), v.Evidence)
	if err != nil {
		s.operationsError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
