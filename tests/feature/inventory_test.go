package feature_test

import (
	"errors"
	"fmt"
	"net/url"
	"testing"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/db"
	"go.laravel.com/feature"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/commands"
	"app/database/factories"
	"app/features"
	"app/jobs"
	"app/models"
	"app/services"
	"app/tests"
)

// alertClose is the close button every dismissible alert ends with.
const alertClose = `<button type="button" class="btn-close" data-bs-dismiss="alert" aria-label="Close"></button>`

func createUser(t testing.TB, client *laraveltest.Client, mutate func(*models.User)) *models.User {
	t.Helper()
	user := client.Create(factories.User, func(user *models.User) {
		if mutate != nil {
			mutate(user)
		}
	})
	return &user
}

func createItem(t testing.TB, client *laraveltest.Client, user *models.User) *models.Inventory {
	t.Helper()
	item := client.Create(factories.Inventory, func(item *models.Inventory) {
		item.UserID = user.ID
	})
	return &item
}

func itemForm(name string, quantity int64, cost, productURL string) url.Values {
	return url.Values{
		"name":     {name},
		"quantity": {fmt.Sprint(quantity)},
		"cost":     {cost},
		"url":      {productURL},
	}
}

func findItem(t testing.TB, client *laraveltest.Client, id int64) models.Inventory {
	t.Helper()
	item, err := model.Query[models.Inventory]().WhereEq("id", id).Sole(client.Context())
	if err != nil {
		t.Fatalf("reading inventory item: %v", err)
	}
	return item
}

func countItems(t testing.TB, client *laraveltest.Client, user *models.User) int {
	t.Helper()
	items, err := model.Query[models.Inventory]().WhereEq("user_id", user.ID).Get(client.Context())
	if err != nil {
		t.Fatalf("counting inventory items: %v", err)
	}
	return len(items)
}

func fakePrices(client *laraveltest.Client, marketPrice float64) {
	httpclienttest.New(client).Respond("mpapi.tcgplayer.com/*", httpclienttest.JSON([]map[string]any{
		{"printingType": "Foil", "marketPrice": 99.99},
		{"printingType": "Normal", "marketPrice": marketPrice},
	}))
}

func TestGuestsAreRedirectedToLogin(t *testing.T) {
	client := tests.New(t)

	client.Get("/inventory").AssertRedirect("/login")
}

func TestUsersSeeOnlyTheirOwnInventory(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, nil)
	other := createUser(t, client, nil)
	client.Create(factories.Inventory, func(item *models.Inventory) {
		item.UserID = user.ID
		item.Name = "Black Lotus"
	})
	client.Create(factories.Inventory, func(item *models.Inventory) {
		item.UserID = other.ID
		item.Name = "Ancestral Recall"
	})

	client.ActingAs(user).Get("/inventory").AssertOK().
		AssertSee("Black Lotus").
		AssertDontSee("Ancestral Recall").
		AssertSee("aria-current=\"page\"").
		AssertSee("$19.99").
		AssertSee("bi-pencil")
}

func TestMoneyFormatsWithThousandsSeparators(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, nil)
	client.Create(factories.Inventory, func(item *models.Inventory) {
		item.UserID = user.ID
		item.Name = "Expensive Box"
		item.Cost = numeric.New(2395700, 2)
		item.CurrentPrice = numeric.New(2795700, 2)
	})

	client.ActingAs(user).Get("/inventory").AssertOK().
		AssertSee("$23,957.00").
		AssertSee("$27,957.00")
}

func TestNavListsDashboardBeforeInventory(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, nil)

	client.ActingAs(user).Get("/inventory").AssertOK().
		AssertSeeInOrder(`href="/dashboard"`, `href="/inventory"`)
}

func TestInventoryPaginates(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, nil)
	for i := 1; i <= 25; i++ {
		name := "Item " + fmt.Sprintf("%02d", i)
		client.Create(factories.Inventory, func(item *models.Inventory) {
			item.UserID = user.ID
			item.Name = name
		})
	}

	client.ActingAs(user).Get("/inventory").AssertOK().
		AssertSee("Item 01").
		AssertDontSee("Item 25").
		AssertSee("Page 1 of 2")

	client.ActingAs(user).Get("/inventory?page=2").AssertOK().
		AssertSee("Item 25").
		AssertDontSee("Item 01").
		AssertSee("Page 2 of 2")
}

func TestInventoryClampsBeyondLastPage(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, nil)
	createItem(t, client, user)

	client.ActingAs(user).Get("/inventory?page=99").AssertOK().
		AssertSee("Page 1 of 1")
}

func TestEmptyInventoryShowsEmptyMessage(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, nil)

	client.ActingAs(user).Get("/inventory").AssertOK().
		AssertSee(`<div class="alert alert-secondary" role="status">No items yet. <a href="/inventory/create" class="alert-link">Add your first item</a>.</div>`).
		AssertDontSee("No items found for user")
}

func TestInventoryRowsHaveTooltipsAndAlignedNumbers(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, nil)
	client.Create(factories.Inventory, func(item *models.Inventory) {
		item.UserID = user.ID
		item.Name = "Bolt"
		item.Quantity = 7
		item.CurrentPrice = numeric.New(4250, 2)
		item.Cost = numeric.New(1999, 2)
	})

	client.ActingAs(user).Get("/inventory").AssertOK().
		AssertSee(`aria-label="Edit Bolt" data-bs-title="Edit"`).
		AssertSee(`aria-label="Fetch price for Bolt" data-bs-title="Fetch price"`).
		AssertSee(`aria-label="Delete Bolt" data-bs-title="Delete"`).
		AssertSee(`<th scope="col" class="text-end">QTY</th><th scope="col" class="text-end">Price</th><th scope="col" class="text-end">Cost</th>`).
		AssertSee(`<td class="text-end">7</td>`).
		AssertSee(`<td class="text-end">$42.50</td>`).
		AssertSee(`<td class="text-end">$19.99</td>`)
}

func TestFormsShowCostAsMoneyAndExplainURL(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, nil)
	item := createItem(t, client, user)

	for _, path := range []string{"/inventory/create", fmt.Sprintf("/inventory/%d/edit", item.ID)} {
		client.ActingAs(user).Get(path).AssertOK().
			AssertSee(`<div class="input-group has-validation">`).
			AssertSee(`<span class="input-group-text">$</span>`).
			AssertSee(`aria-describedby="url-help"`).
			AssertSee(`<div class="form-text" id="url-help">The product page the price is read from.</div>`)
	}
}

func TestStoreCreatesItem(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, nil)

	client.ActingAs(user).
		Post("/inventory", itemForm("Lightning Bolt", 4, "19.99", "https://www.tcgplayer.com/product/12345/magic-test-card")).
		AssertRedirect("/inventory").
		AssertSessionHas("status", "Added Lightning Bolt.")

	client.ActingAs(user).Get("/inventory").AssertOK().AssertSee("Lightning Bolt")
	if got := countItems(t, client, user); got != 1 {
		t.Fatalf("expected 1 item, got %d", got)
	}
}

func TestStoreRejectsInvalidInput(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, nil)
	valid := "https://www.tcgplayer.com/product/12345/magic-test-card"

	cases := map[string]url.Values{
		"empty name":    itemForm("", 1, "1.00", valid),
		"name too long": itemForm(string(make([]byte, 101)), 1, "1.00", valid),
		"zero quantity": itemForm("Bolt", 0, "1.00", valid),
		"bad url":       itemForm("Bolt", 1, "1.00", "not-a-url"),
		"missing cost": url.Values{
			"name":     {"Bolt"},
			"quantity": {"1"},
			"url":      {valid},
		},
	}

	for name, form := range cases {
		t.Run(name, func(t *testing.T) {
			client.ActingAs(user).WithoutRedirects().Post("/inventory", form).AssertStatus(302)

			if got := countItems(t, client, user); got != 0 {
				t.Fatalf("expected no items after invalid input, got %d", got)
			}
		})
	}
}

func TestUpdateItem(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, nil)
	item := createItem(t, client, user)

	client.ActingAs(user).
		Patch(fmt.Sprintf("/inventory/%d", item.ID), url.Values{"name": {"Shock"}}).
		AssertRedirect("/inventory").
		AssertSessionHas("status", "Saved Shock.")

	if got := findItem(t, client, item.ID); got.Name != "Shock" {
		t.Fatalf("expected name Shock, got %q", got.Name)
	}
}

func TestUpdateChangesURL(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, nil)
	item := client.Create(factories.Inventory, func(item *models.Inventory) {
		item.UserID = user.ID
		item.CurrentPrice = numeric.New(4250, 2)
	})
	newURL := "https://www.tcgplayer.com/product/67890/magic-other-card"

	client.ActingAs(user).
		Patch(fmt.Sprintf("/inventory/%d", item.ID), url.Values{"url": {newURL}}).
		AssertRedirect("/inventory")

	got := findItem(t, client, item.ID)
	if got.URL != newURL {
		t.Fatalf("expected url %q, got %q", newURL, got.URL)
	}
	if !got.CurrentPrice.Equal(item.CurrentPrice) {
		t.Fatalf("expected price to stay %s, got %s", item.CurrentPrice.String(), got.CurrentPrice.String())
	}
}

func TestUpdateRejectsInvalidURL(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, nil)
	item := createItem(t, client, user)

	client.ActingAs(user).
		Patch(fmt.Sprintf("/inventory/%d", item.ID), url.Values{"url": {"not-a-url"}}).
		AssertInvalid("url")

	if got := findItem(t, client, item.ID); got.URL != item.URL {
		t.Fatalf("expected url to stay %q, got %q", item.URL, got.URL)
	}
}

func TestRefreshKeepsEditsMadeDuringTheFetch(t *testing.T) {
	client := tests.New(t)
	admin := createUser(t, client, func(user *models.User) { user.Role = "admin" })
	item := createItem(t, client, admin)
	editedURL := "https://www.tcgplayer.com/product/67890/magic-edited-card"

	// The user saves a new URL while the refresh is still fetching this item's price.
	httpclienttest.New(client).Respond("mpapi.tcgplayer.com/*", httpclienttest.AnswerFunc(func(*httpclienttest.Request) httpclienttest.Answer {
		if _, err := model.Query[models.Inventory]().WhereEq("id", item.ID).Update(client.Context(), db.Values{"url": editedURL}); err != nil {
			t.Errorf("editing item mid-fetch: %v", err)
		}
		return httpclienttest.JSON([]map[string]any{{"printingType": "Normal", "marketPrice": 12.5}})
	}))

	client.ActingAs(admin).Post("/inventory/refresh-all", nil).AssertRedirect("/inventory")

	got := findItem(t, client, item.ID)
	if got.URL != editedURL {
		t.Fatalf("refresh reverted the URL edit: got %q", got.URL)
	}
	if !got.CurrentPrice.Equal(numeric.New(1250, 2)) {
		t.Fatalf("expected price 12.50, got %s", got.CurrentPrice.String())
	}
}

func TestInvalidFieldsAreMarkedInvalid(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, nil)

	client.ActingAs(user).WithoutRedirects().
		Post("/inventory", itemForm("Bolt", 1, "1.00", "not-a-url")).
		AssertStatus(302)

	client.ActingAs(user).Get("/inventory/create").AssertOK().
		AssertSee(`aria-describedby="url-help url-error" aria-invalid="true"`).
		AssertDontSee(`aria-describedby="name-error"`)
}

func TestEditFormShowsURL(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, nil)
	item := createItem(t, client, user)

	client.ActingAs(user).Get(fmt.Sprintf("/inventory/%d/edit", item.ID)).AssertOK().
		AssertSee(`name="url"`).
		AssertSee(item.URL)
}

func TestUpdateRejectsOtherUsersItems(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, nil)
	other := createUser(t, client, nil)
	item := createItem(t, client, other)

	client.ActingAs(user).
		Patch(fmt.Sprintf("/inventory/%d", item.ID), url.Values{"name": {"Shock"}}).
		AssertStatus(404)

	if got := findItem(t, client, item.ID); got.Name == "Shock" {
		t.Fatal("other user's item was modified")
	}
}

func TestUpdateRejectsBadIDs(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, nil)

	client.ActingAs(user).Patch("/inventory/abc", url.Values{"name": {"Shock"}}).AssertStatus(400)
	client.ActingAs(user).Patch("/inventory/999999", url.Values{"name": {"Shock"}}).AssertStatus(404)
}

func TestDestroyItem(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, nil)
	other := createUser(t, client, nil)
	own := createItem(t, client, user)
	theirs := createItem(t, client, other)

	client.ActingAs(user).Delete(fmt.Sprintf("/inventory/%d", theirs.ID)).AssertStatus(404)
	client.ActingAs(user).Delete(fmt.Sprintf("/inventory/%d", own.ID)).
		AssertRedirect("/inventory").
		AssertSessionHas("status", "Deleted "+own.Name+".")

	if got := countItems(t, client, user); got != 0 {
		t.Fatalf("expected 0 items after delete, got %d", got)
	}
	if got := countItems(t, client, other); got != 1 {
		t.Fatalf("expected other's item to survive, got %d", got)
	}
}

func TestFetchPriceUpdatesItem(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, nil)
	item := createItem(t, client, user)
	fakePrices(client, 12.5)

	client.ActingAs(user).
		Patch(fmt.Sprintf("/inventory/%d/fetch-price", item.ID), nil).
		AssertRedirect("/inventory")

	if got := findItem(t, client, item.ID); !got.CurrentPrice.Equal(numeric.New(1250, 2)) {
		t.Fatalf("expected price 12.50, got %s", got.CurrentPrice.String())
	}
}

func TestFetchPriceHandlesUnfetchableURL(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, nil)
	item := client.Create(factories.Inventory, func(item *models.Inventory) {
		item.UserID = user.ID
		item.URL = "https://example.com/not-a-product"
	})
	fakePrices(client, 12.5)

	client.ActingAs(user).
		Patch(fmt.Sprintf("/inventory/%d/fetch-price", item.ID), nil).
		AssertRedirect("/inventory").
		AssertSessionHas("error", "Couldn't fetch a price for "+item.Name+". Check its URL.")

	if got := findItem(t, client, item.ID); !got.CurrentPrice.Equal(numeric.New(0, 0)) {
		t.Fatalf("expected price to stay 0.00, got %s", got.CurrentPrice.String())
	}
}

func TestFlashedMessagesAreDismissibleAlerts(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, nil)

	client.ActingAs(user).
		WithSession(map[string]any{"error": "Couldn't fetch a price for Bolt. Check its URL.", "status": "Saved Bolt."}).
		Get("/inventory").AssertOK().
		AssertSee(`<div class="alert alert-danger alert-dismissible fade show" role="alert">`).
		AssertSee("Couldn&#39;t fetch a price for Bolt. Check its URL.").
		AssertSee(`<div class="alert alert-success alert-dismissible fade show" role="status">`).
		AssertSee("Saved Bolt.").
		AssertSee(`data-bs-dismiss="alert"`).
		AssertDontSee(`aria-label="Dismiss notification"`)
}

func TestDeleteAsksForConfirmation(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, nil)
	item := createItem(t, client, user)

	client.ActingAs(user).Get("/inventory").AssertOK().
		AssertSee(`id="deleteItemModal" data-bs-backdrop="static"`).
		AssertSee(`data-bs-target="#deleteItemModal"`).
		AssertSee(fmt.Sprintf(`data-delete-url="/inventory/%d"`, item.ID)).
		AssertSee(`data-item-name="` + item.Name + `"`)
}

func TestRefreshAllIsAdminOnlyByDefault(t *testing.T) {
	client := tests.New(t)
	user := createUser(t, client, nil)
	fakePrices(client, 12.5)
	item := createItem(t, client, user)

	client.ActingAs(user).Post("/inventory/refresh-all", nil).AssertStatus(403)

	if got := findItem(t, client, item.ID); !got.CurrentPrice.Equal(numeric.New(0, 0)) {
		t.Fatal("prices changed without a refresh")
	}
}

func TestAdminCanRefreshAll(t *testing.T) {
	client := tests.New(t)
	admin := createUser(t, client, func(user *models.User) { user.Role = "admin" })
	fakePrices(client, 12.5)
	item := createItem(t, client, admin)

	client.ActingAs(admin).Post("/inventory/refresh-all", nil).AssertRedirect("/inventory")

	if got := findItem(t, client, item.ID); !got.CurrentPrice.Equal(numeric.New(1250, 2)) {
		t.Fatalf("expected price 12.50, got %s", got.CurrentPrice.String())
	}
}

func TestAdminSeesRefreshReportAfterRefreshAll(t *testing.T) {
	client := tests.New(t)
	admin := createUser(t, client, func(user *models.User) { user.Role = "admin" })
	fakePrices(client, 12.5)
	client.Create(factories.Inventory, func(item *models.Inventory) {
		item.UserID = admin.ID
		item.Name = "Good Box"
	})
	client.Create(factories.Inventory, func(item *models.Inventory) {
		item.UserID = admin.ID
		item.Name = "Bad Box"
		item.URL = "https://example.com/not-a-product"
	})

	client.ActingAs(admin).Post("/inventory/refresh-all", nil).
		AssertRedirect("/inventory").
		AssertSessionHas("status", "Price refresh finished: updated 1 of 2, failed 1: Bad Box")

	client.ActingAs(admin).Get("/inventory").AssertOK().
		AssertSee("Last price refresh: updated 1 of 2, failed 1: Bad Box").
		AssertSee("Failed items (1)").
		AssertSee(`data-bs-toggle="collapse" data-bs-target="#failedItems"`).
		AssertSee(`<div class="collapse" id="failedItems">`).
		AssertSee(`<div class="alert alert-warning alert-dismissible fade show" role="status">`).
		AssertSeeInOrder(`role="status">Last price refresh`, `id="failedItems"`, alertClose, `<div class="table-responsive">`).
		AssertDontSee("<details")
}

func TestRefreshFailureNamesAreFullyListed(t *testing.T) {
	client := tests.New(t)
	admin := createUser(t, client, func(user *models.User) { user.Role = "admin" })
	fakePrices(client, 12.5)
	client.Create(factories.Inventory, func(item *models.Inventory) {
		item.UserID = admin.ID
		item.Name = "Good Box"
	})
	for _, name := range []string{"Bad 01", "Bad 02", "Bad 03", "Bad 04", "Bad 05", "Bad 06"} {
		name := name
		client.Create(factories.Inventory, func(item *models.Inventory) {
			item.UserID = admin.ID
			item.Name = name
			item.URL = "https://example.com/not-a-product"
		})
	}

	client.ActingAs(admin).Post("/inventory/refresh-all", nil).
		AssertRedirect("/inventory").
		AssertSessionHas("status", "Price refresh finished: updated 1 of 7, failed 6: Bad 01, Bad 02, Bad 03, Bad 04, Bad 05, Bad 06")

	client.ActingAs(admin).Get("/inventory").AssertOK().
		AssertSee("updated 1 of 7, failed 6: Bad 01, Bad 02, Bad 03, Bad 04, Bad 05, and 1 more").
		AssertSee("Failed items (6)")
}

func TestFinishedRefreshDeliveredOnLaterRequest(t *testing.T) {
	client := tests.New(t)
	admin := createUser(t, client, func(user *models.User) { user.Role = "admin" })
	storePendingRefresh(t, client, "run-b")
	if err := cache.Put(client.Context(), services.RefreshReportKey, services.RefreshReport{RunID: "run-b", Updated: 3, Failed: 1, Total: 4, FailedNames: []string{"Late Box"}, FinishedAt: time.Now()}, services.RefreshReportTTL); err != nil {
		t.Fatalf("storing refresh report: %v", err)
	}

	client.ActingAs(admin).Get("/inventory").AssertOK().
		AssertSee(`<div class="alert alert-success alert-dismissible fade show" role="status">` + "\n    Price refresh finished: updated 3 of 4, failed 1: Late Box\n    " + alertClose + "\n</div>")

	client.ActingAs(admin).Get("/inventory").AssertOK().
		AssertDontSee("Price refresh finished:").
		AssertSee("Last price refresh: updated 3 of 4, failed 1: Late Box")
}

func TestAnotherRunsReportLeavesRefreshRunning(t *testing.T) {
	client := tests.New(t)
	admin := createUser(t, client, func(user *models.User) { user.Role = "admin" })
	storePendingRefresh(t, client, "run-b")
	if err := cache.Put(client.Context(), services.RefreshReportKey, services.RefreshReport{RunID: "run-a", Updated: 4, Total: 4, FinishedAt: time.Now().Add(time.Minute)}, services.RefreshReportTTL); err != nil {
		t.Fatalf("storing refresh report: %v", err)
	}

	for range 2 {
		client.ActingAs(admin).Get("/inventory").AssertOK().
			AssertSee("Price refresh running").
			AssertDontSee("Price refresh finished:")
	}
}

func TestFailedRefreshShowsFailureOnce(t *testing.T) {
	client := tests.New(t)
	admin := createUser(t, client, func(user *models.User) { user.Role = "admin" })
	storePendingRefresh(t, client, "run-b")

	if err := (jobs.RefreshPrices{RunID: "run-b"}).Failed(client.Context(), errors.New("inventory query failed")); err != nil {
		t.Fatalf("recording refresh failure: %v", err)
	}

	client.ActingAs(admin).Get("/inventory").AssertOK().
		AssertSee(`<div class="alert alert-danger alert-dismissible fade show" role="alert">` + "\n    Price refresh failed. The worker logs have the error.\n    " + alertClose + "\n</div>").
		AssertDontSee("Price refresh running")
	client.ActingAs(admin).Get("/inventory").AssertOK().
		AssertDontSee("Price refresh failed.").
		AssertDontSee("Price refresh running")

	if stale, err := commands.PricesAreStale(client.Context()); err != nil || !stale {
		t.Fatalf("PricesAreStale() = %v, %v; want true after a failed run", stale, err)
	}
}

func TestSaveFailuresAreNamed(t *testing.T) {
	client := tests.New(t)
	admin := createUser(t, client, func(user *models.User) { user.Role = "admin" })
	fakePrices(client, 1e9)
	client.Create(factories.Inventory, func(item *models.Inventory) {
		item.UserID = admin.ID
		item.Name = "Huge Box"
	})

	client.ActingAs(admin).Post("/inventory/refresh-all", nil).
		AssertRedirect("/inventory").
		AssertSessionHas("status", "Price refresh finished: updated 0 of 1, failed 1: Huge Box")
}

func storePendingRefresh(t *testing.T, client *laraveltest.Client, runID string) {
	t.Helper()
	if err := cache.Put(client.Context(), services.RefreshPendingKey, services.RefreshPending{RunID: runID, StartedAt: time.Now()}, services.RefreshPendingTTL); err != nil {
		t.Fatalf("storing pending refresh: %v", err)
	}
}

func TestPendingRefreshShowsRunningNotice(t *testing.T) {
	client := tests.New(t)
	admin := createUser(t, client, func(user *models.User) { user.Role = "admin" })
	if err := cache.Put(client.Context(), services.RefreshPendingKey, services.RefreshPending{StartedAt: time.Now()}, services.RefreshPendingTTL); err != nil {
		t.Fatalf("storing pending refresh: %v", err)
	}

	client.ActingAs(admin).Get("/inventory").AssertOK().
		AssertSee(`<div class="alert alert-info" role="status"><span class="spinner-border spinner-border-sm me-2" aria-hidden="true"></span>Price refresh running`)
}

func TestRefreshReportHiddenFromNonAdmins(t *testing.T) {
	client := tests.New(t)
	feature.Fake(client.Context(), features.RefreshAllOpen, true)
	user := createUser(t, client, nil)
	fakePrices(client, 12.5)
	client.Create(factories.Inventory, func(item *models.Inventory) {
		item.UserID = user.ID
		item.Name = "Good Box"
	})
	client.Create(factories.Inventory, func(item *models.Inventory) {
		item.UserID = user.ID
		item.Name = "Bad Box"
		item.URL = "https://example.com/not-a-product"
	})

	client.ActingAs(user).Post("/inventory/refresh-all", nil).
		AssertRedirect("/inventory").
		AssertSessionHas("status", "Price refresh queued.")

	client.ActingAs(user).Get("/inventory").AssertOK().
		AssertDontSee("Last price refresh").
		AssertDontSee("failed 1")
}

func TestRefreshAllOpensViaFeatureFlag(t *testing.T) {
	client := tests.New(t)
	feature.Fake(client.Context(), features.RefreshAllOpen, true)
	user := createUser(t, client, nil)
	fakePrices(client, 12.5)
	item := createItem(t, client, user)

	client.ActingAs(user).Post("/inventory/refresh-all", nil).AssertRedirect("/inventory")

	if got := findItem(t, client, item.ID); !got.CurrentPrice.Equal(numeric.New(1250, 2)) {
		t.Fatalf("expected price 12.50, got %s", got.CurrentPrice.String())
	}
}
