package feature_test

import (
	"net/http/httptest"
	"testing"

	"app/database/factories"
	"app/tests"
)

func TestTheSidebarIsOpenByDefault(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/dashboard").AssertOK().AssertProp("sidebarOpen", true)
}

func TestTheSidebarRemembersItWasClosed(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	// The browser sends the cookie as the frontend wrote it: not encrypted.
	request := httptest.NewRequest("GET", "/dashboard", nil)
	request.Header.Set("Cookie", "sidebar_state=false")

	client.ActingAs(&user).Do(request).AssertOK().AssertProp("sidebarOpen", false)
}
