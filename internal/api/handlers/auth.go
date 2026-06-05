package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/event-monitoring/internal/auth"
	"github.com/event-monitoring/internal/httputil"
	"github.com/event-monitoring/internal/repository"
)

type AuthHandler struct {
	users *repository.UserRepository
	audit *repository.AuditRepository
	jwt   *auth.JWTService
}

func NewAuthHandler(users *repository.UserRepository, audit *repository.AuditRepository, jwt *auth.JWTService) *AuthHandler {
	return &AuthHandler{users: users, audit: audit, jwt: jwt}
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.Error(w, http.StatusBadRequest, "invalid request")
		return
	}
	user, err := h.users.GetByEmail(r.Context(), req.Email)
	if err != nil || user == nil {
		httputil.Error(w, http.StatusUnauthorized, "invalid credentials")
		return
	}
	if err := auth.CheckPassword(user.PasswordHash, req.Password); err != nil {
		httputil.Error(w, http.StatusUnauthorized, "invalid credentials")
		return
	}
	token, err := h.jwt.GenerateToken(user.ID, user.Email, user.Role)
	if err != nil {
		httputil.Error(w, http.StatusInternalServerError, "token generation failed")
		return
	}
	uid := user.ID
	_ = h.audit.Create(r.Context(), repository.AuditInput{
		UserID:     &uid,
		UserEmail:  user.Email,
		Action:     "user_login",
		EntityType: "user",
		EntityID:   int64(user.ID),
		Details:    map[string]interface{}{"email": user.Email},
	})
	httputil.JSON(w, http.StatusOK, map[string]interface{}{
		"token": token,
		"user": map[string]interface{}{
			"id":    user.ID,
			"email": user.Email,
			"role":  user.Role,
		},
	})
}

func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.FromContext(r.Context())
	if !ok {
		httputil.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	httputil.JSON(w, http.StatusOK, map[string]interface{}{
		"id":    claims.UserID,
		"email": claims.Email,
		"role":  claims.Role,
	})
}
