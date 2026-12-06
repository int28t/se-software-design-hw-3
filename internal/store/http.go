package store

import (
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"time"
	"uuid"

	"se-software-design-hw-3/internal/api"
	"se-software-design-hw-3/internal/diskfile"
)

type service struct {
	dir string
}

func New(dir string) (http.Handler, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, fmt.Errorf("create artifact directory: %w", err)
	}
	store := service{dir: dir}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /artifacts", store.save)
	mux.HandleFunc("GET /artifacts/{id}", store.download)
	return mux, nil
}

func (s service) save(w http.ResponseWriter, r *http.Request) {
	generated := uuid.NewV4()
	id := hex.EncodeToString(generated[:])
	size, err := diskfile.Write(s.dir, id, http.MaxBytesReader(w, r.Body, api.MaxArtifactSize))
	if err != nil {
		if _, tooLarge := errors.AsType[*http.MaxBytesError](err); tooLarge {
			api.WriteProblem(w, http.StatusRequestEntityTooLarge, api.Problem{
				Code: "artifact_too_large", Message: "Artifact exceeds the 10 MiB limit.",
			})
			return
		}
		slog.ErrorContext(r.Context(), "save artifact", "error", err)
		api.WriteProblem(w, http.StatusInternalServerError, api.Problem{
			Code: "artifact_write_failed", Message: "Could not save artifact.",
		})
		return
	}
	api.WriteJSON(w, http.StatusCreated, api.Artifact{ID: id, Size: size})
}

func (s service) download(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if !api.ValidID(id) {
		api.WriteProblem(w, http.StatusNotFound, api.Problem{Code: "artifact_not_found", Message: "Artifact not found."})
		return
	}
	file, err := os.Open(filepath.Join(s.dir, id))
	if errors.Is(err, os.ErrNotExist) {
		api.WriteProblem(w, http.StatusNotFound, api.Problem{Code: "artifact_not_found", Message: "Artifact not found."})
		return
	}
	if err != nil {
		slog.ErrorContext(r.Context(), "open artifact", "error", err)
		api.WriteProblem(w, http.StatusInternalServerError, api.Problem{
			Code: "artifact_read_failed", Message: "Could not read artifact.",
		})
		return
	}
	defer file.Close()
	w.Header().Set("Content-Type", "application/octet-stream")
	http.ServeContent(w, r, id, time.Time{}, file)
}
