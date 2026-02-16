package handler

import (
	"encoding/json"
	"go-assignment/internal/repository"
	"net/http"
	"strconv"
)

type Handler struct {
	repo repository.UserRepository
}

func NewHandler(repo repository.UserRepository) *Handler {
	return &Handler{repo: repo}
}

// GetUsersHandler 返回所有用户的 JSON
func (h *Handler) GetUsersHandler(w http.ResponseWriter, r *http.Request) {
	users, err := h.repo.GetUsers()
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(users)
}

// GetUserByIDHandler 处理 GET /users/1 (简单实现)
func (h *Handler) GetUserByIDHandler(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Query().Get("id") // 或者从路径解析
	id, _ := strconv.Atoi(idStr)

	user, err := h.repo.GetUserByID(id)
	if err != nil {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}
	json.NewEncoder(w).Encode(user)
}

// DeleteUserHandler 处理 DELETE
func (h *Handler) DeleteUserHandler(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Query().Get("id")
	id, _ := strconv.Atoi(idStr)

	if err := h.repo.DeleteUser(id); err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	w.Write([]byte(`{"message": "User deleted successfully"}`))
}
