package feature_test

import (
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/mailtest"

	"app/database/factories"
	"app/tests"
)

func TestTheLoginPageRenders(t *testing.T) {
	client := tests.New(t)
	client.Get("/login").AssertOK().AssertInertia("auth/login")
}

func TestUsersCanLogIn(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).
		AssertRedirect("/dashboard").AssertAuthenticatedAs(&user)
}

func TestUsersCannotLogInWithAWrongPassword(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	client.Post("/login", url.Values{"email": {user.Email}, "password": {"wrong-password"}}).
		AssertGuest().AssertInvalid("email")
}

func TestUsersCanLogOut(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	client.ActingAs(&user).Post("/logout", nil).AssertRedirect("/").AssertGuest()
}

func TestGuestsAreSentToTheLoginPage(t *testing.T) {
	client := tests.New(t)
	client.Get("/dashboard").AssertRedirect("/login")
}

func TestTheRegisterPageRenders(t *testing.T) {
	client := tests.New(t)
	client.Get("/register").AssertOK().AssertInertia("auth/register")
}

func TestNewUsersCanRegister(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	form := url.Values{
		"name":                  {"Customer 1"},
		"email":                 {"Customer1@Company1.example"},
		"password":              {"password123"},
		"password_confirmation": {"password123"},
	}
	client.Post("/register", form).AssertRedirect("/dashboard").AssertAuthenticated()
	client.AssertDatabaseHas("users", db.Values{"email": "customer1@company1.example"})
	sent := emails.Queued[auth.VerificationEmail]()
	if len(sent) != 1 {
		t.Fatalf("expected 1 verification email, got %d", len(sent))
	}
}

func TestRegistrationNeedsAUniqueEmail(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	form := url.Values{
		"name":                  {"Customer 1"},
		"email":                 {user.Email},
		"password":              {"password123"},
		"password_confirmation": {"password123"},
	}
	client.From("/register").Post("/register", form).AssertRedirectBackWithErrors("email")
}

func TestTheForgotPasswordPageRenders(t *testing.T) {
	client := tests.New(t)
	client.Get("/forgot-password").AssertOK().AssertInertia("auth/forgot-password")
}

func TestUsersCanResetTheirPassword(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	emails := mailtest.New(client)
	client.Post("/forgot-password", url.Values{"email": {user.Email}})
	sent := emails.Queued[auth.ResetPasswordEmail]()
	if len(sent) != 1 {
		t.Fatalf("expected 1 reset email, got %d", len(sent))
	}
	link, err := url.Parse(sent[0].Mailable.URL)
	if err != nil {
		t.Fatalf("could not parse reset link: %v", err)
	}
	token := strings.TrimPrefix(link.Path, "/reset-password/")
	client.Get(link.RequestURI()).AssertOK().AssertInertia("auth/reset-password")
	form := url.Values{
		"token":                 {token},
		"email":                 {user.Email},
		"password":              {"new-password1"},
		"password_confirmation": {"new-password1"},
	}
	client.Post("/reset-password", form).AssertRedirect("/login")
	client.NewBrowser().Post("/login", url.Values{"email": {user.Email}, "password": {"new-password1"}}).
		AssertAuthenticated()
}
