package httpserver

import (
	"net/http"
	"strings"

	"github.com/skooleasy/skooleasy-backend/internal/config"
	"github.com/skooleasy/skooleasy-backend/internal/middleware"
	"github.com/skooleasy/skooleasy-backend/internal/modules/assignments"
	"github.com/skooleasy/skooleasy-backend/internal/modules/attendance"
	"github.com/skooleasy/skooleasy-backend/internal/modules/auth"
	"github.com/skooleasy/skooleasy-backend/internal/modules/health"
	"github.com/skooleasy/skooleasy-backend/internal/modules/teacher"
	"github.com/skooleasy/skooleasy-backend/internal/platform/authn"
	"github.com/skooleasy/skooleasy-backend/internal/platform/database"
)

func New(cfg config.Config, db *database.DB) http.Handler {
	tokenManager := authn.NewManager(cfg.AuthSecret)

	mux := http.NewServeMux()

	healthHandler := health.NewHandler()
	authHandler := auth.NewHandler(db, tokenManager)
	teacherHandler := teacher.NewHandler(db)
	attendanceHandler := attendance.NewHandler(db)
	assignmentHandler := assignments.NewHandler(db)

	mux.HandleFunc("GET /healthz", healthHandler.Healthz)
	mux.HandleFunc("POST /v1/auth/login", authHandler.Login)
	mux.HandleFunc("POST /v1/auth/refresh", authHandler.Refresh)
	mux.HandleFunc("POST /v1/auth/logout", authHandler.Logout)

	mux.Handle("GET /v1/me", middleware.RequireAuth(tokenManager, http.HandlerFunc(teacherHandler.Me)))
	mux.Handle("GET /v1/teachers/me/dashboard-stats", middleware.RequireAuth(tokenManager, http.HandlerFunc(teacherHandler.DashboardStats)))
	mux.Handle("GET /v1/teachers/me/timetable/today", middleware.RequireAuth(tokenManager, http.HandlerFunc(teacherHandler.TodayTimetable)))
	mux.Handle("GET /v1/teachers/me/classes", middleware.RequireAuth(tokenManager, http.HandlerFunc(teacherHandler.Classes)))
	mux.Handle("GET /v1/teachers/me/student-support", middleware.RequireAuth(tokenManager, http.HandlerFunc(teacherHandler.StudentSupport)))
	mux.Handle("GET /v1/teachers/me/attendance-insights", middleware.RequireAuth(tokenManager, http.HandlerFunc(teacherHandler.AttendanceInsights)))
	mux.Handle("GET /v1/notices", middleware.RequireAuth(tokenManager, http.HandlerFunc(teacherHandler.Notices)))

	mux.Handle("GET /v1/teachers/me/attendance", middleware.RequireAuth(tokenManager, http.HandlerFunc(attendanceHandler.List)))
	mux.Handle("GET /v1/teachers/me/assignments", middleware.RequireAuth(tokenManager, http.HandlerFunc(assignmentHandler.List)))
	mux.Handle("POST /v1/assignments", middleware.RequireAuth(tokenManager, http.HandlerFunc(assignmentHandler.Create)))
	mux.Handle("GET /v1/assignments/", middleware.RequireAuth(tokenManager, http.HandlerFunc(assignmentHandler.Detail)))
	mux.Handle("PATCH /v1/assignments/", middleware.RequireAuth(tokenManager, http.HandlerFunc(assignmentHandler.Detail)))
	mux.Handle("GET /v1/attendance/", middleware.RequireAuth(tokenManager, http.HandlerFunc(attendanceHandler.Detail)))
	mux.Handle("PUT /v1/attendance/", middleware.RequireAuth(tokenManager, http.HandlerFunc(attendanceHandler.Save)))

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/v1/assignments/") && (r.Method == http.MethodGet || r.Method == http.MethodPatch) {
			middleware.RequireAuth(tokenManager, http.HandlerFunc(assignmentHandler.Detail)).ServeHTTP(w, r)
			return
		}

		if strings.HasPrefix(r.URL.Path, "/v1/attendance/") && (r.Method == http.MethodGet || r.Method == http.MethodPut) {
			if r.Method == http.MethodGet {
				middleware.RequireAuth(tokenManager, http.HandlerFunc(attendanceHandler.Detail)).ServeHTTP(w, r)
				return
			}

			middleware.RequireAuth(tokenManager, http.HandlerFunc(attendanceHandler.Save)).ServeHTTP(w, r)
			return
		}

		mux.ServeHTTP(w, r)
	})
}
