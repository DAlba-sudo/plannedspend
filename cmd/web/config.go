package main

var (
	C Configuration
)

type Configuration struct {
	ENV_ADDRESS      string `env:"ENV_PS_ADDRESS,default=:8080"`
	ENV_DATABASE_URL string `env:"ENV_PS_DATABASE_URL,default="`
	ENV_JWT_SECRET   string `env:"ENV_PS_JWTSECRET,default="`
	ENV_STATIC_DIR   string `env:"ENV_PS_STATIC_DIR,default=./static"`
}
