package inventory

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"go.laravel.com/cache"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/feature"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/queue"
	"go.laravel.com/str"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/features"
	"app/jobs"
	"app/models"
	"app/services"
)

type StoreInventory struct {
	Name     string          `json:"name"`
	Quantity int64           `json:"quantity"`
	Cost     numeric.Decimal `json:"cost"`
	URL      string          `json:"url"`
}

func (f *StoreInventory) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(100)),
		rule.Field(&f.Quantity, rule.Required, rule.Min(1)),
		rule.Field(&f.Cost, rule.Required, rule.Min(0)),
		rule.Field(&f.URL, rule.Required, rule.URL),
	)
}

type UpdateInventory struct {
	Name     validation.Sometimes[string]          `json:"name"`
	Quantity validation.Sometimes[int64]           `json:"quantity"`
	Cost     validation.Sometimes[numeric.Decimal] `json:"cost"`
	URL      validation.Sometimes[string]          `json:"url"`
}

func (f *UpdateInventory) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(100)),
		rule.Field(&f.Quantity, rule.Required, rule.Min(1)),
		rule.Field(&f.Cost, rule.Required, rule.Min(0)),
		rule.Field(&f.URL, rule.Required, rule.URL),
	)
}

type PageLink struct {
	Number  int
	URL     string
	Current bool
}

type IndexPage struct {
	Items           []models.Inventory
	RefreshOpen     bool
	IsAdmin         bool
	RefreshNotice   string
	RefreshFailed   []string
	RefreshFinished string
	RefreshRunning  bool
	RefreshErrored  bool
	Page            int
	LastPage        int
	Total           int
	PrevURL         string
	NextURL         string
	Pages           []PageLink
}

const inventoryPageSize = 20

func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	paginator, err := model.Query[models.Inventory]().
		WhereEq("user_id", user.ID).
		OrderBy("name").
		OrderBy("id").
		Paginate(r, r.Page(inventoryPageSize))
	if err != nil {
		return web.Fail(err)
	}

	if paginator.LastPage() > 0 && paginator.CurrentPage() > paginator.LastPage() {
		return web.Redirect(paginator.URL(paginator.LastPage()))
	}

	open, err := feature.Active(r, features.RefreshAllOpen)
	if err != nil {
		return web.Fail(err)
	}

	pages := make([]PageLink, 0, paginator.LastPage())
	for number := 1; number <= paginator.LastPage(); number++ {
		pages = append(pages, PageLink{
			Number:  number,
			URL:     paginator.URL(number),
			Current: number == paginator.CurrentPage(),
		})
	}

	page := IndexPage{
		Items:       paginator.Items(),
		RefreshOpen: open,
		IsAdmin:     user.IsAdmin(),
		Page:        paginator.CurrentPage(),
		LastPage:    paginator.LastPage(),
		Total:       paginator.Total(),
		PrevURL:     paginator.PreviousPageURL(),
		NextURL:     paginator.NextPageURL(),
		Pages:       pages,
	}
	if user.IsAdmin() {
		if pending, ok, err := cache.Get[services.RefreshPending](r, services.RefreshPendingKey); err == nil && ok {
			if report, ok := pendingReport(r, pending.RunID); ok {
				page.RefreshFinished = "Price refresh finished: " + describeRefresh(report)
				_ = cache.Forget(r, services.RefreshPendingKey)
			} else if failure, ok, err := cache.Get[services.RefreshFailure](r, services.RefreshFailureKey); err == nil && ok && failure.RunID == pending.RunID {
				page.RefreshErrored = true
				_ = cache.Forget(r, services.RefreshPendingKey)
			} else {
				page.RefreshRunning = true
			}
		}
		if report, ok, err := cache.Get[services.RefreshReport](r, services.RefreshReportKey); err == nil && ok {
			page.RefreshNotice = "Last price refresh: " + describeRefreshShort(report)
			page.RefreshFailed = report.FailedNames
		}
	}

	return web.View("inventory.index", page)
}

func pendingReport(r *web.Request, runID string) (services.RefreshReport, bool) {
	report, ok, err := cache.Get[services.RefreshReport](r, services.RefreshReportKey)
	if err != nil || !ok || report.RunID != runID {
		return services.RefreshReport{}, false
	}

	return report, true
}

func describeRefresh(report services.RefreshReport) string {
	line := fmt.Sprintf("updated %d of %d, failed %d", report.Updated, report.Total, report.Failed)
	if len(report.FailedNames) == 0 {
		return line
	}
	return line + ": " + strings.Join(report.FailedNames, ", ")
}

func describeRefreshShort(report services.RefreshReport) string {
	line := fmt.Sprintf("updated %d of %d, failed %d", report.Updated, report.Total, report.Failed)
	if len(report.FailedNames) == 0 {
		return line
	}
	shown := report.FailedNames
	extra := ""
	if len(shown) > 5 {
		extra = fmt.Sprintf(", and %d more", len(shown)-5)
		shown = shown[:5]
	}
	return line + ": " + strings.Join(shown, ", ") + extra
}

func Create(r *web.Request) *web.Response {
	return web.View("inventory.create", nil)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreInventory]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	item := models.Inventory{
		UserID:   user.ID,
		Name:     form.Name,
		Quantity: form.Quantity,
		Cost:     form.Cost,
		URL:      form.URL,
	}
	if err := model.Create(r, &item); err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/inventory").With("status", "Added "+item.Name+".")
}

func Edit(r *web.Request) *web.Response {
	item, err := findItem(r)
	if err != nil {
		return err
	}

	return web.View("inventory.edit", item)
}

func Update(r *web.Request) *web.Response {
	item, failure := findItem(r)
	if failure != nil {
		return failure
	}

	form, err := r.Validate[UpdateInventory]()
	if err != nil {
		return web.Fail(err)
	}

	if name, ok := form.Name.Get(); ok {
		item.Name = name
	}
	if quantity, ok := form.Quantity.Get(); ok {
		item.Quantity = quantity
	}
	if cost, ok := form.Cost.Get(); ok {
		item.Cost = cost
	}
	if productURL, ok := form.URL.Get(); ok {
		item.URL = productURL
	}
	if err := model.Save(r, &item); err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/inventory").With("status", "Saved "+item.Name+".")
}

func Destroy(r *web.Request) *web.Response {
	item, failure := findItem(r)
	if failure != nil {
		return failure
	}

	if err := model.Delete(r, &item); err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/inventory").With("status", "Deleted "+item.Name+".")
}

func FetchPrice(r *web.Request) *web.Response {
	item, failure := findItem(r)
	if failure != nil {
		return failure
	}

	price, ok, err := services.From(r).FetchMarketPrice(r, item.URL)
	if err != nil {
		return web.Fail(err)
	}
	if !ok {
		return web.Redirect("/inventory").With("error", "Couldn't fetch a price for "+item.Name+". Check its URL.")
	}

	item.CurrentPrice = price
	if err := model.Save(r, &item); err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/inventory").With("status", "Price updated.")
}

func RefreshAll(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	open, err := feature.Active(r, features.RefreshAllOpen)
	if err != nil {
		return web.Fail(err)
	}
	if !user.IsAdmin() && !open {
		return web.Abort(http.StatusForbidden)
	}

	runID := str.ULID()
	pending := services.RefreshPending{RunID: runID, StartedAt: date.Now(r)}
	if err := cache.Put(r, services.RefreshPendingKey, pending, services.RefreshPendingTTL); err != nil {
		return web.Fail(err)
	}
	if _, err := queue.Dispatch(r, jobs.RefreshPrices{RunID: runID}); err != nil {
		_ = cache.Forget(r, services.RefreshPendingKey)
		return web.Fail(err)
	}

	if user.IsAdmin() {
		if report, ok := pendingReport(r, runID); ok {
			return web.Redirect("/inventory").With("status", "Price refresh finished: "+describeRefresh(report))
		}
	}

	return web.Redirect("/inventory").With("status", "Price refresh queued.")
}

func findItem(r *web.Request) (models.Inventory, *web.Response) {
	id, err := strconv.ParseInt(r.PathValue("item"), 10, 64)
	if err != nil {
		failure := web.Abort(http.StatusBadRequest)
		return models.Inventory{}, failure
	}

	item, err := model.Query[models.Inventory]().
		WhereEq("user_id", models.CurrentUser(r).ID).
		WhereEq("id", id).
		First(r)
	if err != nil {
		if db.IsNotFound(err) {
			failure := web.Abort(http.StatusNotFound)
			return models.Inventory{}, failure
		}
		return models.Inventory{}, web.Fail(err)
	}

	return item, nil
}
