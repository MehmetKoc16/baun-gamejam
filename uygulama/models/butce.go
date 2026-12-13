package models

const (
	FinanceIncome  = "gelir"
	FinanceExpense = "gider"

	InventoryStockIn  = "stok_giris"
	InventoryStockOut = "stok_cikis"

	TaskOpen       = "acik"
	TaskInProgress = "devam"
	TaskDone       = "tamamlandi"
	TaskCancelled  = "iptal"

	MaxReceiptBytes     = 10 * 1024 * 1024
	MaxBrandImageBytes  = 8 * 1024 * 1024
	MaxInventoryMove    = 100000
	MaxArchiveMediaRows = 60
)

var (
	SponsorLevels       = []string{"ana", "altin", "gumus", "bronz", "destekci"}
	SponsorSupportTypes = []string{"nakdi", "ayni", "karma"}
	BudgetCategories    = []string{"sponsorluk", "kurum_destegi", "bagis", "mekan", "yemek", "ekipman", "ulasim",
		"odul", "tanitim", "egitmen", "konaklama", "diger"}
	TaskStatuses  = []string{TaskOpen, TaskInProgress, TaskDone, TaskCancelled}
	ThemeFonts    = []string{"sans", "serif", "mono"}
	ThemeLayouts  = []string{"klasik", "vitrin", "kompakt"}
	ThemeImageSet = []string{"logo", "kapak", "arka_plan"}
)
