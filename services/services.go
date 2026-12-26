package services

import (
	"context"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	"app/videos"
)

type Services struct {
	Videos *videos.Client
}

func New(env *config.Env, app *laravel.App) Services {
	tokens := videos.NewTokens(env.String("VIDEO_SERVICE_JWT_SECRET"), env.String("VIDEO_SERVICE_JWT_ISSUER", "fiapx-web"), 5*time.Minute)

	return Services{
		Videos: videos.NewClient(env.String("VIDEO_SERVICE_URL", "http://localhost:8080"), tokens),
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
