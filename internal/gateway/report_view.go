package gateway

import (
	"bytes"
	"embed"
	"html/template"
	"log/slog"
	"net/http"

	"se-software-design-hw-3/internal/api"
)

//go:embed templates/reports.html
var reportTemplates embed.FS

var reportPage = template.Must(template.ParseFS(reportTemplates, "templates/reports.html"))

func (s service) reportView(w http.ResponseWriter, r *http.Request) {
	summary, failure := s.assignmentSummary(r)
	if failure != nil {
		failure.Write(w, r)
		return
	}
	var html bytes.Buffer
	if err := reportPage.Execute(&html, summary); err != nil {
		slog.ErrorContext(r.Context(), "render report view", "error", err)
		api.WriteProblem(w, http.StatusInternalServerError, api.Problem{
			Code: "view_render_failed", Message: "Could not render the report view.",
		})
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if _, err := html.WriteTo(w); err != nil {
		slog.DebugContext(r.Context(), "write report view", "error", err)
	}
}
