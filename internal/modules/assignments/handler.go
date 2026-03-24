package assignments

import (
	"encoding/json"
	"net/http"
	"strings"
)

type Handler struct{}

func NewHandler() Handler {
	return Handler{}
}

func (h Handler) List(w http.ResponseWriter, r *http.Request) {
	write(w, []map[string]string{
		{"id": "a1", "title": "Fractions practice sheet", "classLabel": "Grade 7-B", "dueLabel": "Due today, 4:00 PM", "submissions": "23 of 31 submitted", "status": "review"},
		{"id": "a2", "title": "Linear equations quiz prep", "classLabel": "Grade 8-A", "dueLabel": "Schedule for tomorrow", "submissions": "Draft ready", "status": "draft"},
	})
}

func (h Handler) Detail(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/v1/assignments/")
	id = strings.TrimSuffix(id, "/")
	if strings.Contains(id, "/submissions/") {
		h.UpdateSubmissionReview(w, r)
		return
	}

	write(w, map[string]any{
		"id":                 id,
		"title":              "Fractions practice sheet",
		"classLabel":         "Grade 7-B",
		"subject":            "Mathematics",
		"dueLabel":           "Due today, 4:00 PM",
		"instructions":       "Complete questions 1 to 12 and upload a PDF or clear notebook images.",
		"attachmentLabel":    "worksheet-fractions-set-3.pdf",
		"status":             "review",
		"submissionsSummary": "1 of 3 reviewed",
		"submissions": []map[string]string{
			{"id": "sub1", "studentName": "Riya Sharma", "submittedAt": "Submitted at 1:12 PM", "reviewStatus": "Reviewed", "attachmentLabel": "riya-fractions.pdf", "scoreLabel": "8 / 10"},
			{"id": "sub2", "studentName": "Aarav Patel", "submittedAt": "Submitted at 2:05 PM", "reviewStatus": "Pending Review", "attachmentLabel": "aarav-notebook.jpg", "scoreLabel": "Not graded"},
		},
	})
}

func (h Handler) Create(w http.ResponseWriter, r *http.Request) {
	var payload map[string]any
	_ = json.NewDecoder(r.Body).Decode(&payload)

	write(w, map[string]any{
		"id":                 "a-new",
		"title":              payload["title"],
		"classLabel":         payload["classLabel"],
		"subject":            payload["subject"],
		"dueLabel":           payload["dueLabel"],
		"instructions":       payload["instructions"],
		"attachmentLabel":    payload["attachmentLabel"],
		"status":             "draft",
		"submissionsSummary": "Draft ready",
		"submissions":        []map[string]string{},
	})
}

func (h Handler) UpdateSubmissionReview(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(strings.TrimPrefix(r.URL.Path, "/v1/assignments/"), "/")
	assignmentID := ""
	if len(parts) > 0 {
		assignmentID = parts[0]
	}

	var payload map[string]any
	_ = json.NewDecoder(r.Body).Decode(&payload)

	write(w, map[string]any{
		"id":                 assignmentID,
		"title":              "Fractions practice sheet",
		"classLabel":         "Grade 7-B",
		"subject":            "Mathematics",
		"dueLabel":           "Due today, 4:00 PM",
		"instructions":       "Complete questions 1 to 12 and upload a PDF or clear notebook images.",
		"attachmentLabel":    "worksheet-fractions-set-3.pdf",
		"status":             "review",
		"submissionsSummary": "2 of 3 reviewed",
		"submissions": []map[string]any{
			{"id": "sub1", "studentName": "Riya Sharma", "submittedAt": "Submitted at 1:12 PM", "reviewStatus": "Reviewed", "attachmentLabel": "riya-fractions.pdf", "scoreLabel": "8 / 10"},
			{"id": "sub2", "studentName": "Aarav Patel", "submittedAt": "Submitted at 2:05 PM", "reviewStatus": payload["reviewStatus"], "attachmentLabel": "aarav-notebook.jpg", "scoreLabel": "Not graded"},
		},
	})
}

func write(w http.ResponseWriter, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(payload)
}
