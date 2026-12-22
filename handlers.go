package main

import (
	"encoding/json"
	"net/http"
	"strings"
)

func HealthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"status":"ok"}`))
}

func RegisterHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, `{"error":"метод не поддерживается"}`, http.StatusMethodNotAllowed)
		return
	}

	var req RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"неверный формат JSON"}`, http.StatusBadRequest)
		return
	}

	req.Email = strings.TrimSpace(req.Email)
	req.Username = strings.TrimSpace(req.Username)
	if req.Email == "" || req.Username == "" || len(req.Password) < 6 {
		http.Error(w, `{"error":"заполните email, username и пароль (минимум 6 символов)"}`, http.StatusBadRequest)
		return
	}

	exists, err := UserExistsByEmail(req.Email)
	if err != nil {
		http.Error(w, `{"error":"ошибка базы данных"}`, http.StatusInternalServerError)
		return
	}
	if exists {
		http.Error(w, `{"error":"пользователь с таким email уже существует"}`, http.StatusConflict)
		return
	}

	hash, err := HashPassword(req.Password)
	if err != nil {
		http.Error(w, `{"error":"ошибка хеширования пароля"}`, http.StatusInternalServerError)
		return
	}

	user, err := CreateUser(req.Email, req.Username, hash)
	if err != nil {
		http.Error(w, `{"error":"не удалось создать пользователя"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(user)
}

func LoginHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, `{"error":"метод не поддерживается"}`, http.StatusMethodNotAllowed)
		return
	}

	var req LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"неверный формат JSON"}`, http.StatusBadRequest)
		return
	}

	user, err := GetUserByEmail(strings.TrimSpace(req.Email))
	if err != nil || !CheckPassword(req.Password, user.PasswordHash) {
		http.Error(w, `{"error":"неверный email или пароль"}`, http.StatusUnauthorized)
		return
	}

	token, err := GenerateToken(user)
	if err != nil {
		http.Error(w, `{"error":"ошибка генерации токена"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(AuthResponse{Token: token})
}

func ProfileHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, `{"error":"метод не поддерживается"}`, http.StatusMethodNotAllowed)
		return
	}

	userID, ok := r.Context().Value(userIDKey).(int)
	if !ok {
		http.Error(w, `{"error":"пользователь не авторизован"}`, http.StatusUnauthorized)
		return
	}

	user, err := GetUserByID(userID)
	if err != nil {
		http.Error(w, `{"error":"пользователь не найден"}`, http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(user)
}
