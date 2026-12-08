package feature_test

import (
	"testing"

	laravel "go.laravel.com"

	"app/tests"
)

func TestTheWelcomePageRenders(t *testing.T) {
	client := tests.New(t)

	client.Get("/").AssertOK().AssertViewIs("welcome").AssertSee(laravel.Version)
}

func TestLoggedInUsersGoHomeToDashboard(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, nil)

	client.ActingAs(user).Get("/").AssertRedirect("/dashboard")
}

func TestWelcomeButtonsListDashboardBeforeInventory(t *testing.T) {
	client := tests.New(t)

	client.Get("/").AssertOK().
		AssertSeeInOrder("Log in", "Dashboard", "Inventory")
}
