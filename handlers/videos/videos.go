package videos

import (
	"go.laravel.com/httpclient"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/services"
	"app/videos"
)

const (
	maxFilesPerUpload = 10
	maxFileKilobytes  = 1024 * 1024
)

var supportedExtensions = []string{"mp4", "avi", "mov", "mkv", "wmv", "flv", "webm"}

type UploadVideos struct {
	Videos []*web.Upload `json:"videos"`
}

func (f *UploadVideos) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Videos, rule.Required, rule.Max(maxFilesPerUpload),
			rule.Each(rule.Extensions(supportedExtensions...), rule.Mimes("video/*"), rule.Max(maxFileKilobytes))),
	)
}

func Index(r *web.Request) *web.Response {
	list, err := services.From(r).Videos.List(r, videos.OwnerOf(models.CurrentUser(r)))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Videos/Index", inertia.Props{"videos": list})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[UploadVideos]()
	if err != nil {
		return web.Fail(err)
	}

	attachments := make([]httpclient.Attachment, 0, len(form.Videos))
	for _, upload := range form.Videos {
		attachments = append(attachments, upload.Attachment())
	}

	if err := services.From(r).Videos.Upload(r, videos.OwnerOf(models.CurrentUser(r)), attachments); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Vídeos enviados! Acompanhe o processamento abaixo.")

	return web.RedirectRoute("dashboard")
}
