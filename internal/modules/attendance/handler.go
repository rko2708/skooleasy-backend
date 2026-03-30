package attendance

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/skooleasy/skooleasy-backend/internal/middleware"
	"github.com/skooleasy/skooleasy-backend/internal/platform/database"
)

type Handler struct {
	db *database.DB
}

type saveAttendanceRequest struct {
	Students []saveAttendanceStudent `json:"students"`
}

type saveAttendanceStudent struct {
	ID     string `json:"id"`
	Status string `json:"status"`
}

func NewHandler(db *database.DB) Handler {
	return Handler{db: db}
}

func (h Handler) List(w http.ResponseWriter, r *http.Request) {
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
		SELECT s.id, c.label, s.mode, s.status, s.cutoff_label,
			COUNT(r.id) FILTER (WHERE r.status = 'Present') AS present_count,
			COUNT(r.id) AS total_count
		FROM attendance_sessions s
		JOIN classes c ON c.id = s.class_id
		LEFT JOIN attendance_records r ON r.session_id = s.id
		WHERE s.teacher_id = $1
		GROUP BY s.id, c.label, s.mode, s.status, s.cutoff_label
		ORDER BY s.attendance_date DESC, s.created_at DESC
	`, identity.TeacherID)
	if err != nil {
		http.Error(w, `{"error":"failed to load attendance"}`, http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	type item struct {
		ID          string `json:"id"`
		ClassLabel  string `json:"classLabel"`
		Mode        string `json:"mode"`
		Status      string `json:"status"`
		Summary     string `json:"summary"`
		CutoffLabel string `json:"cutoffLabel"`
	}

	items := make([]item, 0)
	for rows.Next() {
		var entry item
		var presentCount int
		var totalCount int
		if err := rows.Scan(&entry.ID, &entry.ClassLabel, &entry.Mode, &entry.Status, &entry.CutoffLabel, &presentCount, &totalCount); err != nil {
			http.Error(w, `{"error":"failed to scan attendance"}`, http.StatusInternalServerError)
			return
		}
		entry.Summary = buildAttendanceSummary(presentCount, totalCount, entry.Status)
		items = append(items, entry)
	}

	write(w, items)
}

func (h Handler) Detail(w http.ResponseWriter, r *http.Request) {
	conn, err := h.db.Conn()
	if err != nil {
		http.Error(w, `{"error":"database unavailable"}`, http.StatusServiceUnavailable)
		return
	}

	id := strings.TrimPrefix(r.URL.Path, "/v1/attendance/")
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	var session struct {
		ID           string `json:"id"`
		ClassLabel   string `json:"classLabel"`
		Mode         string `json:"mode"`
		SessionLabel string `json:"sessionLabel"`
		Subject      string `json:"subject"`
		TeacherNote  string `json:"teacherNote"`
		CutoffLabel  string `json:"cutoffLabel"`
	}

	err = conn.QueryRowContext(ctx, `
		SELECT s.id, c.label, s.mode, s.session_label, s.subject_name, s.teacher_note, s.cutoff_label
		FROM attendance_sessions s
		JOIN classes c ON c.id = s.class_id
		WHERE s.id = $1
	`, id).Scan(
		&session.ID,
		&session.ClassLabel,
		&session.Mode,
		&session.SessionLabel,
		&session.Subject,
		&session.TeacherNote,
		&session.CutoffLabel,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			http.Error(w, `{"error":"attendance session not found"}`, http.StatusNotFound)
			return
		}
		http.Error(w, `{"error":"failed to load attendance session"}`, http.StatusInternalServerError)
		return
	}

	rows, err := conn.QueryContext(ctx, `
		SELECT st.id, st.full_name, st.roll_number, COALESCE(ar.status, 'Absent')
		FROM attendance_sessions s
		JOIN students st ON st.class_id = s.class_id
		LEFT JOIN attendance_records ar ON ar.session_id = s.id AND ar.student_id = st.id
		WHERE s.id = $1
		ORDER BY st.roll_number
	`, id)
	if err != nil {
		http.Error(w, `{"error":"failed to load attendance records"}`, http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	students := make([]map[string]string, 0)
	for rows.Next() {
		var studentID string
		var name string
		var rollNumber string
		var status string
		if err := rows.Scan(&studentID, &name, &rollNumber, &status); err != nil {
			http.Error(w, `{"error":"failed to scan attendance records"}`, http.StatusInternalServerError)
			return
		}
		students = append(students, map[string]string{
			"id":         studentID,
			"name":       name,
			"rollNumber": rollNumber,
			"status":     status,
		})
	}

	write(w, map[string]any{
		"id":           session.ID,
		"classLabel":   session.ClassLabel,
		"mode":         session.Mode,
		"sessionLabel": session.SessionLabel,
		"subject":      session.Subject,
		"teacherNote":  session.TeacherNote,
		"cutoffLabel":  session.CutoffLabel,
		"students":     students,
	})
}

func (h Handler) Save(w http.ResponseWriter, r *http.Request) {
	conn, err := h.db.Conn()
	if err != nil {
		http.Error(w, `{"error":"database unavailable"}`, http.StatusServiceUnavailable)
		return
	}

	id := strings.TrimPrefix(r.URL.Path, "/v1/attendance/")

	var payload saveAttendanceRequest
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		http.Error(w, `{"error":"invalid attendance payload"}`, http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		http.Error(w, `{"error":"failed to start transaction"}`, http.StatusInternalServerError)
		return
	}
	defer tx.Rollback()

	for _, student := range payload.Students {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO attendance_records (session_id, student_id, status)
			VALUES ($1, $2, $3)
			ON CONFLICT (session_id, student_id)
			DO UPDATE SET status = EXCLUDED.status, updated_at = NOW()
		`, id, student.ID, student.Status); err != nil {
			http.Error(w, `{"error":"failed to save attendance records"}`, http.StatusInternalServerError)
			return
		}
	}

	if _, err := tx.ExecContext(ctx, `
		UPDATE attendance_sessions
		SET status = 'completed', cutoff_label = $2, updated_at = NOW()
		WHERE id = $1
	`, id, "Saved at "+time.Now().Format("03:04 PM")); err != nil {
		http.Error(w, `{"error":"failed to update attendance session"}`, http.StatusInternalServerError)
		return
	}

	if err := tx.Commit(); err != nil {
		http.Error(w, `{"error":"failed to commit attendance"}`, http.StatusInternalServerError)
		return
	}

	h.Detail(w, r)
}

func buildAttendanceSummary(presentCount, totalCount int, status string) string {
	if status == "pending" {
		return "Attendance is still pending."
	}

	return strings.Join([]string{
		strconv.Itoa(presentCount),
		"present out of",
		strconv.Itoa(totalCount),
	}, " ")
}

func write(w http.ResponseWriter, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(payload)
}
