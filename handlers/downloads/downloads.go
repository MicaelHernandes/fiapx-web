package downloads

import (
	"errors"
	"net/http"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
	"app/services"
	"app/videos"
)

func Show(r *web.Request) *web.Response {
	download, err := services.From(r).Videos.Download(r, videos.OwnerOf(models.CurrentUser(r)), r.PathValue("video"))
	switch {
	case errors.Is(err, videos.ErrVideoNotFound):
		return web.Abort(http.StatusNotFound)
	case errors.Is(err, videos.ErrVideoNotReady):
		inertia.Flash(r, "toast", "Este vídeo ainda não terminou de ser processado.")
		return web.RedirectRoute("dashboard")
	case err != nil:
		return web.Fail(err)
	}

	return web.Attachment(download.FileName, download.Content)
}
