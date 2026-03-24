package teacher

import (
	"encoding/json"
	"net/http"
)

type Handler struct{}

func NewHandler() Handler {
	return Handler{}
}

func (h Handler) Me(w http.ResponseWriter, r *http.Request) {
	write(w, map[string]any{
		"id":         "teacher-101",
		"name":       "Ananya Mehta",
		"role":       "Class Teacher",
		"department": "Mathematics",
		"school":     "SkoolEasy Public School",
		"homeroom":   "Grade 7 - B",
	})
}

func (h Handler) DashboardStats(w http.ResponseWriter, r *http.Request) {
	write(w, []map[string]string{
		{"label": "Classes today", "value": "6", "helper": "1 substitution added"},
		{"label": "Attendance pending", "value": "2", "helper": "7-B and 8-A"},
		{"label": "Assignments to review", "value": "14", "helper": "Across 3 sections"},
	})
}

func (h Handler) TodayTimetable(w http.ResponseWriter, r *http.Request) {
	write(w, []map[string]string{
		{"id": "s1", "subject": "Mathematics", "classLabel": "Grade 7-B", "time": "08:30 - 09:15", "room": "Room 204", "status": "completed"},
		{"id": "s2", "subject": "Mathematics", "classLabel": "Grade 8-A", "time": "09:20 - 10:05", "room": "Room 207", "status": "up-next"},
	})
}

func (h Handler) Classes(w http.ResponseWriter, r *http.Request) {
	write(w, []map[string]any{
		{"id": "c1", "classLabel": "Grade 7-B", "role": "Class Teacher", "strength": 31, "attendance": "29 present", "pendingFlags": []string{"2 leave requests", "1 parent callback"}},
		{"id": "c2", "classLabel": "Grade 8-A", "role": "Teacher", "strength": 34, "attendance": "Attendance pending", "pendingFlags": []string{"3 missing submissions"}},
	})
}

func (h Handler) StudentSupport(w http.ResponseWriter, r *http.Request) {
	write(w, []map[string]string{
		{"id": "ss1", "title": "Low attendance watchlist", "detail": "3 students in Grade 7-B are below 75%."},
		{"id": "ss2", "title": "Parents awaiting updates", "detail": "2 guardians are waiting on follow-up notes."},
	})
}

func (h Handler) AttendanceInsights(w http.ResponseWriter, r *http.Request) {
	write(w, []map[string]string{
		{"id": "ai1", "title": "Below-threshold attendance", "detail": "3 students in Grade 7-B have dropped below 75% this month."},
		{"id": "ai2", "title": "Leave approvals waiting", "detail": "2 parent leave notes are awaiting class teacher review."},
	})
}

func (h Handler) Notices(w http.ResponseWriter, r *http.Request) {
	write(w, []map[string]string{
		{"id": "n1", "title": "PTM scheduling opens this Friday", "detail": "Class teachers should publish 5 available slots before 2:00 PM."},
		{"id": "n2", "title": "Mid-term marks freeze on 28 March", "detail": "Subject teachers must finalize marks and remarks before the cut-off."},
	})
}

func write(w http.ResponseWriter, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(payload)
}
