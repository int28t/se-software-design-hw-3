package gateway

import (
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"

	"se-software-design-hw-3/internal/api"
	"se-software-design-hw-3/internal/remote"
)

type service struct {
	store   remote.Client
	analyze remote.Client
}

func New(storeURL, analyzeURL string, storeHTTP, analyzeHTTP *http.Client) http.Handler {
	gateway := service{
		store:   remote.New(storeURL, "store", storeHTTP),
		analyze: remote.New(analyzeURL, "analyze", analyzeHTTP),
	}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /submissions", gateway.submit)
	mux.HandleFunc("GET /submissions/{id}/report", gateway.report)
	mux.HandleFunc("GET /assignments/{assignment_id}/reports", gateway.summary)
	mux.HandleFunc("GET /assignments/{assignment_id}/reports/view", gateway.reportView)
	return mux
}

func (s service) submit(w http.ResponseWriter, r *http.Request) {
	const formOverhead = 64 * 1024
	r.Body = http.MaxBytesReader(w, r.Body, api.MaxArtifactSize+formOverhead)
	if err := r.ParseMultipartForm(1 << 20); err != nil {
		if _, tooLarge := errors.AsType[*http.MaxBytesError](err); tooLarge {
			uploadTooLarge(w)
			return
		}
		invalidSubmission(w)
		return
	}
	form := r.MultipartForm
	defer func() {
		if err := form.RemoveAll(); err != nil {
			slog.WarnContext(r.Context(), "remove temporary upload", "error", err)
		}
	}()

	students, assignments, files := form.Value["student"], form.Value["assignment_id"], form.File["file"]
	if len(form.Value) != 2 || len(form.File) != 1 || len(students) != 1 || len(assignments) != 1 || len(files) != 1 {
		invalidSubmission(w)
		return
	}
	fileHeader := files[0]
	submission := api.Submission{
		Student:      strings.TrimSpace(students[0]),
		AssignmentID: strings.TrimSpace(assignments[0]),
		Filename:     fileHeader.Filename,
		SubmittedAt:  time.Now().UTC(),
	}
	if !submission.Valid() {
		invalidSubmission(w)
		return
	}
	if fileHeader.Size > api.MaxArtifactSize {
		uploadTooLarge(w)
		return
	}
	file, err := fileHeader.Open()
	if err != nil {
		slog.ErrorContext(r.Context(), "open submitted file", "error", err)
		api.WriteProblem(w, http.StatusInternalServerError, api.Problem{
			Code: "upload_read_failed", Message: "Could not read the uploaded file.",
		})
		return
	}
	defer file.Close()

	response, failure := s.store.Open(r.Context(), http.MethodPost, "/artifacts", "application/octet-stream", file)
	if failure != nil {
		failure.Write(w, r)
		return
	}
	artifact, failure := s.readArtifact(response, fileHeader.Size)
	if failure != nil {
		failure.Write(w, r)
		return
	}

	var report api.Report
	failure = s.analyze.JSON(r.Context(), http.MethodPut, "/reports/"+artifact.ID, submission, &report)
	if failure != nil {
		failure.Problem.ArtifactID = artifact.ID
		failure.Write(w, r)
		return
	}
	api.WriteJSON(w, http.StatusCreated, report)
}

func (s service) report(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if !api.ValidID(id) {
		api.WriteProblem(w, http.StatusNotFound, api.Problem{Code: "report_not_found", Message: "Report not found."})
		return
	}
	var report api.Report
	if failure := s.analyze.JSON(r.Context(), http.MethodGet, "/reports/"+id, nil, &report); failure != nil {
		failure.Write(w, r)
		return
	}
	api.WriteJSON(w, http.StatusOK, report)
}

func (s service) summary(w http.ResponseWriter, r *http.Request) {
	summary, failure := s.assignmentSummary(r)
	if failure != nil {
		failure.Write(w, r)
		return
	}
	api.WriteJSON(w, http.StatusOK, summary)
}

func (s service) assignmentSummary(r *http.Request) (api.Summary, *remote.Failure) {
	var summary api.Summary
	assignment := r.PathValue("assignment_id")
	if !api.ValidAssignment(assignment) {
		return summary, &remote.Failure{
			Status:  http.StatusBadRequest,
			Problem: api.Problem{Code: "invalid_assignment", Message: "Invalid assignment ID."},
		}
	}
	path := "/assignments/" + url.PathEscape(assignment) + "/reports"
	failure := s.analyze.JSON(r.Context(), http.MethodGet, path, nil, &summary)
	return summary, failure
}

func invalidSubmission(w http.ResponseWriter) {
	api.WriteProblem(w, http.StatusBadRequest, api.Problem{
		Code: "invalid_submission", Message: "Send student, assignment_id and one named file as multipart form data.",
	})
}

func uploadTooLarge(w http.ResponseWriter) {
	api.WriteProblem(w, http.StatusRequestEntityTooLarge, api.Problem{
		Code: "artifact_too_large", Message: "Artifact exceeds the 10 MiB limit.",
	})
}
