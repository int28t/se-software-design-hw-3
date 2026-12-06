package api

import (
	"strings"
	"time"
	"unicode/utf8"
)

type Submission struct {
	Student      string    `json:"student"`
	AssignmentID string    `json:"assignment_id"`
	Filename     string    `json:"filename"`
	SubmittedAt  time.Time `json:"submitted_at"`
}

func (s Submission) Valid() bool {
	return validText(s.Student, 256) && ValidAssignment(s.AssignmentID) &&
		validText(s.Filename, 255) && !s.SubmittedAt.IsZero()
}

func ValidAssignment(id string) bool {
	return validText(id, 128) && id != "." && id != ".." && !strings.ContainsRune(id, '/')
}

func validText(text string, limit int) bool {
	return len(text) <= limit && utf8.ValidString(text) &&
		strings.TrimSpace(text) != "" && !strings.ContainsRune(text, 0)
}

type Report struct {
	SubmissionID string `json:"submission_id"`
	ArtifactID   string `json:"artifact_id"`
	Submission
	Status  string `json:"status"`
	Success bool   `json:"success"`
	Details string `json:"details"`
}

type Summary struct {
	AssignmentID string   `json:"assignment_id"`
	Reports      []Report `json:"reports"`
	Total        int      `json:"total"`
	Passed       int      `json:"passed"`
	Failed       int      `json:"failed"`
}
