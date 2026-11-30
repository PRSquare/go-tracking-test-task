package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
)

type (
	RequestHandler struct {
		service *MainService
	}
)

func ServeHttp(h *RequestHandler, port int) {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", h.Health)
	mux.HandleFunc("POST /provider/source", h.ProvideSource)
	mux.HandleFunc("POST /import", h.Import)
	mux.HandleFunc("GET /units/{unit_id}", h.GetUnit)
	mux.HandleFunc("DELETE /units/{unit_id}", h.DeleteUnit)
	mux.HandleFunc("GET /summary", h.GetSummary)
	mux.HandleFunc("GET /stats", h.GetStats)

	log.Printf("server is listening on port %d...\n", port)
	if err := http.ListenAndServe(fmt.Sprintf(":%d", port), mux); err != nil {
		log.Panic("failed to start server")
	}
}

func NewRequestHandler(service *MainService) *RequestHandler {
	return &RequestHandler{
		service: service,
	}
}

func (h *RequestHandler) Health(w http.ResponseWriter, req *http.Request) {
	statusHealthyResponse := map[string]string{
		"status": "healthy",
	}

	if h.service == nil {
		http.Error(w, "internal service error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(statusHealthyResponse); err != nil {
		log.Println("failed to encode response")
		http.Error(w, "internal service error", http.StatusInternalServerError)
	}
}

func (h *RequestHandler) ProvideSource(w http.ResponseWriter, req *http.Request) {
	var data ProvideSourceRequest
	if err := json.NewDecoder(req.Body).Decode(&data); err != nil {
		http.Error(w, "invalid body", http.StatusBadRequest)
		return
	}

	newSource, err := h.service.SetSource(data.Url)

	switch err {
	case nil:
	case ErrProviderInvalidUrl:
		http.Error(w, "absolute URI or absolute path expected", http.StatusBadRequest)
		return
	default:
		log.Println(err)
		http.Error(w, "internal service error", http.StatusInternalServerError)
		return
	}

	respBody := map[string]string{
		"source": newSource,
	}

	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(respBody); err != nil {
		log.Println("failed to encode response")
		http.Error(w, "internal service error", http.StatusInternalServerError)
	}
}

func (h *RequestHandler) Import(w http.ResponseWriter, req *http.Request) {
	var data ImportRequest
	if err := json.NewDecoder(req.Body).Decode(&data); err != nil {
		http.Error(w, "invalid body", http.StatusBadRequest)
		return
	}

	importResult, err := h.service.Import(data)

	switch err {
	case nil:
	default:
		log.Println(err)
		http.Error(w, "internal service error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(importResult); err != nil {
		log.Println("failed to encode response")
		http.Error(w, "internal service error", http.StatusInternalServerError)
	}
}

func (h *RequestHandler) GetUnit(w http.ResponseWriter, req *http.Request) {
	unitId := req.PathValue("unit_id")
	if unitId == "" {
		http.Error(w, "not found", http.StatusNotFound)
	}
	unitData, err := h.service.GetUnit(unitId)
	switch err {
	case nil:
	case ErrServiceUnitNotFound:
		http.Error(w, "not found", http.StatusNotFound)
		return
	case ErrServiceTooManyRequests:
		http.Error(w, "not found", http.StatusTooManyRequests)
		return
	default:
		log.Println(err)
		http.Error(w, "internal service error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("X-Source", string(unitData.ReceivedFrom))

	if err := json.NewEncoder(w).Encode(unitData.Data); err != nil {
		log.Println("failed to encode response")
		http.Error(w, "internal service error", http.StatusInternalServerError)
	}
}

func (h *RequestHandler) DeleteUnit(w http.ResponseWriter, req *http.Request) {
	unitId := req.PathValue("unit_id")
	if unitId == "" {
		http.Error(w, "not found", http.StatusNotFound)
	}

	err := h.service.DeleteUnit(unitId)

	switch err {
	case nil:
	case ErrServiceUnitNotFound:
		http.Error(w, "not found", http.StatusNotFound)
		return
	default:
		log.Println(err)
		http.Error(w, "internal service error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	resp := map[string]bool{
		"deleted": true,
	}
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		log.Println("failed to encode response")
		http.Error(w, "internal service error", http.StatusInternalServerError)
	}
}

func (h *RequestHandler) GetSummary(w http.ResponseWriter, req *http.Request) {
	queryValues := req.URL.Query()
	paramQ, ok := queryValues["param"]
	if !ok || len(paramQ) == 0 {
		http.Error(w, "\"param\" not provided", http.StatusBadRequest)
		return
	}
	param := paramQ[0]

	fleetQ, ok := queryValues["fleet"]
	fleet := ""
	if ok && len(fleetQ) > 0 {
		fleet = fleetQ[0]
	}

	resp := h.service.Summary(param, fleet)

	if err := json.NewEncoder(w).Encode(resp); err != nil {
		log.Println("failed to encode response")
		http.Error(w, "internal service error", http.StatusInternalServerError)
	}
}

func (h *RequestHandler) GetStats(w http.ResponseWriter, req *http.Request) {
	resp := h.service.GetStats()

	if err := json.NewEncoder(w).Encode(resp); err != nil {
		log.Println("failed to encode response")
		http.Error(w, "internal service error", http.StatusInternalServerError)
	}
}
