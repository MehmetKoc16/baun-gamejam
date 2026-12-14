package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
	{Name: "2026_12_11_000001_deneme_basvurular", Run: createDenemeBasvurular},
	{Name: "2026_12_11_000002_deneme_kontenjanlar", Run: createDenemeKontenjanlar},
	{Name: "2026_12_11_000003_drop_deneme_tables", Run: dropDenemeTables},
	{Name: "2026_12_11_000004_create_kimlik_tables", Run: createKimlikTables},
	{Name: "2026_12_11_000005_create_etkinlik_tables", Run: createEtkinlikTables},
	{Name: "2026_12_11_000006_create_basvuru_tables", Run: createBasvuruTables},
	{Name: "2026_12_11_000007_create_degerlendirme_tables", Run: createDegerlendirmeTables},
	{Name: "2026_12_11_000008_create_kabul_tables", Run: createKabulTables},
	{Name: "2026_12_11_000009_create_kamp_tables", Run: createKampTables},
	{Name: "2026_12_11_000010_create_yoklama_tables", Run: createYoklamaTables},
	{Name: "2026_12_11_000011_create_hakedis_tables", Run: createHakedisTables},
	{Name: "2026_12_11_000012_create_jam_tables", Run: createJamTables},
	{Name: "2026_12_11_000013_create_jam_teslim_tables", Run: createJamTeslimTables},
	{Name: "2026_12_11_000014_create_jam_juri_tables", Run: createJamJuriTables},
	{Name: "2026_12_12_000015_create_sosyal_tables", Run: createSosyalTables},
	{Name: "2026_12_12_000016_create_belge_bildirim_tables", Run: createBelgeBildirimTables},
	{Name: "2026_12_12_000017_create_butce_arsiv_tables", Run: createButceArsivTables},
	{Name: "2026_12_13_000018_add_mail_delivery_skipped_status", Run: addMailDeliverySkippedStatus},
	{Name: "2026_12_14_000019_harden_phase_five", Run: hardenPhaseFive},
}
