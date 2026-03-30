package assignments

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

type createAssignmentRequest struct {
	Title           string `json:"title"`
	ClassLabel      string `json:"classLabel"`
	Subject         string `json:"subject"`
	DueLabel        string `json:"dueLabel"`
	Instructions    string `json:"instructions"`
	AttachmentLabel string `json:"attachmentLabel"`
}

type updateSubmissionRequest struct {
	ReviewStatus string `json:"reviewStatus"`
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
		SELECT a.id, a.title, c.label, a.due_label, a.status,
			COUNT(s.id) FILTER (WHERE s.submitted_at IS NOT NULL) AS submitted_count,
			COUNT(s.id) FILTER (WHERE s.review_status = 'Reviewed') AS reviewed_count,
			COUNT(s.id) AS total_count
		FROM assignments a
		JOIN classes c ON c.id = a.class_id
		LEFT JOIN assignment_submissions s ON s.assignment_id = a.id
		WHERE a.teacher_id = $1
		GROUP BY a.id, c.label
		ORDER BY a.created_at DESC
	`, identity.TeacherID)
	if err != nil {
		http.Error(w, `{"error":"failed to load assignments"}`, http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	items := make([]map[string]string, 0)
	for rows.Next() {
		var id string
		var title string
		var classLabel string
		var dueLabel string
		var status string
		var submittedCount int
		var reviewedCount int
		var totalCount int
		if err := rows.Scan(&id, &title, &classLabel, &dueLabel, &status, &submittedCount, &reviewedCount, &totalCount); err != nil {
			http.Error(w, `{"error":"failed to scan assignments"}`, http.StatusInternalServerError)
			return
		}
		summary := "Draft ready"
		if totalCount > 0 {
			summary = strconv.Itoa(reviewedCount) + " of " + strconv.Itoa(totalCount) + " reviewed"
			if status == "review" {
				summary = strconv.Itoa(submittedCount) + " of " + strconv.Itoa(totalCount) + " submitted"
			}
		}
		items = append(items, map[string]string{
			"id":          id,
			"title":       title,
			"classLabel":  classLabel,
			"dueLabel":    dueLabel,
			"submissions": summary,
			"status":      status,
		})
	}

	write(w, items)
}

func (h Handler) Detail(w http.ResponseWriter, r *http.Request) {
	conn, err := h.db.Conn()
	if err != nil {
		http.Error(w, `{"error":"database unavailable"}`, http.StatusServiceUnavailable)
		return
	}

	id := strings.TrimPrefix(r.URL.Path, "/v1/assignments/")
	id = strings.TrimSuffix(id, "/")
	if strings.Contains(id, "/submissions/") {
		h.UpdateSubmissionReview(w, r)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	var detail struct {
		ID              string `json:"id"`
		Title           string `json:"title"`
		ClassLabel      string `json:"classLabel"`
		Subject         string `json:"subject"`
		DueLabel        string `json:"dueLabel"`
		Instructions    string `json:"instructions"`
		AttachmentLabel string `json:"attachmentLabel"`
		Status          string `json:"status"`
	}

	err = conn.QueryRowContext(ctx, `
		SELECT a.id, a.title, c.label, a.subject_name, a.due_label, a.instructions, a.attachment_label, a.status
		FROM assignments a
		JOIN classes c ON c.id = a.class_id
		WHERE a.id = $1
	`, id).Scan(
		&detail.ID,
		&detail.Title,
		&detail.ClassLabel,
		&detail.Subject,
		&detail.DueLabel,
		&detail.Instructions,
		&detail.AttachmentLabel,
		&detail.Status,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			http.Error(w, `{"error":"assignment not found"}`, http.StatusNotFound)
			return
		}
		http.Error(w, `{"error":"failed to load assignment"}`, http.StatusInternalServerError)
		return
	}

	rows, err := conn.QueryContext(ctx, `
		SELECT s.id, st.full_name, COALESCE(TO_CHAR(s.submitted_at, 'Dy HH12:MI AM'), 'Not submitted'),
			s.review_status, s.attachment_label, s.score_label
		FROM assignment_submissions s
		JOIN students st ON st.id = s.student_id
		WHERE s.assignment_id = $1
		ORDER BY st.roll_number
	`, id)
	if err != nil {
		http.Error(w, `{"error":"failed to load assignment submissions"}`, http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	submissions := make([]map[string]string, 0)
	reviewedCount := 0
	totalCount := 0
	for rows.Next() {
		totalCount++
		var subID string
		var studentName string
		var submittedAt string
		var reviewStatus string
		var attachmentLabel string
		var scoreLabel string
		if err := rows.Scan(&subID, &studentName, &submittedAt, &reviewStatus, &attachmentLabel, &scoreLabel); err != nil {
			http.Error(w, `{"error":"failed to scan assignment submissions"}`, http.StatusInternalServerError)
			return
		}
		if reviewStatus == "Reviewed" {
			reviewedCount++
		}
		submissions = append(submissions, map[string]string{
			"id":              subID,
			"studentName":     studentName,
			"submittedAt":     submittedAt,
			"reviewStatus":    reviewStatus,
			"attachmentLabel": attachmentLabel,
			"scoreLabel":      scoreLabel,
		})
	}

	write(w, map[string]any{
		"id":                 detail.ID,
		"title":              detail.Title,
		"classLabel":         detail.ClassLabel,
		"subject":            detail.Subject,
		"dueLabel":           detail.DueLabel,
		"instructions":       detail.Instructions,
		"attachmentLabel":    detail.AttachmentLabel,
		"status":             detail.Status,
		"submissionsSummary": strconv.Itoa(reviewedCount) + " of " + strconv.Itoa(totalCount) + " reviewed",
		"submissions":        submissions,
	})
}

func (h Handler) Create(w http.ResponseWriter, r *http.Request) {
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

	var payload createAssignmentRequest
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		http.Error(w, `{"error":"invalid assignment payload"}`, http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		http.Error(w, `{"error":"failed to start assignment transaction"}`, http.StatusInternalServerError)
		return
	}
	defer tx.Rollback()

	var classID string
	err = tx.QueryRowContext(ctx, `SELECT id FROM classes WHERE label = $1`, payload.ClassLabel).Scan(&classID)
	if err != nil {
		http.Error(w, `{"error":"class not found"}`, http.StatusBadRequest)
		return
	}

	var assignmentID string
	err = tx.QueryRowContext(ctx, `
		INSERT INTO assignments (teacher_id, class_id, subject_name, title, instructions, due_label, attachment_label, status)
		VALUES ($1, $2, $3, $4, $5, $6, $7, 'draft')
		RETURNING id
	`, identity.TeacherID, classID, payload.Subject, payload.Title, payload.Instructions, payload.DueLabel, payload.AttachmentLabel).Scan(&assignmentID)
	if err != nil {
		http.Error(w, `{"error":"failed to create assignment"}`, http.StatusInternalServerError)
		return
	}

	rows, err := tx.QueryContext(ctx, `SELECT id FROM students WHERE class_id = $1 ORDER BY roll_number`, classID)
	if err != nil {
		http.Error(w, `{"error":"failed to prepare submissions"}`, http.StatusInternalServerError)
		return
	}

	studentIDs := make([]string, 0)
	for rows.Next() {
		var studentID string
		if err := rows.Scan(&studentID); err != nil {
			rows.Close()
			http.Error(w, `{"error":"failed to scan students"}`, http.StatusInternalServerError)
			return
		}
		studentIDs = append(studentIDs, studentID)
	}
	rows.Close()

	for _, studentID := range studentIDs {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO assignment_submissions (assignment_id, student_id)
			VALUES ($1, $2)
		`, assignmentID, studentID); err != nil {
			http.Error(w, `{"error":"failed to create submission placeholders"}`, http.StatusInternalServerError)
			return
		}
	}

	if err := tx.Commit(); err != nil {
		http.Error(w, `{"error":"failed to commit assignment"}`, http.StatusInternalServerError)
		return
	}

	r.URL.Path = "/v1/assignments/" + assignmentID
	h.Detail(w, r)
}

func (h Handler) UpdateSubmissionReview(w http.ResponseWriter, r *http.Request) {
	conn, err := h.db.Conn()
	if err != nil {
		http.Error(w, `{"error":"database unavailable"}`, http.StatusServiceUnavailable)
		return
	}

	parts := strings.Split(strings.TrimPrefix(r.URL.Path, "/v1/assignments/"), "/")
	if len(parts) < 3 {
		http.Error(w, `{"error":"invalid submission review route"}`, http.StatusBadRequest)
		return
	}
	assignmentID := parts[0]
	submissionID := parts[2]

	var payload updateSubmissionRequest
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		http.Error(w, `{"error":"invalid review payload"}`, http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	if _, err := conn.ExecContext(ctx, `
		UPDATE assignment_submissions
		SET review_status = $2, updated_at = NOW()
		WHERE id = $1
	`, submissionID, payload.ReviewStatus); err != nil {
		http.Error(w, `{"error":"failed to update submission review"}`, http.StatusInternalServerError)
		return
	}

	if _, err := conn.ExecContext(ctx, `
		UPDATE assignments
		SET status = 'review', updated_at = NOW()
		WHERE id = $1
	`, assignmentID); err != nil {
		http.Error(w, `{"error":"failed to update assignment status"}`, http.StatusInternalServerError)
		return
	}

	r.URL.Path = "/v1/assignments/" + assignmentID
	h.Detail(w, r)
}

func write(w http.ResponseWriter, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(payload)
}
