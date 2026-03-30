package auth

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"golang.org/x/crypto/bcrypt"

	"github.com/skooleasy/skooleasy-backend/internal/platform/authn"
	"github.com/skooleasy/skooleasy-backend/internal/platform/database"
)

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type refreshRequest struct {
	RefreshToken string `json:"refreshToken"`
}

type sessionResponse struct {
	AccessToken  string `json:"accessToken"`
	RefreshToken string `json:"refreshToken,omitempty"`
	TeacherID    string `json:"teacherId"`
	SchoolID     string `json:"schoolId"`
	TeacherName  string `json:"teacherName"`
	Role         string `json:"role"`
}

type Handler struct {
	db           *database.DB
	tokenManager authn.Manager
}

func NewHandler(db *database.DB, tokenManager authn.Manager) Handler {
	return Handler{db: db, tokenManager: tokenManager}
}

func (h Handler) Login(w http.ResponseWriter, r *http.Request) {
	conn, err := h.db.Conn()
	if err != nil {
		http.Error(w, `{"error":"database unavailable"}`, http.StatusServiceUnavailable)
		return
	}

	var input loginRequest
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, `{"error":"invalid login payload"}`, http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	var session sessionResponse
	var passwordHash string

	err = conn.QueryRowContext(ctx, `
		SELECT t.id, s.code, t.full_name, t.role, t.password_hash
		FROM teachers t
		JOIN schools s ON s.id = t.school_id
		WHERE LOWER(t.email) = LOWER($1) AND t.is_active = TRUE
	`, input.Email).Scan(
		&session.TeacherID,
		&session.SchoolID,
		&session.TeacherName,
		&session.Role,
		&passwordHash,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, `{"error":"invalid credentials"}`, http.StatusUnauthorized)
			return
		}

		http.Error(w, `{"error":"failed to look up teacher"}`, http.StatusInternalServerError)
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte(input.Password)); err != nil {
		http.Error(w, `{"error":"invalid credentials"}`, http.StatusUnauthorized)
		return
	}

	session.AccessToken, err = h.tokenManager.IssueAccessToken(authn.Identity{
		TeacherID: session.TeacherID,
		SchoolID:  session.SchoolID,
		Role:      session.Role,
	}, 8*time.Hour)
	if err != nil {
		http.Error(w, `{"error":"failed to issue access token"}`, http.StatusInternalServerError)
		return
	}

	session.RefreshToken, err = h.persistRefreshToken(ctx, conn, session.TeacherID)
	if err != nil {
		http.Error(w, `{"error":"failed to issue refresh token"}`, http.StatusInternalServerError)
		return
	}

	writeSession(w, session)
}

func (h Handler) Refresh(w http.ResponseWriter, r *http.Request) {
	conn, err := h.db.Conn()
	if err != nil {
		http.Error(w, `{"error":"database unavailable"}`, http.StatusServiceUnavailable)
		return
	}

	var input refreshRequest
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, `{"error":"invalid refresh payload"}`, http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	var session sessionResponse
	var refreshTokenID string

	err = conn.QueryRowContext(ctx, `
		SELECT rt.id, t.id, s.code, t.full_name, t.role
		FROM refresh_tokens rt
		JOIN teachers t ON t.id = rt.teacher_id
		JOIN schools s ON s.id = t.school_id
		WHERE rt.token_hash = $1
		  AND rt.revoked_at IS NULL
		  AND rt.expires_at > NOW()
		  AND t.is_active = TRUE
	`, authn.HashRefreshToken(input.RefreshToken)).Scan(
		&refreshTokenID,
		&session.TeacherID,
		&session.SchoolID,
		&session.TeacherName,
		&session.Role,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, `{"error":"invalid refresh token"}`, http.StatusUnauthorized)
			return
		}

		http.Error(w, `{"error":"failed to refresh session"}`, http.StatusInternalServerError)
		return
	}

	if _, err := conn.ExecContext(ctx, `UPDATE refresh_tokens SET revoked_at = NOW() WHERE id = $1`, refreshTokenID); err != nil {
		http.Error(w, `{"error":"failed to rotate refresh token"}`, http.StatusInternalServerError)
		return
	}

	session.AccessToken, err = h.tokenManager.IssueAccessToken(authn.Identity{
		TeacherID: session.TeacherID,
		SchoolID:  session.SchoolID,
		Role:      session.Role,
	}, 8*time.Hour)
	if err != nil {
		http.Error(w, `{"error":"failed to issue access token"}`, http.StatusInternalServerError)
		return
	}

	session.RefreshToken, err = h.persistRefreshToken(ctx, conn, session.TeacherID)
	if err != nil {
		http.Error(w, `{"error":"failed to issue refresh token"}`, http.StatusInternalServerError)
		return
	}

	writeSession(w, session)
}

func (h Handler) Logout(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNoContent)
}

func (h Handler) persistRefreshToken(ctx context.Context, conn *sql.DB, teacherID string) (string, error) {
	plain, hashed, expiresAt, err := h.tokenManager.NewRefreshToken(ctx)
	if err != nil {
		return "", err
	}

	if _, err := conn.ExecContext(ctx, `
		INSERT INTO refresh_tokens (teacher_id, token_hash, expires_at)
		VALUES ($1, $2, $3)
	`, teacherID, hashed, expiresAt); err != nil {
		return "", err
	}

	return plain, nil
}

func writeSession(w http.ResponseWriter, payload sessionResponse) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(payload)
}
