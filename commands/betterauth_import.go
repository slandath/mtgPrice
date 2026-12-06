package commands

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"sort"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.laravel.com/auth/social"
	"go.laravel.com/console"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/models"
)

// BetterauthImport imports users, linked provider accounts, and inventory from
// a Better Auth Postgres database (a production copy) into this application.
// Sessions, verification rows, and provider tokens are intentionally dropped:
// everyone re-logs in once through GitHub or Discord.
type BetterauthImport struct {
	source string
	dryRun bool
}

func (*BetterauthImport) Name() string { return "import:betterauth" }
func (*BetterauthImport) Description() string {
	return "Import users, accounts, and inventory from a Better Auth database"
}

func (cmd *BetterauthImport) Flags(flags *flag.FlagSet) {
	flags.StringVar(&cmd.source, "source", "", "Source Postgres DSN (falls back to IMPORT_SOURCE_DATABASE_URL)")
	flags.BoolVar(&cmd.dryRun, "dry-run", false, "Read and map the source without writing anything")
}

type legacyUser struct {
	ID            string
	Name          string
	Email         string
	EmailVerified bool
	Image         *string
	Role          string
	Banned        bool
	BanReason     *string
	BanExpires    *int64
	CreatedAt     int64
	UpdatedAt     int64
}

type legacyAccount struct {
	AccountID  string
	ProviderID string
	UserID     string
	CreatedAt  int64
}

type legacyItem struct {
	ID           string
	UserID       string
	Name         string
	Quantity     int64
	CurrentPrice string
	Cost         string
	URL          string
	CreatedAt    int64
	UpdatedAt    int64
}

type accountLink struct {
	Provider   social.Provider
	ProviderID string
}

func (cmd *BetterauthImport) Run(ctx context.Context, c *console.Console) error {
	source := cmd.source
	if source == "" {
		source = os.Getenv("IMPORT_SOURCE_DATABASE_URL")
	}
	if source == "" {
		return errors.New("no source database: pass --source or set IMPORT_SOURCE_DATABASE_URL")
	}

	pool, err := pgxpool.New(ctx, source)
	if err != nil {
		return fmt.Errorf("connecting to source: %w", err)
	}
	defer pool.Close()

	srcUsers, err := readUsers(ctx, pool)
	if err != nil {
		return err
	}
	srcAccounts, err := readAccounts(ctx, pool)
	if err != nil {
		return err
	}
	srcItems, err := readItems(ctx, pool)
	if err != nil {
		return err
	}

	links := linkAccounts(srcAccounts)

	imported := map[string]int{"users": 0, "inventory": 0}
	failed := map[string]int{"users": 0, "inventory": 0}
	var failedItems []string
	userIDs := map[string]int64{}
	for _, src := range srcUsers {
		link, hasLink := links[src.ID]
		user := mapUser(src, link, hasLink)
		if cmd.dryRun {
			imported["users"]++
			userIDs[src.ID] = int64(-len(userIDs) - 1)
			continue
		}
		if err := model.Create(ctx, &user); err != nil {
			failed["users"]++
			continue
		}
		imported["users"]++
		userIDs[src.ID] = user.ID
	}

	for _, src := range srcItems {
		newUserID, ok := userIDs[src.UserID]
		if !ok {
			failed["inventory"]++
			failedItems = append(failedItems, src.Name+" (unknown user "+src.UserID+")")
			continue
		}
		item, ok := mapItem(src, newUserID)
		if !ok {
			failed["inventory"]++
			failedItems = append(failedItems, src.Name+" (unmappable price)")
			continue
		}
		if cmd.dryRun {
			imported["inventory"]++
			continue
		}
		if err := model.Create(ctx, &item); err != nil {
			failed["inventory"]++
			failedItems = append(failedItems, src.Name+" ("+err.Error()+")")
			continue
		}
		imported["inventory"]++
	}

	if cmd.dryRun {
		c.Table(
			[]string{"Table", "Source rows", "Would import"},
			[][]string{
				{"users", strconv.Itoa(len(srcUsers)), strconv.Itoa(imported["users"])},
				{"inventory", strconv.Itoa(len(srcItems)), strconv.Itoa(imported["inventory"])},
			},
		)
		return nil
	}

	mismatches := reconcile(ctx, srcUsers, srcItems, userIDs)
	c.Table(
		[]string{"Table", "Source rows", "Imported", "Failed"},
		[][]string{
			{"users", strconv.Itoa(len(srcUsers)), strconv.Itoa(imported["users"]), strconv.Itoa(failed["users"])},
			{"inventory", strconv.Itoa(len(srcItems)), strconv.Itoa(imported["inventory"]), strconv.Itoa(failed["inventory"])},
		},
	)
	for _, mismatch := range mismatches {
		c.Error(mismatch)
	}
	for i, failedItem := range failedItems {
		if i >= 20 {
			c.Error(fmt.Sprintf("... and %d more failed rows", len(failedItems)-i))
			break
		}
		c.Error("failed row: " + failedItem)
	}
	if len(mismatches) > 0 {
		return fmt.Errorf("import failed reconciliation with %d mismatches", len(mismatches))
	}

	c.Successf("Imported %d users and %d inventory items.", imported["users"], imported["inventory"])
	return nil
}

func readUsers(ctx context.Context, pool *pgxpool.Pool) ([]legacyUser, error) {
	rows, err := pool.Query(ctx, `select id, name, email, email_verified, image, role, banned, ban_reason,
		extract(epoch from ban_expires)::bigint, extract(epoch from created_at)::bigint, extract(epoch from updated_at)::bigint
		from "user" order by created_at`)
	if err != nil {
		return nil, fmt.Errorf("reading source users: %w", err)
	}
	defer rows.Close()

	var users []legacyUser
	for rows.Next() {
		var user legacyUser
		if err := rows.Scan(&user.ID, &user.Name, &user.Email, &user.EmailVerified, &user.Image,
			&user.Role, &user.Banned, &user.BanReason, &user.BanExpires, &user.CreatedAt, &user.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scanning source user: %w", err)
		}
		users = append(users, user)
	}
	return users, rows.Err()
}

func readAccounts(ctx context.Context, pool *pgxpool.Pool) ([]legacyAccount, error) {
	rows, err := pool.Query(ctx, `select account_id, provider_id, user_id,
		extract(epoch from created_at)::bigint from account order by created_at`)
	if err != nil {
		return nil, fmt.Errorf("reading source accounts: %w", err)
	}
	defer rows.Close()

	var accounts []legacyAccount
	for rows.Next() {
		var account legacyAccount
		if err := rows.Scan(&account.AccountID, &account.ProviderID, &account.UserID, &account.CreatedAt); err != nil {
			return nil, fmt.Errorf("scanning source account: %w", err)
		}
		accounts = append(accounts, account)
	}
	return accounts, rows.Err()
}

func readItems(ctx context.Context, pool *pgxpool.Pool) ([]legacyItem, error) {
	rows, err := pool.Query(ctx, `select id::text, user_id, name, quantity, current_price::text, cost::text, url,
		extract(epoch from created_at)::bigint, extract(epoch from updated_at)::bigint
		from inventory order by created_at`)
	if err != nil {
		return nil, fmt.Errorf("reading source inventory: %w", err)
	}
	defer rows.Close()

	var items []legacyItem
	for rows.Next() {
		var item legacyItem
		if err := rows.Scan(&item.ID, &item.UserID, &item.Name, &item.Quantity, &item.CurrentPrice,
			&item.Cost, &item.URL, &item.CreatedAt, &item.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scanning source item: %w", err)
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func linkAccounts(accounts []legacyAccount) map[string]accountLink {
	links := map[string]accountLink{}
	for _, account := range accounts {
		if _, ok := links[account.UserID]; ok {
			continue
		}
		links[account.UserID] = accountLink{
			Provider:   social.Provider(account.ProviderID),
			ProviderID: account.AccountID,
		}
	}
	return links
}

func mapUser(src legacyUser, link accountLink, hasLink bool) models.User {
	role := src.Role
	if role == "" {
		role = "user"
	}
	user := models.User{
		Name:       src.Name,
		Email:      src.Email,
		Image:      src.Image,
		Role:       role,
		Banned:     src.Banned,
		BanReason:  src.BanReason,
		CreatedAt:  time.Unix(src.CreatedAt, 0),
		UpdatedAt:  time.Unix(src.UpdatedAt, 0),
		Provider:   &link.Provider,
		ProviderID: &link.ProviderID,
	}
	if !hasLink {
		user.Provider = nil
		user.ProviderID = nil
	}
	if src.EmailVerified {
		verifiedAt := time.Unix(src.CreatedAt, 0)
		user.EmailVerifiedAt = &verifiedAt
	}
	if src.BanExpires != nil {
		expires := time.Unix(*src.BanExpires, 0)
		user.BanExpires = &expires
	}
	return user
}

func mapItem(src legacyItem, userID int64) (models.Inventory, bool) {
	price, err := numeric.Parse(src.CurrentPrice)
	if err != nil {
		return models.Inventory{}, false
	}
	cost, err := numeric.Parse(src.Cost)
	if err != nil {
		return models.Inventory{}, false
	}
	return models.Inventory{
		UserID:       userID,
		Name:         src.Name,
		Quantity:     src.Quantity,
		CurrentPrice: price,
		Cost:         cost,
		URL:          src.URL,
		CreatedAt:    time.Unix(src.CreatedAt, 0),
		UpdatedAt:    time.Unix(src.UpdatedAt, 0),
	}, true
}

func reconcile(ctx context.Context, srcUsers []legacyUser, srcItems []legacyItem, userIDs map[string]int64) []string {
	var mismatches []string

	destUsers, err := model.Query[models.User]().Count(ctx)
	if err != nil {
		return []string{fmt.Sprintf("counting users: %v", err)}
	}
	if destUsers != len(srcUsers) {
		mismatches = append(mismatches, fmt.Sprintf("users: source has %d, imported %d", len(srcUsers), destUsers))
	}

	destItems, err := model.Query[models.Inventory]().Count(ctx)
	if err != nil {
		return append(mismatches, fmt.Sprintf("counting inventory: %v", err))
	}
	if destItems != len(srcItems) {
		mismatches = append(mismatches, fmt.Sprintf("inventory: source has %d, imported %d", len(srcItems), destItems))
	}

	byUser := map[string]int{}
	for _, item := range srcItems {
		byUser[item.UserID]++
	}
	oldIDs := make([]string, 0, len(byUser))
	for oldID := range byUser {
		oldIDs = append(oldIDs, oldID)
	}
	sort.Strings(oldIDs)
	for _, oldID := range oldIDs {
		newID, ok := userIDs[oldID]
		if !ok {
			mismatches = append(mismatches, fmt.Sprintf("inventory: source user %s has no imported user", oldID))
			continue
		}
		destCount, err := model.Query[models.Inventory]().WhereEq("user_id", newID).Count(ctx)
		if err != nil {
			mismatches = append(mismatches, fmt.Sprintf("counting inventory for user %s: %v", oldID, err))
			continue
		}
		if destCount != byUser[oldID] {
			mismatches = append(mismatches, fmt.Sprintf("inventory: user %s has %d source items but %d imported", oldID, byUser[oldID], destCount))
		}
	}

	checked := 0
	for _, src := range srcItems {
		if checked >= 5 {
			break
		}
		newID, ok := userIDs[src.UserID]
		if !ok {
			continue
		}
		dest, err := model.Query[models.Inventory]().
			WhereEq("user_id", newID).
			WhereEq("name", src.Name).
			WhereEq("url", src.URL).
			First(ctx)
		if err != nil {
			mismatches = append(mismatches, fmt.Sprintf("inventory: spot check cannot find %q for user %s", src.Name, src.UserID))
			continue
		}
		price, priceErr := numeric.Parse(src.CurrentPrice)
		cost, costErr := numeric.Parse(src.Cost)
		if dest.Quantity != src.Quantity || priceErr != nil || costErr != nil ||
			!dest.CurrentPrice.Equal(price) || !dest.Cost.Equal(cost) {
			mismatches = append(mismatches, fmt.Sprintf("inventory: spot check mismatch on %q for user %s", src.Name, src.UserID))
			continue
		}
		checked++
	}

	return mismatches
}
