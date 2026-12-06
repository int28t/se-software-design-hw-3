package gateway

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"errors"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"se-software-design-hw-3/internal/analyze"
	"se-software-design-hw-3/internal/api"
	"se-software-design-hw-3/internal/store"
)

func TestSubmissionWorkflow(t *testing.T) {
	handler := completeGateway(t)
	const assignment = "ДЗ 3 + Go"
	for _, file := range []struct {
		name, data string
		success    bool
	}{
		{"решение.go", "package main\nfunc main() {}\n", true},
		{"пустой.go", "", false},
	} {
		response := serve(handler, uploadRequest(t, "Студент", assignment, file.name, file.data))
		var report api.Report
		err := json.Unmarshal(response.Body.Bytes(), &report)
		if response.Code != http.StatusCreated || err != nil || report.Success != file.success ||
			report.AssignmentID != assignment || report.Filename != file.name || !api.ValidID(report.SubmissionID) {
			t.Fatalf("submit: %d %s (%v)", response.Code, response.Body, err)
		}
		reportURL := "/submissions/" + report.SubmissionID + "/report"
		saved := serve(handler, httptest.NewRequest(http.MethodGet, reportURL, nil))
		var stored api.Report
		if err := json.Unmarshal(saved.Body.Bytes(), &stored); saved.Code != http.StatusOK || err != nil || stored != report {
			t.Fatalf("get saved report: %d %s (%v)", saved.Code, saved.Body, err)
		}
	}

	summaryURL := "/assignments/" + url.PathEscape(assignment) + "/reports"
	response := serve(handler, httptest.NewRequest(http.MethodGet, summaryURL, nil))
	var summary api.Summary
	if err := json.Unmarshal(response.Body.Bytes(), &summary); response.Code != http.StatusOK || err != nil ||
		summary.Total != 2 || summary.Passed != 1 || summary.Failed != 1 || len(summary.Reports) != 2 {
		t.Fatalf("summary: %d %s (%v)", response.Code, response.Body, err)
	}
	missing := serve(handler, httptest.NewRequest(http.MethodGet, "/submissions/"+strings.Repeat("0", 32)+"/report", nil))
	if missing.Code != http.StatusNotFound {
		t.Fatalf("missing report: %d %s", missing.Code, missing.Body)
	}
}

func TestInvalidSubmissionSkipsStore(t *testing.T) {
	unexpected := &http.Client{Transport: transportFunc(func(*http.Request) (*http.Response, error) {
		t.Error("unexpected upstream request")
		return nil, errors.New("unexpected request")
	})}
	handler := New("http://store", "http://analyze", unexpected, unexpected)
	for _, tt := range []struct {
		name, data string
		want       int
	}{
		{"", "package main", http.StatusBadRequest},
		{"main.go", strings.Repeat("x", api.MaxArtifactSize+1), http.StatusRequestEntityTooLarge},
	} {
		response := serve(handler, uploadRequest(t, "student", "hw", tt.name, tt.data))
		if response.Code != tt.want {
			t.Fatalf("submit invalid file: got %d, want %d", response.Code, tt.want)
		}
	}
}

func TestGatewayReportsUpstreamFailures(t *testing.T) {
	for _, tt := range []struct {
		name, service, code string
		failure             error
		status              int
	}{
		{"store down", "store", "upstream_unavailable", errors.New("offline"), http.StatusBadGateway},
		{"analyze down", "analyze", "upstream_unavailable", errors.New("offline"), http.StatusBadGateway},
		{"analyze timeout", "analyze", "upstream_timeout", context.DeadlineExceeded, http.StatusGatewayTimeout},
	} {
		t.Run(tt.name, func(t *testing.T) {
			stored, err := store.New(t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			storeClient := handlerClient(stored)
			if tt.service == "store" {
				storeClient = failingClient(tt.failure)
			}
			analyzeClient := &http.Client{Transport: transportFunc(func(*http.Request) (*http.Response, error) {
				if tt.service == "store" {
					t.Error("Analyze must not run when Store failed")
				}
				return nil, tt.failure
			})}
			handler := New("http://store", "http://analyze", storeClient, analyzeClient)
			response := serve(handler, uploadRequest(t, "student", "hw", "main.go", "package main"))
			var body api.ErrorResponse
			if err := json.Unmarshal(response.Body.Bytes(), &body); response.Code != tt.status || err != nil ||
				body.Error.Code != tt.code || body.Error.Service != tt.service {
				t.Fatalf("failure: %d %s (%v)", response.Code, response.Body, err)
			}
			if tt.service == "analyze" {
				artifact := serve(stored, httptest.NewRequest(http.MethodGet, "/artifacts/"+body.Error.ArtifactID, nil))
				if artifact.Code != http.StatusOK || artifact.Body.String() != "package main" {
					t.Fatalf("download retained artifact: %d %q", artifact.Code, artifact.Body)
				}
			}
		})
	}
}

func TestClientCancellationReachesStore(t *testing.T) {
	started := make(chan struct{})
	storeClient := &http.Client{Transport: transportFunc(func(r *http.Request) (*http.Response, error) {
		close(started)
		<-r.Context().Done()
		return nil, r.Context().Err()
	})}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	handler := New("http://store", "http://analyze", storeClient, failingClient(errors.New("unexpected analyze request")))
	request := uploadRequest(t, "student", "hw", "main.go", "package main").WithContext(ctx)
	finished := make(chan struct{})
	go func() {
		defer close(finished)
		serve(handler, request)
	}()
	select {
	case <-started:
	case <-time.After(2 * time.Second):
		t.Fatal("Store request did not start")
	}
	cancel()
	select {
	case <-finished:
	case <-time.After(2 * time.Second):
		t.Fatal("Store request did not receive cancellation")
	}
}

type transportFunc func(*http.Request) (*http.Response, error)

func (transport transportFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return transport(r)
}

func handlerClient(handler http.Handler) *http.Client {
	return &http.Client{Transport: transportFunc(func(request *http.Request) (*http.Response, error) {
		if request.Body != nil {
			defer request.Body.Close()
		}
		return serve(handler, request).Result(), nil
	})}
}

func failingClient(err error) *http.Client {
	return &http.Client{Transport: transportFunc(func(*http.Request) (*http.Response, error) {
		return nil, err
	})}
}

func completeGateway(t *testing.T) http.Handler {
	t.Helper()
	storeHandler, err := store.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	storeClient := handlerClient(storeHandler)
	analyzeHandler, err := analyze.New(t.TempDir(), "http://store", storeClient)
	if err != nil {
		t.Fatal(err)
	}
	return New("http://store", "http://analyze", storeClient, handlerClient(analyzeHandler))
}

func serve(handler http.Handler, request *http.Request) *httptest.ResponseRecorder {
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	return response
}

func uploadRequest(t *testing.T, student, assignment, filename, data string) *http.Request {
	t.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	if err := writer.WriteField("student", student); err != nil {
		t.Fatal(err)
	}
	if err := writer.WriteField("assignment_id", assignment); err != nil {
		t.Fatal(err)
	}
	part, err := writer.CreateFormFile("file", filename)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := part.Write([]byte(data)); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest(http.MethodPost, "/submissions", &body)
	request.Header.Set("Content-Type", writer.FormDataContentType())
	return request
}
