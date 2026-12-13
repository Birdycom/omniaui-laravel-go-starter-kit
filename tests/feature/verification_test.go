package feature_test

import (
	"net/url"
	"strconv"
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/mailtest"

	"app/database/factories"
	"app/tests"
)

func TestUnverifiedUsersAreSentToTheNotice(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.Unverified))

	client.ActingAs(&user).Get("/dashboard").AssertRedirect("/verify-email")
}

func TestTheVerificationNoticeRenders(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.Unverified))

	client.ActingAs(&user).Get("/verify-email").AssertOK().AssertInertia("auth/verify-email")
}

func TestVerifiedUsersSkipTheNotice(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/verify-email").AssertRedirect("/dashboard")
}

func TestUsersCanAskForANewLink(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.Unverified))
	emails := mailtest.New(client)

	client.ActingAs(&user).Post("/email/verification-notification", nil).
		AssertSessionHas("status", "verification-link-sent")

	sent := emails.Queued[auth.VerificationEmail]()
	if len(sent) != 1 {
		t.Fatalf("expected 1 verification email, got %d", len(sent))
	}
}

func TestUsersCanVerifyTheirEmail(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.Unverified))
	emails := mailtest.New(client)

	client.ActingAs(&user).Post("/email/verification-notification", nil).
		AssertSessionHas("status", "verification-link-sent")

	sent := emails.Queued[auth.VerificationEmail]()
	link, err := url.Parse(sent[0].Mailable.URL)
	if err != nil {
		t.Fatalf("could not parse verification link: %v", err)
	}

	client.ActingAs(&user).Get(link.RequestURI()).AssertRedirect("/dashboard")

	client.AssertDatabaseMissing("users", db.Values{"id": user.ID, "email_verified_at": nil})
}

func TestAnInvalidLinkDoesNotVerify(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.Unverified))

	client.ActingAs(&user).Get("/verify-email/" + strconv.FormatInt(user.ID, 10) + "/wrong-hash").
		AssertRedirect("/verify-email")

	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "email_verified_at": nil})
}
