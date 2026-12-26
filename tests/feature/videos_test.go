package feature_test

import (
	"net/http"
	"strconv"
	"strings"
	"testing"

	"github.com/golang-jwt/jwt/v5"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/tests"
)

const videoAPI = "video-service.test/*"

var mp4Header = []byte{0x00, 0x00, 0x00, 0x18, 'f', 't', 'y', 'p', 'm', 'p', '4', '2', 0x00, 0x00, 0x00, 0x00, 'm', 'p', '4', '2', 'i', 's', 'o', 'm'}

func videoFile(name string) webtest.File {
	return webtest.File{Field: "videos[]", Name: name, Content: mp4Header}
}

func bearerSubject(t *testing.T, req *httpclienttest.Request) string {
	t.Helper()
	raw := strings.TrimPrefix(req.Header.Get("Authorization"), "Bearer ")
	claims := jwt.MapClaims{}
	if _, err := jwt.ParseWithClaims(raw, claims, func(*jwt.Token) (any, error) { return []byte(tests.VideoServiceSecret), nil }); err != nil {
		t.Fatalf("invalid token: %v", err)
	}
	subject, _ := claims.GetSubject()
	return subject
}

func TestDashboardListsTheUsersVideos(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	api := httpclienttest.New(client).Respond(videoAPI, httpclienttest.JSON([]map[string]any{
		{"id": "v1", "original_name": "ferias.mp4", "status": "DONE", "frame_count": 12},
	})).PreventStrayRequests()

	client.ActingAs(&user).Get("/videos").
		AssertOK().
		AssertInertia("Videos/Index").
		AssertProp("videos.0.original_name", "ferias.mp4").
		AssertProp("videos.0.status", "DONE")

	api.AssertSent(func(req *httpclienttest.Request) bool {
		return req.Method == http.MethodGet && strings.HasSuffix(req.URL, "/videos") &&
			bearerSubject(t, req) == strconv.FormatInt(user.ID, 10)
	})
}

func TestUsersCanUploadSeveralVideos(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	api := httpclienttest.New(client).Respond(videoAPI, httpclienttest.JSON([]any{}).WithStatus(http.StatusAccepted))

	client.ActingAs(&user).Upload("/videos", nil, videoFile("a.mp4"), videoFile("b.mp4")).
		AssertRedirectToRoute("dashboard")

	api.AssertSent(func(req *httpclienttest.Request) bool {
		return req.Method == http.MethodPost && req.HasFile("videos", "a.mp4") && req.HasFile("videos", "b.mp4")
	})
}

func TestUploadRejectsFilesThatAreNotVideos(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	api := httpclienttest.New(client).Respond(videoAPI, httpclienttest.JSON([]any{}))

	client.ActingAs(&user).Upload("/videos", nil, webtest.File{Field: "videos[]", Name: "notas.txt", Content: []byte("texto")}).
		AssertInvalid("videos.0")

	api.AssertNotSent(func(req *httpclienttest.Request) bool { return req.Method == http.MethodPost })
}

func TestUploadRequiresAtLeastOneFile(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Upload("/videos", nil).AssertInvalid("videos")
}

func TestDownloadStreamsTheZip(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	httpclienttest.New(client).Respond(videoAPI, httpclienttest.Text("PK-zip").
		WithHeader("Content-Type", "application/zip").
		WithHeader("Content-Disposition", `attachment; filename="ferias_frames.zip"`))

	client.ActingAs(&user).Get("/videos/v1/download").
		AssertOK().
		AssertHeader("Content-Disposition", `attachment; filename="ferias_frames.zip"`).
		AssertSee("PK-zip")
}

func TestDownloadOfUnknownVideoReturns404(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	httpclienttest.New(client).Respond(videoAPI, httpclienttest.Status(http.StatusNotFound))

	client.ActingAs(&user).Get("/videos/other/download").AssertNotFound()
}

func TestDownloadOfUnfinishedVideoRedirectsBack(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	httpclienttest.New(client).Respond(videoAPI, httpclienttest.Status(http.StatusConflict))

	client.ActingAs(&user).Get("/videos/v1/download").AssertRedirectToRoute("dashboard")
}
