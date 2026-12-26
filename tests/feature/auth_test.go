package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/tests"
)

func TestGuestsAreRedirectedToLogin(t *testing.T) {
	client := tests.New(t)

	client.Get("/videos").AssertRedirectToRoute("login")
}

func TestLoginPageRenders(t *testing.T) {
	client := tests.New(t)

	client.Get("/login").AssertOK().AssertInertia("Auth/Login")
	client.Get("/register").AssertOK().AssertInertia("Auth/Register")
}

func TestUsersCanRegister(t *testing.T) {
	client := tests.New(t)

	client.Post("/register", url.Values{
		"name":                  {"Ana Souza"},
		"email":                 {"Ana@FiapX.local"},
		"password":              {"segredo123"},
		"password_confirmation": {"segredo123"},
	}).AssertRedirectToRoute("dashboard").AssertAuthenticated()

	client.AssertDatabaseHas("users", db.Values{"email": "ana@fiapx.local"})
}

func TestRegistrationValidatesInput(t *testing.T) {
	client := tests.New(t)
	existing := client.Create(factories.User)

	client.Post("/register", url.Values{
		"name":                  {""},
		"email":                 {existing.Email},
		"password":              {"curta"},
		"password_confirmation": {"outra"},
	}).AssertInvalid("name", "email", "password").AssertGuest()
}

func TestUsersCanLoginAndLogout(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).
		AssertRedirectToRoute("dashboard").
		AssertAuthenticatedAs(&user)

	client.Post("/logout", nil).AssertRedirectToRoute("login").AssertGuest()
}

func TestLoginRejectsWrongPassword(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"errada"}}).AssertInvalid("email").AssertGuest()
}
