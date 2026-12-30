package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_sessions_table", Run: createSessionsTable},
	{Name: "0001_01_01_000002_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000003_create_jobs_table", Run: createJobsTable},
	{Name: "2026_12_26_090000_create_categories_services_table", Run: createCategoriesServicesTable},
	{Name: "2026_12_26_100000_create_services_table", Run: createServicesTable},
	{Name: "2026_12_26_110000_add_barber_id_to_services_table", Run: addBarberIDToServicesTable},
	{Name: "2026_12_26_120000_create_calendar_blocks_table", Run: createCalendarBlocksTable},
}
