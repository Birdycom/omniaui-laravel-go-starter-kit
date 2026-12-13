package feature_test

import (
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/mailtest"

	"app/database/factories"
	"app/tests"
)

func TestSettingsRedirectsToTheProfile(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/settings").AssertRedirect("/settings/profile")
}

func TestTheProfilePageRenders(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/settings/profile").AssertOK().AssertInertia("settings/profile")
}

func TestUsersCanUpdateTheirProfile(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Patch("/settings/profile", url.Values{
		"name":  {"Customer 2"},
		"email": {user.Email},
	}).AssertRedirect("/settings/profile")

	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "name": "Customer 2"})
	client.AssertDatabaseMissing("users", db.Values{"id": user.ID, "email_verified_at": nil})
}

func TestChangingTheEmailResetsVerification(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	emails := mailtest.New(client)

	client.ActingAs(&user).Patch("/settings/profile", url.Values{
		"name":  {user.Name},
		"email": {"customer2@company1.example"},
	}).AssertRedirect("/settings/profile")

	client.AssertDatabaseHas("users", db.Values{
		"id":                user.ID,
		"email":             "customer2@company1.example",
		"email_verified_at": nil,
	})

	sent := emails.Queued[auth.VerificationEmail]()
	if len(sent) != 1 {
		t.Fatalf("expected 1 verification email, got %d", len(sent))
	}
}

func TestTheProfileNeedsAUniqueEmail(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	other := client.Create(factories.User)

	client.ActingAs(&user).From("/settings/profile").Patch("/settings/profile", url.Values{
		"email": {other.Email},
	}).AssertRedirectBackWithErrors("email")
}

func TestUsersCanChangeTheirPassword(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Put("/settings/password", url.Values{
		"current_password":      {"password"},
		"password":              {"new-password1"},
		"password_confirmation": {"new-password1"},
	}).AssertValid()

	client.NewBrowser().Post("/login", url.Values{
		"email":    {user.Email},
		"password": {"new-password1"},
	}).AssertAuthenticated()
}

func TestTheCurrentPasswordMustBeRight(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Put("/settings/password", url.Values{
		"current_password":      {"wrong-password"},
		"password":              {"new-password1"},
		"password_confirmation": {"new-password1"},
	}).AssertInvalid("current_password")
}

func TestTheAppearancePageRenders(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/settings/appearance").AssertOK().AssertInertia("settings/appearance")
}

func TestUsersCanDeleteTheirAccount(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	req := httptest.NewRequest("DELETE", "/settings/profile", strings.NewReader(url.Values{"password": {"password"}}.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	client.ActingAs(&user).Do(req).AssertRedirect("/")

	client.AssertDatabaseMissing("users", db.Values{"id": user.ID})
}

func TestDeletingNeedsThePassword(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	req := httptest.NewRequest("DELETE", "/settings/profile", strings.NewReader(url.Values{"password": {"wrong-password"}}.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	client.ActingAs(&user).Do(req).AssertInvalid("password")

	client.AssertDatabaseHas("users", db.Values{"id": user.ID})
}
