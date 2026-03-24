package auth

import (
	"encoding/json"
	"net/http"
	"time"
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

type Handler struct{}

func NewHandler() Handler {
	return Handler{}
}

func (h Handler) Login(w http.ResponseWriter, r *http.Request) {
	var input loginRequest
	_ = json.NewDecoder(r.Body).Decode(&input)

	writeSession(w, sessionResponse{
		AccessToken:  "access-" + time.Now().Format("150405"),
		RefreshToken: "refresh-demo-token",
		TeacherID:    "teacher-101",
		SchoolID:     "school-skool-easy",
		TeacherName:  "Ananya Mehta",
		Role:         "Class Teacher",
	})
}

func (h Handler) Refresh(w http.ResponseWriter, r *http.Request) {
	var input refreshRequest
	_ = json.NewDecoder(r.Body).Decode(&input)

	writeSession(w, sessionResponse{
		AccessToken:  "access-refreshed-" + time.Now().Format("150405"),
		RefreshToken: input.RefreshToken,
		TeacherID:    "teacher-101",
		SchoolID:     "school-skool-easy",
		TeacherName:  "Ananya Mehta",
		Role:         "Class Teacher",
	})
}

func (h Handler) Logout(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNoContent)
}

func writeSession(w http.ResponseWriter, payload sessionResponse) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(payload)
}
