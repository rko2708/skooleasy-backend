package attendance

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
		{"id": "at1", "classLabel": "Grade 7-B", "mode": "Daily", "status": "pending", "summary": "Class teacher attendance not submitted yet.", "cutoffLabel": "Submit by 10:15 AM"},
		{"id": "at2", "classLabel": "Grade 8-A", "mode": "Period", "status": "pending", "summary": "Second period roster open for Mathematics.", "cutoffLabel": "Submit by 09:30 AM"},
	})
}

func (h Handler) Detail(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/v1/attendance/")

	write(w, map[string]any{
		"id":           id,
		"classLabel":   "Grade 7-B",
		"mode":         "Daily",
		"sessionLabel": "Tuesday · Morning attendance",
		"subject":      "Homeroom",
		"teacherNote":  "Class teacher should verify leave notes before final save.",
		"cutoffLabel":  "Submit by 10:15 AM",
		"students": []map[string]string{
			{"id": "s1", "name": "Riya Sharma", "rollNumber": "07B-01", "status": "Present"},
			{"id": "s2", "name": "Kabir Verma", "rollNumber": "07B-03", "status": "Absent"},
		},
	})
}

func (h Handler) Save(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/v1/attendance/")

	var payload map[string]any
	_ = json.NewDecoder(r.Body).Decode(&payload)

	write(w, map[string]any{
		"id":           id,
		"classLabel":   "Grade 7-B",
		"mode":         "Daily",
		"sessionLabel": "Tuesday · Morning attendance",
		"subject":      "Homeroom",
		"teacherNote":  "Attendance saved successfully.",
		"cutoffLabel":  "Saved at 10:02 AM",
		"students":     payload["students"],
	})
}

func write(w http.ResponseWriter, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(payload)
}
