package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/auth/social"
	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/database/factories"
	"app/handlers/sociallogin"
	"app/models"
	"app/tests"
)

func githubProfile() *social.Profile {
	return &social.Profile{
		ID:            "github-123",
		Name:          "Taylor Otwell",
		Nickname:      "taylorotwell",
		Email:         "taylor@laravel.com",
		EmailVerified: true,
	}
}

func TestLoginPageShowsProviders(t *testing.T) {
	client := tests.New(t)

	client.Get("/login").AssertOK().
		AssertSee("Continue with GitHub").
		AssertSee("Continue with Discord").
		AssertSee("Close navigation")
}

func TestLoggedInUsersLeaveTheLoginPage(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, nil)

	client.ActingAs(user).Get("/login").AssertRedirect("/dashboard")
}

func TestPeopleCanSignUpWithGitHub(t *testing.T) {
	client := tests.New(t)
	github := client.FakeSocial(social.GitHub, githubProfile())

	github.Get("/auth/github/redirect").AssertRedirect("https://social.fake/github/authorize")
	github.Get("/auth/github/callback").AssertRedirect("/dashboard")

	client.Get("/dashboard").AssertOK().AssertSee("Taylor Otwell")
	client.AssertDatabaseHas("users", db.Values{
		"email":       "taylor@laravel.com",
		"provider":    "github",
		"provider_id": "github-123",
	})
}

func TestReturningGitHubUsersLogBackIn(t *testing.T) {
	client := tests.New(t)
	existing := client.Create(factories.User, func(user *models.User) {
		user.Email = "taylor@laravel.com"
	})
	github := client.FakeSocial(social.GitHub, githubProfile())

	github.Get("/auth/github/callback").AssertRedirect("/dashboard")

	client.AssertDatabaseMissing("users", db.Values{"email": "taylor@laravel.com", "id": existing.ID + 1})
	client.Get("/dashboard").AssertOK()
}

func TestUnverifiedEmailsCannotSignUp(t *testing.T) {
	client := tests.New(t)
	profile := githubProfile()
	profile.EmailVerified = false
	github := client.FakeSocial(social.GitHub, profile)

	github.Get("/auth/github/callback").AssertRedirect("/login").
		AssertSessionHas("error", "We couldn't confirm your email address.").
		AssertSee(`<div class="alert alert-danger alert-dismissible fade show" role="alert">`).
		AssertSee("We couldn&#39;t confirm your email address.")

	client.AssertDatabaseMissing("users", db.Values{"email": "taylor@laravel.com"})
}

func TestCancelledLoginsReturnToLogin(t *testing.T) {
	client := tests.New(t)

	client.FakeSocialDenied(social.GitHub).Get("/auth/github/callback").AssertRedirect("/login")
}

func TestUnknownProvidersAreNotFound(t *testing.T) {
	client := tests.New(t)

	client.Get("/auth/twitter/redirect").AssertStatus(404)
}

func TestPeopleCanLogOut(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, nil)

	signedIn := client.ActingAs(user)
	signedIn.Get("/dashboard").AssertOK()
	signedIn.Post("/logout", nil).AssertRedirect("/login")

	client.Get("/dashboard").AssertRedirect("/login")
}

func TestBannedUsersAreLoggedOut(t *testing.T) {
	client := tests.New(t)
	github := client.FakeSocial(social.GitHub, githubProfile())
	github.Get("/auth/github/callback").AssertRedirect("/dashboard")
	client.Get("/dashboard").AssertOK()

	users, err := model.Query[models.User]().WhereEq("email", "taylor@laravel.com").Get(client.Context())
	if err != nil {
		t.Fatalf("reading user: %v", err)
	}
	if err := model.Update(client.Context(), &users[0], db.Values{"banned": true}); err != nil {
		t.Fatalf("banning user: %v", err)
	}

	client.WithoutRedirects().Get("/inventory").AssertRedirect("/login")
	client.Get("/inventory").AssertRedirect("/login")
	client.Get("/dashboard").AssertRedirect("/login")
}

func TestExpiredBansAllowAccess(t *testing.T) {
	client := tests.New(t)
	past := time.Now().Add(-time.Hour)
	user := createUser(t, client, func(user *models.User) {
		user.Banned = true
		user.BanExpires = &past
	})

	client.ActingAs(user).Get("/inventory").AssertOK()
}

func TestBannedUsersCannotLogBackIn(t *testing.T) {
	client := tests.New(t)
	client.Create(factories.User, func(user *models.User) {
		user.Email = "banned@example.com"
		user.Banned = true
	})
	profile := githubProfile()
	profile.Email = "banned@example.com"
	github := client.FakeSocial(social.GitHub, profile)

	github.Get("/auth/github/callback").AssertRedirect("/login").
		AssertSessionHas("error", "This account has been banned.").
		AssertSee(`<div class="alert alert-danger alert-dismissible fade show" role="alert">`).
		AssertSee("This account has been banned.").
		AssertDontSee(`alert-success`)

	client.Get("/dashboard").AssertRedirect("/login")
}

func TestAdminEmailsArePromotedOnLogin(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"ADMIN_EMAILS": "boss@example.com"}))
	profile := githubProfile()
	profile.Email = "boss@example.com"
	github := client.FakeSocial(social.GitHub, profile)

	github.Get("/auth/github/callback").AssertRedirect("/dashboard")

	client.AssertDatabaseHas("users", db.Values{"email": "boss@example.com", "role": "admin"})
}

func TestDashboardShowsTotals(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, nil)
	createItem(t, client, user)

	client.ActingAs(user).Get("/dashboard").AssertOK().
		AssertSee("Dashboard").
		AssertViewHas("Summary.ItemCount", 1).
		AssertSee("$0.00").
		AssertSee("$19.99").
		AssertSee("-$19.99").
		AssertDontSee("$-19.99").
		AssertSee(`<p class="card-text fs-4 mb-0 text-danger">-$19.99</p>`).
		AssertSee(`<p class="card-text fs-4 mb-0 text-danger">-100.00%</p>`).
		AssertSee("<svg")
}

func TestDashboardShowsGainsWithSignAndTone(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, nil)
	client.Create(factories.Inventory, func(item *models.Inventory) {
		item.UserID = user.ID
		item.Cost = numeric.New(1000, 2)
		item.CurrentPrice = numeric.New(123400, 2)
	})

	client.ActingAs(user).Get("/dashboard").AssertOK().
		AssertSee(`<p class="card-text fs-4 mb-0 text-success">&#43;$1,224.00</p>`).
		AssertSee(`<p class="card-text fs-4 mb-0 text-success">&#43;12240.00%</p>`)
}

func TestDashboardShowsZeroGainWithoutTone(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, nil)
	client.Create(factories.Inventory, func(item *models.Inventory) {
		item.UserID = user.ID
		item.Cost = numeric.New(1000, 2)
		item.CurrentPrice = numeric.New(1000, 2)
	})

	client.ActingAs(user).Get("/dashboard").AssertOK().
		AssertSee(`<p class="card-text fs-4 mb-0">$0.00</p>`).
		AssertSee(`<p class="card-text fs-4 mb-0">&#43;0.00%</p>`).
		AssertDontSee("text-success").
		AssertDontSee("text-danger")
}

func TestEmptyDashboardShowsEmptyState(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, nil)

	client.ActingAs(user).Get("/dashboard").AssertOK().
		AssertSee(`<div class="alert alert-secondary" role="status">No items yet. <a href="/inventory/create" class="alert-link">Add your first item</a>.</div>`)
}

func TestDiscordUserMapping(t *testing.T) {
	client := tests.New(t)
	httpclienttest.New(client).Respond("discord.com/api/users/@me", httpclienttest.JSON(map[string]any{
		"id":          "discord-456",
		"username":    "taylor",
		"global_name": "Taylor Otwell",
		"email":       "taylor@laravel.com",
		"verified":    true,
	}))

	profile, err := sociallogin.DiscordUser(client.Context(), social.Token{Access: "test-token"})
	if err != nil {
		t.Fatalf("mapping discord user: %v", err)
	}

	if profile.ID != "discord-456" || profile.Nickname != "taylor" || profile.Name != "Taylor Otwell" {
		t.Fatalf("unexpected profile: %+v", profile)
	}
	if profile.Email != "taylor@laravel.com" || !profile.EmailVerified {
		t.Fatalf("unexpected email: %+v", profile)
	}
}

func TestPeopleCanSignUpWithDiscord(t *testing.T) {
	client := tests.New(t)
	discord := client.FakeSocial(social.Provider("discord"), &social.Profile{
		ID:            "discord-456",
		Name:          "Taylor Otwell",
		Nickname:      "taylor",
		Email:         "taylor@laravel.com",
		EmailVerified: true,
	})

	discord.Get("/auth/discord/redirect").AssertRedirect("https://social.fake/discord/authorize")
	discord.Get("/auth/discord/callback").AssertRedirect("/dashboard")

	client.AssertDatabaseHas("users", db.Values{
		"email":       "taylor@laravel.com",
		"provider":    "discord",
		"provider_id": "discord-456",
	})
}

func TestSecondProviderLinksByEmail(t *testing.T) {
	client := tests.New(t)
	github := client.FakeSocial(social.GitHub, githubProfile())
	github.Get("/auth/github/callback").AssertRedirect("/dashboard")
	github.Post("/logout", nil)

	discordProfile := githubProfile()
	discordProfile.ID = "discord-456"
	discord := client.FakeSocial(social.Provider("discord"), discordProfile)
	discord.Get("/auth/discord/callback").AssertRedirect("/dashboard")

	users, err := model.Query[models.User]().WhereEq("email", "taylor@laravel.com").Get(client.Context())
	if err != nil {
		t.Fatalf("counting users: %v", err)
	}
	if len(users) != 1 {
		t.Fatalf("expected one merged user, got %d", len(users))
	}
	client.AssertDatabaseHas("users", db.Values{"email": "taylor@laravel.com", "provider": "github"})
}

func TestDashboardOmitsHoldingsTable(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, nil)
	createItem(t, client, user)
	bare := createUser(t, client, nil)

	client.ActingAs(user).Get("/dashboard").AssertOK().
		AssertSee("Market value").
		AssertSee("<svg").
		AssertDontSee("quantity-weighted").
		AssertDontSee("Add your first item")

	client.ActingAs(bare).Get("/dashboard").AssertOK().
		AssertSee("Add your first item")
}

func TestDashboardLinksFromLogin(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, nil)

	client.ActingAs(user).Get(client.Route("dashboard")).AssertOK().AssertSee("Dashboard")
}
