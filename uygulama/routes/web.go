package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/basvuru"
	"app/handlers/etkinlik"
	"app/handlers/kamp"
	"app/handlers/kimlik"
	"app/handlers/welcome"
	"app/handlers/yonetim"
)

func Web(route *routing.Router, _ *config.Config) {
	route.Get("/", welcome.Show)
	route.Get("/etkinlikler", etkinlik.PublicIndex)
	route.Get("/etkinlikler/{slug}", etkinlik.PublicShow)
	route.Get("/etkinlikler/{slug}/basvuru", basvuru.AccessPage)
	route.Post("/etkinlikler/{slug}/basvuru", basvuru.RequestAccess).Middleware(middleware.ThrottlePerMinute(5))
	route.Get("/etkinlikler/{slug}/basvuru/dogrula", basvuru.VerifyPage)
	route.Post("/etkinlikler/{slug}/basvuru/dogrula", basvuru.Verify).Middleware(middleware.ThrottlePerMinute(20))
	route.Post("/etkinlikler/{slug}/basvuru/cikis", basvuru.Logout)
	route.Get("/etkinlikler/{slug}/basvurum", basvuru.Show)
	route.Post("/etkinlikler/{slug}/basvurum", basvuru.Store)
	route.Post("/etkinlikler/{slug}/basvurum/guncelle", basvuru.Update)
	route.Put("/etkinlikler/{slug}/basvurum", basvuru.Update)
	route.Post("/etkinlikler/{slug}/basvurum/geri-cek", basvuru.Withdraw)
	route.Get("/basvurular/{application}/transkript", basvuru.DownloadTranscript)

	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/giris", kimlik.LoginPage).Name("login")
		route.Post("/giris", kimlik.Login)
	})
	route.Get("/aktivasyon", kimlik.ActivationPage)
	route.Post("/aktivasyon", kimlik.Activate).Middleware(middleware.ThrottlePerMinute(20))
	route.Get("/parolami-unuttum", kimlik.RequestResetPage)
	route.Post("/parolami-unuttum", kimlik.RequestReset).Middleware(middleware.ThrottlePerMinute(10))
	route.Get("/parola-sifirla", kimlik.ResetPage)
	route.Post("/parola-sifirla", kimlik.Reset).Middleware(middleware.ThrottlePerMinute(20))

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Post("/cikis", kimlik.Logout)
		route.Get("/parola-degistir", kimlik.PasswordPage)
		route.Post("/parola-degistir", kimlik.ChangePassword)
		route.Get("/oturumlar", kimlik.Sessions).Name("dashboard")
		route.Post("/oturumlar/digerlerini-kapat", kimlik.CloseOthers)
		route.Delete("/oturumlar/{session}", kimlik.CloseOne)
		route.Get("/etkinlikler/{slug}/davet", etkinlik.InvitationShow)
		route.Post("/etkinlikler/{slug}/davet/onayla", etkinlik.InvitationConfirm)
		route.Post("/etkinlikler/{slug}/davet/reddet", etkinlik.InvitationDecline)
		route.Get("/yoklama/{token}", kamp.AttendanceScanPage)
		route.Post("/yoklama/{token}", kamp.AttendanceScanSubmit).Middleware(middleware.ThrottlePerMinute(20))
		route.Get("/etkinlikler/{slug}/kamp", kamp.Schedule)
		route.Get("/etkinlikler/{slug}/kamp/devam", kamp.MyAttendance)
		route.Get("/etkinlikler/{slug}/kamp/hakedisim", kamp.MyPayouts)
		route.Get("/etkinlikler/{slug}/kamp/{training}", kamp.Show)
		route.Post("/etkinlikler/{slug}/kamp/{training}/yoklama", kamp.StoreAttendanceSession)
		route.Get("/etkinlikler/{slug}/kamp/{training}/yoklama/{session}", kamp.ShowAttendanceSession)
		route.Post("/etkinlikler/{slug}/kamp/{training}/yoklama/{session}/qr", kamp.IssueAttendanceQR)
		route.Post("/etkinlikler/{slug}/kamp/{training}/yoklama/{session}/kapat", kamp.CloseAttendanceSession)
		route.Post("/etkinlikler/{slug}/kamp/{training}/yoklama/{session}/iptal", kamp.CancelAttendanceSession)
		route.Post("/etkinlikler/{slug}/kamp/{training}/yoklama/{session}/kayit", kamp.RecordManualAttendance)
		route.Post("/etkinlikler/{slug}/kamp/{training}/materyaller", kamp.StoreMaterial)
		route.Delete("/etkinlikler/{slug}/kamp/{training}/materyaller/{material}", kamp.DestroyMaterial)
		route.Get("/etkinlikler/{slug}/kamp/{training}/materyaller/{material}/indir", kamp.DownloadMaterial)
		route.Post("/etkinlikler/{slug}/kamp/{training}/sorular", kamp.StoreQuestion)
		route.Delete("/etkinlikler/{slug}/kamp/{training}/sorular/{question}", kamp.DestroyQuestion)
		route.Post("/etkinlikler/{slug}/kamp/{training}/sorular/{question}/cevaplar", kamp.StoreAnswer)
		route.Post("/etkinlikler/{slug}/kamp/{training}/degerlendirme", kamp.StoreFeedback)
		route.Prefix("/yonetim/etkinlikler").Group(func(route *routing.Router) {
			route.Get("/", etkinlik.Index)
			route.Middleware(yonetim.RequireAdmin{}).Group(func(route *routing.Router) {
				route.Get("/yeni", etkinlik.Create)
				route.Post("/", etkinlik.Store)
			})
			route.Prefix("/{event}").Middleware(etkinlik.RequireOrganizer{}).Group(func(route *routing.Router) {
				route.Get("/", etkinlik.Edit)
				route.Put("/", etkinlik.Update)
				route.Post("/durum", etkinlik.StoreStatus)
				route.Get("/kopyala", etkinlik.CreateCopy)
				route.Post("/kopyala", etkinlik.StoreCopy)
				route.Post("/uyeler", etkinlik.StoreMembership)
				route.Delete("/uyeler/{membership}", etkinlik.DestroyMembership)
				route.Post("/ayarlar", etkinlik.StoreSetting)
				route.Post("/kontenjanlar", etkinlik.StoreQuota)
				route.Get("/form", etkinlik.FormIndex)
				route.Post("/form", etkinlik.FormPublish)
				route.Get("/kriterler", etkinlik.CriteriaIndex)
				route.Post("/kriterler", etkinlik.CriteriaPublish)
				route.Get("/secim", etkinlik.SelectionIndex)
				route.Post("/secim/onayla", etkinlik.SelectionApprove)
				route.Get("/kabul", etkinlik.AcceptanceIndex)
				route.Post("/kabul/davet-gonder", etkinlik.SendInvitations)
				route.Post("/kabul/suresi-dolanlari-isle", etkinlik.ExpireInvitations)
				route.Post("/kabul/yedek-davet", etkinlik.InviteWaitlisted)
				route.Post("/kabul/postalar/{delivery}/yeniden-gonder", etkinlik.ResendInvitationMail)
				route.Get("/egitimler", etkinlik.TrainingsIndex)
				route.Post("/egitimler", etkinlik.StoreTraining)
				route.Put("/egitimler/{training}", etkinlik.UpdateTraining)
				route.Post("/egitimler/{training}/iptal", etkinlik.CancelTraining)
				route.Post("/egitimler/{training}/egitmenler", etkinlik.AssignInstructor)
				route.Delete("/egitimler/{training}/egitmenler/{assignment}", etkinlik.RemoveInstructor)
				route.Get("/devam", etkinlik.AttendanceReport)
				route.Middleware(etkinlik.RequirePayoutOrganizer{}).Group(func(route *routing.Router) {
					route.Get("/tarifeler", etkinlik.RatesIndex)
					route.Post("/tarifeler", etkinlik.StoreRate)
					route.Get("/tarifeler/{rate}", etkinlik.RateShow)
					route.Get("/hakedisler", etkinlik.PayoutsIndex)
					route.Get("/hakedisler/disa-aktar", etkinlik.PayoutsExport)
					route.Get("/hakedisler/{payout}", etkinlik.PayoutShow)
					route.Post("/egitimler/{training}/hakedisler", etkinlik.StorePayouts)
					route.Put("/hakedisler/{payout}/sure", etkinlik.UpdatePayoutMinutes)
					route.Post("/hakedisler/{payout}/onayla", etkinlik.ApprovePayout)
					route.Post("/hakedisler/{payout}/duzeltmeler", etkinlik.StorePayoutAdjustment)
					route.Post("/hakedisler/{payout}/odemeler", etkinlik.StorePayoutPayment)
				})
				route.Get("/basvurular", etkinlik.Applications)
				route.Get("/basvurular/disa-aktar", etkinlik.ApplicationsExport)
				route.Get("/basvurular/{application}", etkinlik.ApplicationShow)
				route.Get("/basvurular/{application}/transkript", etkinlik.ApplicationTranscript)
				route.Post("/basvurular/{application}/puanlar", etkinlik.StoreScores)
				route.Put("/basvurular/{application}/puanlar/{score}", etkinlik.UpdateScore)
				route.Post("/basvurular/{application}/notlar", etkinlik.StoreNote)
				route.Post("/basvurular/{application}/github-yenile", etkinlik.RefreshGitHub)
				route.Post("/basvurular/{application}/karar", etkinlik.StoreDecision)
			})
		})
		route.Prefix("/yonetim").Middleware(yonetim.RequireAdmin{}).Group(func(route *routing.Router) {
			route.Get("/kullanicilar", yonetim.Accounts)
			route.Post("/kullanicilar", yonetim.CreateAccount)
			route.Post("/kullanicilar/{user}/pasiflestir", yonetim.Deactivate)
			route.Get("/denetim", yonetim.Audit)
			route.Get("/fakulteler", yonetim.Faculties)
			route.Post("/fakulteler", yonetim.CreateFaculty)
			route.Post("/fakulteler/{faculty}/durum", yonetim.SetFacultyStatus)
			route.Post("/fakulteler/{faculty}/bolumler", yonetim.CreateDepartment)
			route.Post("/bolumler/{department}/durum", yonetim.SetDepartmentStatus)
		})
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
