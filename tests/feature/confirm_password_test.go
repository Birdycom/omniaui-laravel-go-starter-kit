package feature_test

import (
	"net/url"
	"testing"

	"app/database/factories"
	"app/tests"
)

func TestTheSecurityPageAsksForThePassword(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/settings/security").AssertRedirect("/user/confirm-password")
}

func TestTheConfirmPasswordPageRenders(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/user/confirm-password").AssertOK().AssertInertia("auth/confirm-password")
}

func TestAConfirmedPasswordOpensTheSecurityPage(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	c := client.ActingAs(&user)
	c.Get("/settings/security")
	c.Post("/user/confirm-password", url.Values{"password": {"password"}}).
		AssertRedirect("/settings/security")

	c.Get("/settings/security").AssertOK().AssertInertia("settings/security")
}

func TestAWrongPasswordIsRejected(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	c := client.ActingAs(&user)
	c.Post("/user/confirm-password", url.Values{"password": {"wrong-password"}}).
		AssertInvalid("password")
}
