package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "2026_12_05_000001_create_api_tokens_table", Run: createAPITokensTable},
	{Name: "2026_12_07_000001_create_municipalities_table", Run: createMunicipalitiesTable},
	{Name: "2026_12_07_000002_create_third_parties_table", Run: createThirdPartiesTable},
	{Name: "2026_12_07_000003_create_pets_table", Run: createPetsTable},
	{Name: "2026_12_07_000004_create_clinic_settings_table", Run: createClinicSettingsTable},
	{Name: "2026_12_08_000001_create_veterinarians_table", Run: createVeterinariansTable},
	{Name: "2026_12_08_000002_create_appointments_table", Run: createAppointmentsTable},
	{Name: "2026_12_08_000004_create_products_table", Run: createProductsTable},
	{Name: "2026_12_08_000005_create_consultations_table", Run: createConsultationsTable},
	{Name: "2026_12_08_000006_create_consultation_products_table", Run: createConsultationProductsTable},
	{Name: "2026_12_08_000007_create_preventive_treatments_table", Run: createPreventiveTreatmentsTable},
	{Name: "2026_12_09_000001_create_sale_consecutive_seq", Run: createSaleConsecutiveSeq},
	{Name: "2026_12_09_000002_create_sales_table", Run: createSalesTable},
	{Name: "2026_12_09_000003_create_sale_items_table", Run: createSaleItemsTable},
	{Name: "2026_12_09_000004_create_sale_payments_table", Run: createSalePaymentsTable},
	{Name: "2026_12_09_000006_create_sale_returns_table", Run: createSaleReturnsTable},
	{Name: "2026_12_09_000007_create_sale_return_items_table", Run: createSaleReturnItemsTable},
	{Name: "2026_12_10_000001_add_sales_issued_by_user_index", Run: addSalesIssuedByUserIndex},
	{Name: "2026_12_21_000001_expand_pets_species", Run: expandPetsSpecies},
	{Name: "2026_12_23_000001_convert_money_columns_to_decimal", Run: convertMoneyColumnsToDecimal},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
}
