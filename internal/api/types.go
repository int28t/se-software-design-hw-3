package api

import (
	"encoding/json/v2"
	"log/slog"
	"net/http"
	"strings"
)

const MaxArtifactSize = 10 * 1024 * 1024

type Artifact struct {
	ID   string `json:"artifact_id"`
	Size int64  `json:"size_bytes"`
}

type Problem struct {
	Code       string `json:"code"`
	Message    string `json:"message"`
	Service    string `json:"service,omitempty"`
	ArtifactID string `json:"artifact_id,omitempty"`
}

type ErrorResponse struct {
	Error Problem `json:"error"`
}

func ValidID(id string) bool {
	if len(id) != 32 {
		return false
	}
	for _, c := range id {
		if !strings.ContainsRune("0123456789abcdef", c) {
			return false
		}
	}
	return true
}

func WriteJSON(w http.ResponseWriter, status int, value any) {
	data, err := json.Marshal(value)
	if err != nil {
		slog.Error("encode HTTP response", "error", err)
		http.Error(w, "could not encode response", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if _, err := w.Write(data); err != nil {
		slog.Debug("write HTTP response", "error", err)
	}
}

func WriteProblem(w http.ResponseWriter, status int, problem Problem) {
	WriteJSON(w, status, ErrorResponse{Error: problem})
}
