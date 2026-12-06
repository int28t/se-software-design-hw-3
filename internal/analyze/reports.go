package analyze

import (
	"bytes"
	"cmp"
	"encoding/json/v2"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"se-software-design-hw-3/internal/api"
	"se-software-design-hw-3/internal/diskfile"
)

type reports struct {
	dir string
}

func (r reports) save(report api.Report) error {
	data, err := json.Marshal(report)
	if err != nil {
		return fmt.Errorf("encode report: %w", err)
	}
	_, err = diskfile.Write(r.dir, report.SubmissionID+".json", bytes.NewReader(data))
	return err
}

func (r reports) get(id string) (api.Report, error) {
	var report api.Report
	file, err := os.Open(filepath.Join(r.dir, id+".json"))
	if err != nil {
		return report, fmt.Errorf("open report: %w", err)
	}
	defer file.Close()
	if err := json.UnmarshalRead(file, &report); err != nil {
		return report, fmt.Errorf("decode report %s: %w", id, err)
	}
	return report, nil
}

func (r reports) summary(assignment string) (api.Summary, error) {
	result := api.Summary{AssignmentID: assignment, Reports: []api.Report{}}
	entries, err := os.ReadDir(r.dir)
	if err != nil {
		return result, fmt.Errorf("list reports: %w", err)
	}
	for _, entry := range entries {
		id, found := strings.CutSuffix(entry.Name(), ".json")
		if !found || !api.ValidID(id) || !entry.Type().IsRegular() {
			continue
		}
		report, err := r.get(id)
		if err != nil {
			return result, err
		}
		if report.AssignmentID != assignment {
			continue
		}
		result.Reports = append(result.Reports, report)
		if report.Success {
			result.Passed++
		} else {
			result.Failed++
		}
	}
	result.Total = len(result.Reports)
	slices.SortFunc(result.Reports, func(a, b api.Report) int {
		return cmp.Or(b.SubmittedAt.Compare(a.SubmittedAt), cmp.Compare(a.SubmissionID, b.SubmissionID))
	})
	return result, nil
}
