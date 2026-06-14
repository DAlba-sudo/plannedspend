package main

import (
	"context"
	"net/http"

	"github.com/DAlba-sudo/plannedspend/internal/core"
	"github.com/DAlba-sudo/plannedspend/internal/plannedspend/api"
	"github.com/DAlba-sudo/verb"

	"github.com/sethvargo/go-envconfig"
)

func main() {
	ctx := context.Background()

	if err := envconfig.Process(ctx, &C); err != nil {
		panic(err)
	}

	// -------------------------------
	// Setup
	core.JWTSecret = C.ENV_JWT_SECRET
	core.InitializeDatabase(C.ENV_DATABASE_URL)
	// -------------------------------

	v := verb.CreateServer(C.ENV_STATIC_DIR)

	// -------------------------------
	// API
	v.API(http.MethodPost, "/api/user", api.APIUserLogin)
	v.API(http.MethodPut, "/api/user", api.APIUserCreate)
	v.API(http.MethodGet, "/api/user/validate", api.APIUserValidate)
	// -------------------------------

	core.Logger.Info("starting server", "address", C.ENV_ADDRESS)
	if err := v.Serve(C.ENV_ADDRESS); err != nil {
		panic(err)
	}
}
