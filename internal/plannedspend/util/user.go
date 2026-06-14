package util

import (
	"net/http"

	"github.com/DAlba-sudo/plannedspend/internal/core"
	"github.com/DAlba-sudo/plannedspend/internal/types"
)

func ExtractUserFromRequest(r *http.Request) (*types.User, error) {
	cookie, err := r.Cookie("auth_token")
	if err != nil {
		return nil, err
	}

	token, err := ValidateToken(cookie.Value)
	if err != nil {
		return nil, err
	}

	user := &types.User{}
	tx := core.DB.First(user, "id = ?", token.UserId)
	if tx.Error != nil {
		return nil, tx.Error
	}

	return user, nil
}
