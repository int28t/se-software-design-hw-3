package analyze

import (
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"

	"se-software-design-hw-3/internal/api"
	"se-software-design-hw-3/internal/remote"
)

type service struct {
	reports reports
	store   remote.Client
}

func New(dir, storeURL string, storeHTTP *http.Client) (http.Handler, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, fmt.Errorf("create report directory: %w", err)
	}
	analyze := service{reports: reports{dir: dir}, store: remote.New(storeURL, "store", storeHTTP)}
	mux := http.NewServeMux()
	mux.HandleFunc("PUT /reports/{id}", analyze.build)
	mux.HandleFunc("GET /reports/{id}", analyze.report)
	mux.HandleFunc("GET /assignments/{assignment_id}/reports", analyze.summary)
	return mux, nil
}

func (s service) build(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if !api.ValidID(id) {
		api.WriteProblem(w, http.StatusBadRequest, api.Problem{Code: "invalid_artifact_id", Message: "Invalid artifact ID."})
		return
	}
	var submission api.Submission
	body := http.MaxBytesReader(w, r.Body, 8192)
	if err := json.UnmarshalRead(body, &submission); err != nil || !submission.Valid() {
		api.WriteProblem(w, http.StatusBadRequest, api.Problem{Code: "invalid_submission", Message: "Invalid submission metadata."})
		return
	}
	data, failure := s.artifact(r.Context(), id)
	if failure != nil {
		failure.Write(w, r)
		return
	}
	success, details := check(submission.Filename, data)
	status := "failed"
	if success {
		status = "passed"
	}
	submission.SubmittedAt = submission.SubmittedAt.UTC()
	report := api.Report{
		SubmissionID: id, ArtifactID: id, Submission: submission, Status: status, Success: success, Details: details,
	}
	if err := r.Context().Err(); err != nil {
		return
	}
	if err := s.reports.save(report); err != nil {
		reportError(w, r, "save report", err)
		return
	}
	api.WriteJSON(w, http.StatusOK, report)
}

func (s service) artifact(ctx context.Context, id string) ([]byte, *remote.Failure) {
	response, failure := s.store.Open(ctx, http.MethodGet, "/artifacts/"+id, "", nil)
	if failure != nil {
		if failure.Status == http.StatusNotFound {
			failure.Status = http.StatusBadGateway
		}
		return nil, failure
	}
	defer response.Body.Close()
	data, err := io.ReadAll(io.LimitReader(response.Body, api.MaxArtifactSize+1))
	if err != nil {
		return nil, s.store.TransportFailure(err)
	}
	if len(data) > api.MaxArtifactSize {
		return nil, s.store.InvalidResponse(errors.New("artifact in Store exceeds the size limit"))
	}
	return data, nil
}

func (s service) report(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if !api.ValidID(id) {
		reportNotFound(w)
		return
	}
	report, err := s.reports.get(id)
	if errors.Is(err, os.ErrNotExist) {
		reportNotFound(w)
		return
	}
	if err != nil {
		reportError(w, r, "read report", err)
		return
	}
	api.WriteJSON(w, http.StatusOK, report)
}

func (s service) summary(w http.ResponseWriter, r *http.Request) {
	assignment := r.PathValue("assignment_id")
	if !api.ValidAssignment(assignment) {
		api.WriteProblem(w, http.StatusBadRequest, api.Problem{Code: "invalid_assignment", Message: "Invalid assignment ID."})
		return
	}
	summary, err := s.reports.summary(assignment)
	if err != nil {
		reportError(w, r, "read summary", err)
		return
	}
	api.WriteJSON(w, http.StatusOK, summary)
}

func reportNotFound(w http.ResponseWriter) {
	api.WriteProblem(w, http.StatusNotFound, api.Problem{Code: "report_not_found", Message: "Report not found."})
}

func reportError(w http.ResponseWriter, r *http.Request, action string, err error) {
	slog.ErrorContext(r.Context(), action, "error", err)
	api.WriteProblem(w, http.StatusInternalServerError, api.Problem{
		Code: "report_storage_failed", Message: "Could not access report storage.",
	})
}
