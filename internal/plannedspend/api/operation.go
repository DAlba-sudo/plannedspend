package api

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/DAlba-sudo/plannedspend/internal/core"
	"github.com/DAlba-sudo/plannedspend/internal/types"
	"github.com/google/uuid"
)

func APICreateOperation(w http.ResponseWriter, r *http.Request) error {
	name := r.FormValue("name")
	description := r.FormValue("description")
	status := r.FormValue("status")

	amount, err := strconv.Atoi(r.FormValue("amount"))
	if err != nil {
		return errors.New("request value error, amount cannot be parsed")
	}

	date, err := time.Parse(time.RFC3339, r.FormValue("date"))
	if err != nil {
		return errors.New("request value error, date cannot be parsed")
	}

	op := &types.MoneyOperation{
		Model: types.Model{
			Id:        uuid.New(),
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
		Name:        name,
		Description: description,
		Status:      status,
		Amount:      amount,
		Date:        date,
	}

	if core.DB == nil {
		return errors.New("database connection is not initialized")
	}

	tx := core.DB.Create(op)
	if tx.Error != nil {
		core.Logger.Error("failed to create MoneyOperation", "error", err)
	}

	return nil
}
