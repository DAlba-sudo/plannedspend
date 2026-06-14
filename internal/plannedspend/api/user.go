package api

import (
	"errors"
	"net/http"
	"time"

	"github.com/DAlba-sudo/plannedspend/internal/core"
	"github.com/DAlba-sudo/plannedspend/internal/plannedspend/util"
	"github.com/DAlba-sudo/plannedspend/internal/types"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

func APIUserCreate(w http.ResponseWriter, r *http.Request) error {
	username := r.FormValue("username")
	password := r.FormValue("password")

	hash, err := _getPasswordHash(password)
	if err != nil {
		return errors.New("failed to hash password")
	}

	user := &types.User{
		Model: types.Model{
			Id:        uuid.New(),
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
		Username:     username,
		PasswordHash: hash,
	}

	tx := core.DB.Create(user)
	if tx.Error != nil {
		return errors.New("failed to create user")
	}
	core.Logger.Info("user created successfully", "user_id", user.Id)

	token, err := util.GenerateToken(&user.Id, []byte(core.JWTSecret))
	if err != nil {
		core.Logger.Error("failed to generate token for user", "error", err)
		return errors.New("failed to generate token")
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "auth_token",
		Value:    token,
		Expires:  time.Now().Add(24 * time.Hour),
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
		Path:     "/",
	})

	w.WriteHeader(http.StatusOK)
	core.Logger.Info("user logged in successfully", "user_id", user.Id)
	return nil
}

func APIUserLogin(w http.ResponseWriter, r *http.Request) error {
	username := r.FormValue("username")
	password := r.FormValue("password")

	var user types.User

	tx := core.DB.Where("username = ?", username).First(&user)
	if tx.Error != nil {
		core.Logger.Warn("failed login attempt - user not found", "username", username)
		return errors.New("invalid username or password")
	}

	err := bcrypt.CompareHashAndPassword(user.PasswordHash, []byte(password))
	if err != nil {
		core.Logger.Warn("failed login attempt", "username", username, "err", err, "password", user.PasswordHash)
		return errors.New("invalid username or password")
	}

	token, err := util.GenerateToken(&user.Id, []byte(core.JWTSecret))
	if err != nil {
		core.Logger.Error("failed to generate token for user", "error", err)
		return errors.New("failed to generate token")
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "auth_token",
		Value:    token,
		Expires:  time.Now().Add(24 * time.Hour),
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
		Path:     "/",
	})

	w.WriteHeader(http.StatusOK)
	core.Logger.Info("user logged in successfully", "user_id", user.Id)
	return nil
}

func APIUserValidate(w http.ResponseWriter, r *http.Request) error {
	_, err := util.ExtractUserFromRequest(r)
	if err != nil {
		w.WriteHeader(http.StatusUnauthorized)
		return errors.New("invalid authentication token")
	}

	w.WriteHeader(http.StatusOK)
	return nil
}

func _getPasswordHash(password string) ([]byte, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	return hash, nil
}
