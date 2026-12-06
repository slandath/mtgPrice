package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
	{Name: "2026_12_05_140123_add_role_fields_to_users_table", Run: addRoleFieldsToUsersTable},
	{Name: "2026_12_05_140127_create_inventory_table", Run: createInventoryTable},
	{Name: "2026_12_05_140128_create_features_table", Run: createFeaturesTable},
	{Name: "2026_12_05_141034_add_social_login_to_users_table", Run: addSocialLoginToUsersTable},
	{Name: "2026_12_05_143607_add_image_to_users_table", Run: addImageToUsersTable},
	{Name: "2026_12_06_171929_alter_inventory_url_to_text", Run: alterInventoryUrlToText},
}
