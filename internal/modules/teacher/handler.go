package teacher

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"time"

	"github.com/skooleasy/skooleasy-backend/internal/middleware"
	"github.com/skooleasy/skooleasy-backend/internal/platform/database"
)

type Handler struct {
	db *database.DB
}

func NewHandler(db *database.DB) Handler {
	return Handler{db: db}
}

func (h Handler) Me(w http.ResponseWriter, r *http.Request) {
	conn, err := h.db.Conn()
	if err != nil {
		http.Error(w, `{"error":"database unavailable"}`, http.StatusServiceUnavailable)
		return
	}

	identity, ok := middleware.IdentityFromContext(r.Context())
	if !ok {
		http.Error(w, `{"error":"missing teacher identity"}`, http.StatusUnauthorized)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	var result struct {
		ID         string `json:"id"`
		Name       string `json:"name"`
		Role       string `json:"role"`
		Department string `json:"department"`
		School     string `json:"school"`
		Homeroom   string `json:"homeroom"`
	}

	err = conn.QueryRowContext(ctx, `
		SELECT t.id, t.full_name, t.role, t.department, s.name, t.homeroom_label
		FROM teachers t
		JOIN schools s ON s.id = t.school_id
		WHERE t.id = $1
	`, identity.TeacherID).Scan(
		&result.ID,
		&result.Name,
		&result.Role,
		&result.Department,
		&result.School,
		&result.Homeroom,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			http.Error(w, `{"error":"teacher not found"}`, http.StatusNotFound)
			return
		}

		http.Error(w, `{"error":"failed to load profile"}`, http.StatusInternalServerError)
		return
	}

	write(w, result)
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
	conn, err := h.db.Conn()
	if err != nil {
		http.Error(w, `{"error":"database unavailable"}`, http.StatusServiceUnavailable)
		return
	}

	identity, ok := middleware.IdentityFromContext(r.Context())
	if !ok {
		http.Error(w, `{"error":"missing teacher identity"}`, http.StatusUnauthorized)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	rows, err := conn.QueryContext(ctx, `
		SELECT DISTINCT c.id, c.label, c.strength,
			CASE WHEN c.class_teacher_id = $1 THEN 'Class Teacher' ELSE 'Teacher' END AS role
		FROM classes c
		LEFT JOIN timetable_entries te ON te.class_id = c.id
		WHERE c.class_teacher_id = $1 OR te.teacher_id = $1
		ORDER BY c.label
	`, identity.TeacherID)
	if err != nil {
		http.Error(w, `{"error":"failed to load classes"}`, http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	type classItem struct {
		ID           string   `json:"id"`
		ClassLabel   string   `json:"classLabel"`
		Role         string   `json:"role"`
		Strength     int      `json:"strength"`
		Attendance   string   `json:"attendance"`
		PendingFlags []string `json:"pendingFlags"`
	}

	items := make([]classItem, 0)
	for rows.Next() {
		var item classItem
		if err := rows.Scan(&item.ID, &item.ClassLabel, &item.Strength, &item.Role); err != nil {
			http.Error(w, `{"error":"failed to scan classes"}`, http.StatusInternalServerError)
			return
		}
		item.Attendance = "Attendance available"
		item.PendingFlags = []string{"Parent follow-up pending"}
		items = append(items, item)
	}

	write(w, items)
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
