package seeders

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"go.laravel.com/db"

	"app/services"
)

// seedDemoProfiles arşiv anlık görüntüsü yalnız arşivleme anındaki ad iznini okuduğu için
// etkinliklerden önce çalışır. Katılımcı 04 profilini doldurmuş ama izin vermemiştir.
func seedDemoProfiles(ctx context.Context, users demoUsers) error {
	profiles := []struct {
		index   int
		bio     string
		consent bool
	}{
		{0, "Godot ile 2D oyun geliştiriyorum; oynanış programlama ilgimi çekiyor.", true},
		{1, "Araç geliştirme ve oyun içi arayüz üzerine çalışıyorum.", true},
		{2, "Unity ile küçük prototipler yapıyorum.", true},
		{3, "Fizik tabanlı bulmaca mekanikleri deniyorum.", false},
		{12, "Piksel sanatı ve karakter animasyonu yapıyorum.", true},
		{18, "Oyun müziği ve ses efektleri tasarlıyorum.", true},
	}
	for _, p := range profiles {
		user := users.Participants[p.index]
		if err := (services.Profil{}).Update(asUser(ctx, user), services.ProfilGirdisi{
			Name:               user.Name,
			Phone:              users.SpecsByID[user.ID].Phone,
			GitHubURL:          fmt.Sprintf("https://github.com/ornek-kullanici-%02d", p.index+1),
			Bio:                p.bio,
			ArchiveNameConsent: p.consent,
		}, services.IstekBilgisi{}); err != nil {
			return err
		}
	}
	return nil
}

// seedEventLogistics jam süresine göre yemek planını, çalışma alanlarını ve takım tahsislerini yazar.
func seedEventLogistics(ctx context.Context, eventID int64, users demoUsers, teams []seededTeam, jamStart, jamEnd time.Time) error {
	orgCtx := asUser(ctx, users.OrgMali)
	lojistik := services.Lojistik{}

	// Formdaki gibi saatler etkinliğin saat diliminde verilir.
	loc, err := time.LoadLocation("Europe/Istanbul")
	if err != nil {
		return err
	}
	const layout = "2006-01-02T15:04:05"

	first := jamStart.In(loc)
	meals := []struct {
		day, hour, minute int
		kind              string
		headcount         int
		note              string
		responsible       int64
	}{
		{1, 8, 30, "kahvalti", 30, "Poğaça, peynir tabağı ve çay.", users.OrgGenel.ID},
		{1, 12, 30, "ogle", 34, "Tavuklu pilav; vejetaryen seçeneği ayrıldı.", users.OrgMali.ID},
		{1, 19, 0, "aksam", 34, "Pide ve ayran.", users.OrgMali.ID},
		{1, 23, 30, "ikram", 28, "Gece kodlaması için kahve, meyve ve kuruyemiş.", users.OrgGenel.ID},
		{2, 8, 30, "kahvalti", 30, "Simit, zeytin, domates ve çay.", users.OrgGenel.ID},
		{2, 12, 30, "ogle", 34, "Mercimek çorbası ve sandviç.", users.OrgMali.ID},
		{2, 19, 0, "aksam", 34, "Makarna ve salata; glütensiz porsiyon istendi.", users.OrgMali.ID},
		{3, 8, 30, "kahvalti", 30, "Börek ve meyve suyu.", users.OrgGenel.ID},
		{3, 12, 30, "ogle", 34, "Köfte ekmek; vejetaryen dürüm.", users.OrgMali.ID},
		{3, 16, 0, "ara_ogun", 32, "Teslim öncesi kurabiye ve sıcak içecek.", users.OrgGenel.ID},
	}
	for _, m := range meals {
		servedAt := time.Date(first.Year(), first.Month(), first.Day()+m.day, m.hour, m.minute, 0, 0, loc)
		if err := lojistik.SaveMeal(orgCtx, eventID, 0, services.LogisticsMealInput{
			ServedAt:          servedAt.Format(layout),
			Kind:              m.kind,
			Headcount:         strconv.Itoa(m.headcount),
			Note:              m.note,
			ResponsibleUserID: strconv.FormatInt(m.responsible, 10),
		}); err != nil {
			return fmt.Errorf("yemek planı: %w", err)
		}
	}

	rooms := []services.LogisticsWorkspaceInput{
		{Name: "Atölye Salonu", Location: "Teknokent, zemin kat", Capacity: "16"},
		{Name: "Prototip Laboratuvarı", Location: "Teknokent, 1. kat", Capacity: "8"},
		{Name: "Ses Kayıt Odası", Location: "Teknokent, 1. kat", Capacity: "6"},
	}
	roomIDs := make([]int64, len(rooms))
	for i, room := range rooms {
		if err := lojistik.SaveWorkspace(orgCtx, eventID, 0, room); err != nil {
			return fmt.Errorf("çalışma alanı: %w", err)
		}
		if roomIDs[i], err = db.SelectOne[int64](ctx, `SELECT id FROM event_workspaces WHERE event_id = ? AND name = ?`,
			eventID, room.Name); err != nil {
			return err
		}
	}

	// Jam dört vardiyaya bölünür; takımlar alan sayısı kadarlık gruplar halinde dönüşümlü yerleşir.
	const shifts = 4
	shift := jamEnd.Sub(jamStart) / shifts
	groups := (len(teams) + len(roomIDs) - 1) / len(roomIDs)
	for s := range shifts {
		start := jamStart.Add(time.Duration(s) * shift)
		for r, roomID := range roomIDs {
			i := (s%max(groups, 1))*len(roomIDs) + r
			if i >= len(teams) {
				continue
			}
			if err := lojistik.SaveAllocation(orgCtx, eventID, 0, services.LogisticsAllocationInput{
				WorkspaceID: strconv.FormatInt(roomID, 10),
				TeamID:      strconv.FormatInt(teams[i].ID, 10),
				StartsAt:    start.In(loc).Format(layout),
				EndsAt:      start.Add(shift).In(loc).Format(layout),
			}); err != nil {
				return fmt.Errorf("alan tahsisi: %w", err)
			}
		}
	}
	return nil
}

func seedEventFAQs(ctx context.Context, eventID int64, users demoUsers, faqs []services.EventFAQ) error {
	if err := services.From(ctx).Etkinlik.ReplaceFAQs(asUser(ctx, users.OrgMali), eventID, faqs); err != nil {
		return fmt.Errorf("sık sorulan sorular: %w", err)
	}
	return nil
}

var demoFAQsA = []services.EventFAQ{
	{Question: "Daha önce hiç oyun yapmadım, başvurabilir miyim?", Answer: "Evet. Jam öncesindeki eğitim kampı temel araçlarla başlar; öğrenmeye istekli olman yeterli."},
	{Question: "Takımımı kendim mi kuracağım?", Answer: "Takımlar programcı, tasarımcı ve ses dağılımı gözetilerek 3-5 kişilik olacak şekilde oluşturulur."},
	{Question: "Başvuruda hangi belge isteniyor?", Answer: "Güncel transkriptini PDF olarak yüklemen gerekiyor. Portfolyo ve GitHub bağlantısı isteğe bağlı."},
	{Question: "Katılım ücretli mi?", Answer: "Hayır, eğitim kampı ve jam ücretsizdir."},
	{Question: "Yanımda ne getirmeliyim?", Answer: "Dizüstü bilgisayarını, şarj aletini ve kulaklığını getir. Gece kalacaksan rahat bir kıyafet iyi olur."},
}

var demoFAQsB = []services.EventFAQ{
	{Question: "Oyunu nereden ve ne zamana kadar teslim edeceğiz?", Answer: "Takımının oyun sayfasından teslim sürümü gönderirsin. Son teslim saati etkinlik sayfasındaki geri sayımda yazar."},
	{Question: "Hazır görsel veya ses kullanabilir miyiz?", Answer: "Lisansı izin veriyorsa kullanabilirsin; kaynağını oyun açıklamasında belirtmen gerekir."},
	{Question: "Jam sırasında takıldığım bir sorunu kime sorabilirim?", Answer: "Takım sayfasından destek talebi aç; eğitmenler sırayla dönüş yapar."},
	{Question: "Yemek ve çalışma alanı sağlanıyor mu?", Answer: "Evet. Öğünler salonda dağıtılır; takımının çalışma alanı ve saati takım sayfasında görünür."},
}

var demoFAQsC = []services.EventFAQ{
	{Question: "Etkinlikte yapılan oyunlara nereden ulaşabilirim?", Answer: "Arşiv sayfasındaki takım ve ödül listesinden yayımlanmış oyun sayfalarına geçebilirsin."},
	{Question: "Katılım belgemi nasıl alırım?", Answer: "Hesabınla giriş yapıp Sertifikalarım sayfasından PDF olarak indirebilirsin."},
	{Question: "Bir belgenin geçerli olduğunu nasıl doğrularım?", Answer: "Belge numarasını sertifika doğrulama sayfasına yazman yeterli."},
	{Question: "Arşivde adım neden görünmüyor?", Answer: "Katılımcı adları yalnız etkinlik arşivlenmeden önce ad yayımlama izni verenler için gösterilir."},
}
