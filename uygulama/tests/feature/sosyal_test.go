package feature_test

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"

	"go.laravel.com/broadcast"
	"go.laravel.com/broadcasttest"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"app/events"
	"app/models"
)

// medyaJPEG, EXIF (yön + gizli metin), COM bölümü ve dosya sonuna eklenmiş baytlar
// taşıyan gerçek bir JPEG üretir.
func medyaJPEG(t *testing.T, w, h int, orientation uint16, gizli string) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			img.SetRGBA(x, y, color.RGBA{R: uint8(x % 256), G: uint8(y % 256), B: 120, A: 255})
		}
	}
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: 90}); err != nil {
		t.Fatal(err)
	}
	encoded := buf.Bytes()

	var tiff bytes.Buffer
	tiff.WriteString("II*\x00")
	_ = binary.Write(&tiff, binary.LittleEndian, uint32(8))
	_ = binary.Write(&tiff, binary.LittleEndian, uint16(1))
	_ = binary.Write(&tiff, binary.LittleEndian, uint16(0x0112))
	_ = binary.Write(&tiff, binary.LittleEndian, uint16(3))
	_ = binary.Write(&tiff, binary.LittleEndian, uint32(1))
	_ = binary.Write(&tiff, binary.LittleEndian, orientation)
	_ = binary.Write(&tiff, binary.LittleEndian, uint16(0))
	_ = binary.Write(&tiff, binary.LittleEndian, uint32(0))
	tiff.WriteString("GPS:" + gizli)
	app1 := append([]byte("Exif\x00\x00"), tiff.Bytes()...)
	com := []byte("Yorum:" + gizli)

	var out bytes.Buffer
	out.Write(encoded[:2])
	out.Write([]byte{0xFF, 0xE1})
	_ = binary.Write(&out, binary.BigEndian, uint16(len(app1)+2))
	out.Write(app1)
	out.Write([]byte{0xFF, 0xFE})
	_ = binary.Write(&out, binary.BigEndian, uint16(len(com)+2))
	out.Write(com)
	out.Write(encoded[2:])
	out.WriteString("<script>" + gizli + "</script>")
	return out.Bytes()
}

// medyaPNGBomba, başlığı 30000x30000 piksel bildiren küçük bir PNG üretir.
func medyaPNGBomba(t *testing.T) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewGray(image.Rect(0, 0, 2, 2))); err != nil {
		t.Fatal(err)
	}
	data := buf.Bytes()
	binary.BigEndian.PutUint32(data[16:20], 30000)
	binary.BigEndian.PutUint32(data[20:24], 30000)
	binary.BigEndian.PutUint32(data[29:33], crc32.ChecksumIEEE(data[12:29]))
	return data
}

func duvarYolu(slug string) string { return "/etkinlikler/" + slug + "/duvar" }

func medyaKararYolu(evID, postID int64) string {
	return fmt.Sprintf("%s/medya/paylasimlar/%d/karar", etkinlikYolu(evID), postID)
}

func medyaBaglantiPaylas(browser *laraveltest.Client, slug, caption, visibility string, extra url.Values) *webtest.Response {
	values := url.Values{"kind": {"link"}, "link_url": {"https://video.ornek.org/izle/42"},
		"caption": {caption}, "visibility": {visibility}}
	for k, v := range extra {
		values[k] = v
	}
	// Paylaşım ucu dakikada 6 istekle sınırlı; testler saati ileri alarak sınırın altında kalır.
	browser.Travel(11 * time.Second)
	return browser.From(duvarYolu(slug)).Post(duvarYolu(slug), values)
}

func sonMedyaID(t *testing.T, c *laraveltest.Client) int64 {
	t.Helper()
	id, err := db.SelectOne[int64](c.Context(), `SELECT id FROM media_posts ORDER BY id DESC LIMIT 1`)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func medyaSayisi(t *testing.T, c *laraveltest.Client, query string, args ...any) int {
	t.Helper()
	n, err := db.SelectOne[int](c.Context(), query, args...)
	if err != nil {
		t.Fatal(err)
	}
	return n
}

func saatDilimi(t *testing.T, name string) *time.Location {
	t.Helper()
	loc, err := time.LoadLocation(name)
	if err != nil {
		t.Fatal(err)
	}
	return loc
}

func rolluTarayici(t *testing.T, env jamTeslimOrtam, ad, role string) (models.User, *laraveltest.Client) {
	t.Helper()
	u := kullanici(t, env.c, ad, true, false)
	if role != "" {
		etkinlikRolVer(env.c, env.evID, u.Email, role)
	}
	browser := env.c.NewBrowser()
	girisYap(browser, u.Email, eskiParola)
	return u, browser
}

func TestKabul19ZararliVeIzinsizMedyaDosyasiReddedilir(t *testing.T) {
	// NEDEN: Kabul 19 — görsel uzantılı HTML/SVG/GIF, bozuk JPEG, 8 MB üstü dosya ve çözünürlük bombası
	// yeniden kodlamadan önce reddedilmeli; etkinlik üyesi olmayan veya paylaşım rolü olmayan kişi yükleyemez;
	// reddedilen hiçbir deneme diske, files veya media_posts tablosuna iz bırakmaz.
	env := jamTeslimOrtamHazirla(t, "medya-kabul19")
	wall := duvarYolu(env.slug)
	form := url.Values{"kind": {"image"}, "visibility": {"public"}, "caption": {"Deneme"}}
	yukle := func(browser *laraveltest.Client, name string, content []byte) *webtest.Response {
		browser.Travel(11 * time.Second)
		return browser.From(wall).Upload(wall, form, webtest.File{Field: "file", Name: name, Content: content})
	}

	yukle(env.u1Browser, "sayfa.jpg", []byte("<html><script>alert(document.cookie)</script></html>")).AssertRedirectBackWithErrors("file")
	yukle(env.u1Browser, "vektor.png", []byte(`<svg xmlns="http://www.w3.org/2000/svg" onload="alert(1)"/>`)).AssertRedirectBackWithErrors("file")
	yukle(env.u1Browser, "hareketli.jpg", []byte("GIF89a\x01\x00\x01\x00\x00\x00\x00;")).AssertRedirectBackWithErrors("file")
	yukle(env.u1Browser, "bozuk.jpg", []byte{0xFF, 0xD8, 0xFF, 0xE0, 0x00, 0x10, 'J', 'F', 'I', 'F'}).AssertRedirectBackWithErrors("file")
	yukle(env.u1Browser, "bomba.png", medyaPNGBomba(t)).AssertRedirectBackWithErrors("file")
	oversized := append(medyaJPEG(t, 8, 8, 1, "x"), make([]byte, models.MaxMediaImageBytes)...)
	yukle(env.u1Browser, "buyuk.jpg", oversized).AssertRedirectBackWithErrors("file")
	env.u1Browser.From(wall).Post(wall, form).AssertRedirectBackWithErrors("file")

	valid := medyaJPEG(t, 32, 16, 1, "x")
	_, outsider := rolluTarayici(t, env, "medya-yabanci", "")
	yukle(outsider, "foto.jpg", valid).AssertForbidden()
	_, visitor := rolluTarayici(t, env, "medya-ziyaretci", "visitor")
	yukle(visitor, "foto.jpg", valid).AssertForbidden()
	env.c.NewBrowser().From(wall).Upload(wall, form, webtest.File{Field: "file", Name: "foto.jpg", Content: valid}).
		AssertRedirect("/giris")

	// Başka etkinliğin organizatörü bu etkinliğe yükleyemez.
	other := etkinlikOlustur(t, env.c, "medya-kabul19-b", "private")
	etkinlikDurum(env.c, other, "published")
	bOrg := kullanici(t, env.c, "medya-b-org", true, false)
	etkinlikRolVer(env.c, other, bOrg.Email, models.EventOrganizer)
	bBrowser := env.c.NewBrowser()
	girisYap(bBrowser, bOrg.Email, eskiParola)
	yukle(bBrowser, "foto.jpg", valid).AssertForbidden()

	if n := medyaSayisi(t, env.c, `SELECT count(*)::int FROM media_posts`); n != 0 {
		t.Fatalf("reddedilen yüklemeler paylaşım oluşturdu: %d", n)
	}
	if n := medyaSayisi(t, env.c, `SELECT count(*)::int FROM files`); n != 0 {
		t.Fatalf("reddedilen yüklemeler dosya kaydı bıraktı: %d", n)
	}

	// Geçerli görsel kabul edilir.
	yukle(env.u1Browser, "foto.jpg", valid).AssertRedirect(wall)
	if n := medyaSayisi(t, env.c, `SELECT count(*)::int FROM files WHERE mime_type = 'image/jpeg' AND visibility = 'private'`); n != 2 {
		t.Fatalf("geçerli görsel için tam boy + küçük resim bekleniyordu, gelen %d", n)
	}
}

func TestMedyaGorselOptimizasyonuExifTemizlerVeYonuUygular(t *testing.T) {
	// NEDEN: Yüklenen fotoğraftaki EXIF/GPS, yorum ve sona eklenmiş betik baytları sunulan dosyaya taşınmamalı;
	// görsel sınırlı boyuta küçültülüp yeniden kodlanmalı, EXIF yönü piksellere uygulanmalı; bekleyen paylaşımın
	// görseli yalnız sahibine ve yöneticiye açılmalı.
	env := jamTeslimOrtamHazirla(t, "medya-exif")
	wall := duvarYolu(env.slug)
	original := medyaJPEG(t, 2400, 1200, 6, "41.0082N-28.9784E")
	env.u1Browser.From(wall).Upload(wall, url.Values{"kind": {"image"}, "visibility": {"public"}},
		webtest.File{Field: "file", Name: "telefon.jpg", Content: original}).AssertRedirect(wall)
	postID := sonMedyaID(t, env.c)
	base := fmt.Sprintf("/etkinlikler/%s/medya/%d", env.slug, postID)

	full := env.u1Browser.Get(base + "/gorsel").AssertOK()
	if full.Header.Get("Content-Type") != "image/jpeg" || full.Header.Get("X-Content-Type-Options") != "nosniff" ||
		full.Header.Get("Cache-Control") != "private, no-store" {
		t.Fatalf("görsel başlıkları beklenmedik: %v", full.Header)
	}
	for _, leak := range []string{"Exif", "41.0082N", "Yorum:", "<script>"} {
		if strings.Contains(full.Body, leak) {
			t.Fatalf("sunulan görselde %q kaldı", leak)
		}
	}
	cfg, err := jpeg.DecodeConfig(strings.NewReader(full.Body))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Width != 800 || cfg.Height != 1600 {
		t.Fatalf("1600 sınırına küçültülüp 90° döndürülmüş 800x1600 bekleniyordu, gelen %dx%d", cfg.Width, cfg.Height)
	}
	thumb := env.u1Browser.Get(base + "/kucuk").AssertOK()
	tcfg, err := jpeg.DecodeConfig(strings.NewReader(thumb.Body))
	if err != nil {
		t.Fatal(err)
	}
	if max(tcfg.Width, tcfg.Height) != models.MediaThumbMaxSide || strings.Contains(thumb.Body, "Exif") {
		t.Fatalf("küçük resim beklenmedik: %dx%d", tcfg.Width, tcfg.Height)
	}
	env.c.AssertDatabaseHas("media_posts", db.Values{"id": postID, "width": 800, "height": 1600, "status": "pending"})

	// Bekleyen paylaşımın görseli başka üyeye ve misafire kapalı, organizatöre açık.
	env.u2Browser.Get(base + "/gorsel").AssertNotFound()
	env.c.NewBrowser().Get(base + "/kucuk").AssertNotFound()
	env.orgBrowser.Get(base + "/gorsel").AssertOK()

	// Onay sonrası herkese açık etkinlikte misafir görebilir ve kısa süreli önbelleğe alınabilir.
	env.orgBrowser.Post(medyaKararYolu(env.evID, postID), url.Values{"decision": {"onayla"}}).
		AssertRedirect(etkinlikYolu(env.evID) + "/medya")
	public := env.c.NewBrowser().Get(base + "/gorsel").AssertOK()
	if public.Header.Get("Cache-Control") != "public, max-age=60" {
		t.Fatalf("onaylı açık görsel önbellek başlığı beklenmedik: %q", public.Header.Get("Cache-Control"))
	}
}

func TestMedyaModerasyonuGerekceliRetOnayKaldirmaVeGecmis(t *testing.T) {
	// NEDEN: Paylaşımlar organizatör onayından geçmeden duvarda görünmemeli; ret ve kaldırma gerekçesiz yapılamamalı;
	// gerekçe paylaşım sahibine görünmeli; etkinliğe özel paylaşım misafirden gizli kalmalı; moderasyon geçmişi
	// trigger ile yazılmalı ve paylaşım içeriği, durum geçmişi veya ters geçişler DB düzeyinde değiştirilememeli.
	env := jamTeslimOrtamHazirla(t, "medya-moderasyon")
	wall := duvarYolu(env.slug)
	guest := env.c.NewBrowser()

	medyaBaglantiPaylas(env.u1Browser, env.slug, "İlk gün videosu", "public", nil).AssertRedirect(wall)
	first := sonMedyaID(t, env.c)
	env.u2Browser.Get(wall).AssertOK().AssertInertia("Sosyal/Duvar").AssertPropMissing("posts.0")
	guest.Get(wall).AssertOK().AssertPropMissing("posts.0")
	env.u2Browser.Get(fmt.Sprintf("%s/%d", wall, first)).AssertNotFound()
	env.u1Browser.Get(fmt.Sprintf("%s/%d", wall, first)).AssertOK().AssertProp("page.post.status", "pending")

	panel := etkinlikYolu(env.evID) + "/medya"
	env.orgBrowser.Get(panel).AssertOK().AssertInertia("Etkinlik/Medya").AssertProp("page.pending.0.id", first)
	env.orgBrowser.From(panel).Post(medyaKararYolu(env.evID, first), url.Values{"decision": {"reddet"}, "reason": {"  "}}).
		AssertRedirectBackWithErrors("reason")
	env.orgBrowser.Post(medyaKararYolu(env.evID, first), url.Values{"decision": {"reddet"}, "reason": {"Kişisel veri içeriyor"}}).
		AssertRedirect(panel)
	env.u1Browser.Get(wall).AssertProp("page.my_posts.0.status", "rejected").
		AssertProp("page.my_posts.0.status_reason", "Kişisel veri içeriyor")
	// Reddedilen paylaşım sonradan onaylanamaz.
	env.orgBrowser.From(panel).Post(medyaKararYolu(env.evID, first), url.Values{"decision": {"onayla"}}).
		AssertRedirectBackWithErrors("decision")

	medyaBaglantiPaylas(env.u1Browser, env.slug, "Açık paylaşım", "public", nil).AssertRedirect(wall)
	public := sonMedyaID(t, env.c)
	medyaBaglantiPaylas(env.u1Browser, env.slug, "Ekibe özel", "event", nil).AssertRedirect(wall)
	private := sonMedyaID(t, env.c)
	for _, id := range []int64{public, private} {
		env.orgBrowser.Post(medyaKararYolu(env.evID, id), url.Values{"decision": {"onayla"}}).AssertRedirect(panel)
	}
	env.u2Browser.Get(wall).AssertProp("posts.0.id", private).AssertProp("posts.1.id", public).AssertPropMissing("posts.2")
	guest.Get(wall).AssertProp("posts.0.id", public).AssertPropMissing("posts.1")
	guest.Get(fmt.Sprintf("%s/%d", wall, private)).AssertNotFound()
	guest.Get(wall).AssertProp("posts.0.author_name", env.u1.Name)

	env.orgBrowser.From(panel).Post(medyaKararYolu(env.evID, public), url.Values{"decision": {"kaldir"}}).
		AssertRedirectBackWithErrors("reason")
	env.orgBrowser.Post(medyaKararYolu(env.evID, public), url.Values{"decision": {"kaldir"}, "reason": {"Telif şikâyeti"}}).
		AssertRedirect(panel)
	guest.Get(wall).AssertPropMissing("posts.0")

	if n := medyaSayisi(t, env.c, `SELECT count(*)::int FROM media_moderation_events WHERE post_id = ?`, public); n != 3 {
		t.Fatalf("bekliyor->onaylandı->kaldırıldı için 3 geçmiş satırı bekleniyordu, gelen %d", n)
	}
	env.c.AssertDatabaseHas("media_moderation_events", db.Values{"post_id": first, "from_status": "pending",
		"to_status": "rejected", "actor_user_id": env.org.ID, "reason": "Kişisel veri içeriyor"})
	env.c.AssertDatabaseHas("audit_logs", db.Values{"action": "medya_moderasyonu", "resource_id": public, "event_id": env.evID})

	veritabaniEtkinlikHatasi(t, env.c, "23514", `UPDATE media_posts SET caption = 'değişti' WHERE id = ?`, private)
	veritabaniEtkinlikHatasi(t, env.c, "23514", `UPDATE media_posts SET status = 'approved', status_reason = NULL WHERE id = ?`, first)
	veritabaniEtkinlikHatasi(t, env.c, "23514", `UPDATE media_posts SET status = 'pending', moderated_at = NULL, moderated_by = NULL WHERE id = ?`, private)
	veritabaniEtkinlikHatasi(t, env.c, "23514", `DELETE FROM media_posts WHERE id = ?`, private)
	veritabaniEtkinlikHatasi(t, env.c, "23514", `UPDATE media_moderation_events SET reason = 'x' WHERE post_id = ?`, first)
	veritabaniEtkinlikHatasi(t, env.c, "23514", `DELETE FROM media_moderation_events WHERE post_id = ?`, first)
	veritabaniEtkinlikHatasi(t, env.c, "23514", `UPDATE media_posts SET status = 'removed', status_reason = '', moderated_by = ?, moderated_at = now() WHERE id = ?`, env.org.ID, private)
}

func TestMedyaOnOnayAyariGunlukSinirVeOrganizatorPaylasimi(t *testing.T) {
	// NEDEN: Ön onay dinamik etkinlik ayarıyla kapatılabilmeli (madde 20); organizatör paylaşımı kendiliğinden yayınlanmalı;
	// kişi başı günlük paylaşım sınırı ayardan okunup aşılınca 429 dönmeli; geçersiz ayar değerleri reddedilmeli.
	env := jamTeslimOrtamHazirla(t, "medya-ayar")
	wall := duvarYolu(env.slug)
	ayar := etkinlikYolu(env.evID) + "/ayarlar"

	medyaBaglantiPaylas(env.orgBrowser, env.slug, "Açılış", "public", nil).AssertRedirect(wall)
	env.c.AssertDatabaseHas("media_posts", db.Values{"id": sonMedyaID(t, env.c), "status": "approved", "moderated_by": env.org.ID})

	env.c.From(etkinlikYolu(env.evID)).Post(ayar, url.Values{"key": {"medya_on_onay"}, "value": {`"evet"`}}).AssertRedirectBackWithErrors("value")
	env.c.From(etkinlikYolu(env.evID)).Post(ayar, url.Values{"key": {"medya_gunluk_sinir"}, "value": {"0"}}).AssertRedirectBackWithErrors("value")
	env.c.Post(ayar, url.Values{"key": {"medya_on_onay"}, "value": {"false"}}).AssertRedirect(etkinlikYolu(env.evID))
	env.c.Post(ayar, url.Values{"key": {"medya_gunluk_sinir"}, "value": {"2"}}).AssertRedirect(etkinlikYolu(env.evID))

	medyaBaglantiPaylas(env.u1Browser, env.slug, "Bir", "public", nil).AssertRedirect(wall)
	env.c.AssertDatabaseHas("media_posts", db.Values{"id": sonMedyaID(t, env.c), "status": "approved", "moderated_by": nil})
	env.c.NewBrowser().Get(wall).AssertProp("posts.0.caption", "Bir")
	medyaBaglantiPaylas(env.u1Browser, env.slug, "İki", "public", nil).AssertRedirect(wall)
	medyaBaglantiPaylas(env.u1Browser, env.slug, "Üç", "public", nil).AssertTooManyRequests()
	medyaBaglantiPaylas(env.u2Browser, env.slug, "Başka kişi", "public", nil).AssertRedirect(wall)
	if n := medyaSayisi(t, env.c, `SELECT count(*)::int FROM media_posts WHERE author_user_id = ?`, env.u1.ID); n != 2 {
		t.Fatalf("günlük sınır 2 iken %d paylaşım yazıldı", n)
	}

	// Bağlantı yalnız https olabilir; javascript: ve http reddedilir.
	for _, link := range []string{"javascript:alert(1)", "http://ornek.org/video", "https://kullanici:sifre@ornek.org/v"} {
		medyaBaglantiPaylas(env.u2Browser, env.slug, "x", "public", url.Values{"link_url": {link}}).AssertRedirectBackWithErrors("link_url")
	}
}

func TestMedyaEtkinlikIzolasyonuEtiketVeAlbumKurallari(t *testing.T) {
	// NEDEN: Bir etkinliğin organizatörü başka etkinliğin medyasını yönetemez; katılımcı moderasyon paneline giremez;
	// katılımcı yalnız kendi takımını etiketler; yalnız etkinlik üyeleri kişi olarak etiketlenir; albüme yalnız onaylı
	// paylaşım eklenir ve albüm/paylaşım görünürlüğü en kısıtlayıcı olan uygulanır; özel etkinliğin duvarı misafire kapalıdır.
	env := jamTeslimOrtamHazirla(t, "medya-izolasyon")
	wall := duvarYolu(env.slug)
	panel := etkinlikYolu(env.evID) + "/medya"

	medyaBaglantiPaylas(env.u1Browser, env.slug, "Takım", "public", url.Values{"team_id": {strconv.FormatInt(env.team2ID, 10)}}).
		AssertRedirectBackWithErrors("team_id")
	outsider := kullanici(t, env.c, "medya-etiket-yabanci", true, false)
	medyaBaglantiPaylas(env.u1Browser, env.slug, "Etiket", "public", url.Values{"tags[]": {strconv.FormatInt(outsider.ID, 10)}}).
		AssertRedirectBackWithErrors("tags")
	medyaBaglantiPaylas(env.u1Browser, env.slug, "Ekibimiz", "event", url.Values{
		"team_id": {strconv.FormatInt(env.team1ID, 10)}, "tags[]": {strconv.FormatInt(env.u2.ID, 10)},
	}).AssertRedirect(wall)
	eventOnly := sonMedyaID(t, env.c)
	medyaBaglantiPaylas(env.u2Browser, env.slug, "Bekleyen", "public", nil).AssertRedirect(wall)
	pending := sonMedyaID(t, env.c)

	env.u1Browser.Get(panel).AssertNotFound()
	env.u1Browser.Post(medyaKararYolu(env.evID, eventOnly), url.Values{"decision": {"onayla"}}).AssertNotFound()

	other := etkinlikOlustur(t, env.c, "medya-izolasyon-b", "private")
	etkinlikDurum(env.c, other, "published")
	bOrg := kullanici(t, env.c, "medya-izolasyon-b-org", true, false)
	etkinlikRolVer(env.c, other, bOrg.Email, models.EventOrganizer)
	bBrowser := env.c.NewBrowser()
	girisYap(bBrowser, bOrg.Email, eskiParola)
	bBrowser.Get(panel).AssertNotFound()
	bBrowser.Post(medyaKararYolu(env.evID, eventOnly), url.Values{"decision": {"onayla"}}).AssertNotFound()
	// Kendi etkinliğinin yolu üzerinden başka etkinliğin paylaşım kimliği bulunamaz.
	bBrowser.Post(medyaKararYolu(other, eventOnly), url.Values{"decision": {"onayla"}}).AssertNotFound()
	env.c.AssertDatabaseHas("media_posts", db.Values{"id": eventOnly, "status": "pending"})
	env.c.NewBrowser().Get(duvarYolu("medya-izolasyon-b")).AssertNotFound()
	bBrowser.Get(duvarYolu("medya-izolasyon-b")).AssertOK()

	env.orgBrowser.Post(medyaKararYolu(env.evID, eventOnly), url.Values{"decision": {"onayla"}}).AssertRedirect(panel)
	env.u2Browser.Get(wall).AssertProp("posts.0.team_id", env.team1ID).AssertProp("posts.0.tags.0.user_id", env.u2.ID)
	env.u2Browser.Get(wall+"?kisi="+strconv.FormatInt(env.u2.ID, 10)).AssertProp("posts.0.id", eventOnly)
	env.u2Browser.Get(wall + "?takim=" + strconv.FormatInt(env.team2ID, 10)).AssertPropMissing("posts.0")

	// Gün, etkinliğin saat dilimine göre ayrılır: aynı an bu iki dilimde hep farklı güne düşer.
	onay, err := db.SelectOne[time.Time](env.c.Context(), `SELECT moderated_at FROM media_posts WHERE id = ?`, eventOnly)
	if err != nil {
		t.Fatal(err)
	}
	for dilim, diger := range map[string]string{"Pacific/Kiritimati": "Pacific/Pago_Pago", "Pacific/Pago_Pago": "Pacific/Kiritimati"} {
		env.c.Post(etkinlikYolu(env.evID)+"/ayarlar", url.Values{"key": {"saat_dilimi"}, "value": {strconv.Quote(dilim)}}).AssertRedirect(etkinlikYolu(env.evID))
		gun, digerGun := onay.In(saatDilimi(t, dilim)).Format(time.DateOnly), onay.In(saatDilimi(t, diger)).Format(time.DateOnly)
		env.u2Browser.Get(wall+"?tarih="+gun).AssertProp("posts.0.id", eventOnly).AssertProp("filters.tarih", gun)
		env.u2Browser.Get(wall + "?tarih=" + digerGun).AssertPropMissing("posts.0")
	}
	env.u2Browser.Get(wall+"?tarih=bozuk").AssertProp("posts.0.id", eventOnly).AssertProp("filters.tarih", "")
	env.u2Browser.Get(wall+"?ekran=1").AssertProp("screen", true)

	env.orgBrowser.Post(panel+"/albumler", url.Values{"title": {"Açılış"}, "visibility": {"public"}}).AssertRedirect(panel)
	albumID := medyaSayisi(t, env.c, `SELECT id::int FROM media_albums WHERE event_id = ?`, env.evID)
	itemPath := fmt.Sprintf("%s/albumler/%d/ogeler", panel, albumID)
	env.orgBrowser.From(panel).Post(panel+"/albumler", url.Values{"title": {" açılış "}, "visibility": {"public"}}).AssertRedirectBackWithErrors("title")
	env.orgBrowser.From(panel).Post(itemPath, url.Values{"post_id": {strconv.FormatInt(pending, 10)}}).AssertRedirectBackWithErrors("post_id")
	env.orgBrowser.Post(itemPath, url.Values{"post_id": {strconv.FormatInt(eventOnly, 10)}}).AssertRedirect(panel)
	albumPage := fmt.Sprintf("/etkinlikler/%s/albumler/%d", env.slug, albumID)
	env.u2Browser.Get(albumPage).AssertOK().AssertProp("page.posts.0.id", eventOnly)
	env.c.NewBrowser().Get(albumPage).AssertOK().AssertPropMissing("page.posts.0")
	bBrowser.Post(fmt.Sprintf("%s/medya/albumler/%d/ogeler", etkinlikYolu(other), albumID),
		url.Values{"post_id": {strconv.FormatInt(eventOnly, 10)}}).AssertNotFound()
	veritabaniEtkinlikHatasi(t, env.c, "23514", `INSERT INTO media_album_items (event_id, album_id, post_id, added_by, added_at)
		VALUES (?, ?, ?, ?, now())`, env.evID, albumID, pending, env.org.ID)
	// Bileşik yabancı anahtar, paylaşımın başka etkinliğin kimliğiyle ilişkilendirilmesini engeller.
	veritabaniEtkinlikHatasi(t, env.c, "23503", `INSERT INTO media_likes (event_id, post_id, user_id, created_at)
		VALUES (?, ?, ?, now())`, other, eventOnly, bOrg.ID)
	veritabaniEtkinlikHatasi(t, env.c, "23514", `INSERT INTO media_person_tags (event_id, post_id, user_id) VALUES (?, ?, ?)`,
		env.evID, eventOnly, outsider.ID)

	// Etiketlenen kişi kendi etiketini kaldırabilir.
	env.u2Browser.Delete(fmt.Sprintf("%s/%d/etiketim", wall, eventOnly)).AssertRedirect(wall)
	env.c.AssertDatabaseMissing("media_person_tags", db.Values{"post_id": eventOnly, "user_id": env.u2.ID})
}

func TestMedyaBegeniYorumVeUygunsuzIcerikBildirimi(t *testing.T) {
	// NEDEN: Beğeni kişi başına tektir; yorum yalnız üyelerce onaylı paylaşıma yapılır ve gerekçeyle gizlenir;
	// uygunsuz içerik bildirimi kişi başına tektir ve organizatör "kaldır" dediğinde paylaşım kaldırılıp tüm açık
	// bildirimler kapanır; arşivlenen etkinlikte sosyal içerik DB düzeyinde değiştirilemez.
	env := jamTeslimOrtamHazirla(t, "medya-etkilesim")
	wall := duvarYolu(env.slug)
	panel := etkinlikYolu(env.evID) + "/medya"
	medyaBaglantiPaylas(env.orgBrowser, env.slug, "Ödül töreni", "public", nil).AssertRedirect(wall)
	postID := sonMedyaID(t, env.c)
	post := fmt.Sprintf("%s/%d", wall, postID)

	env.u1Browser.From(wall).Post(post+"/begeni", url.Values{}).AssertRedirect(wall)
	env.u1Browser.Get(wall).AssertProp("posts.0.like_count", 1).AssertProp("posts.0.liked", true)
	env.u1Browser.From(wall).Delete(post + "/begeni").AssertRedirect(wall)
	env.u1Browser.Get(wall).AssertProp("posts.0.like_count", 0)
	env.c.NewBrowser().Post(post+"/begeni", url.Values{}).AssertRedirect("/giris")
	_, visitor := rolluTarayici(t, env, "medya-etkilesim-ziyaretci", "visitor")
	visitor.Post(post+"/begeni", url.Values{}).AssertForbidden()
	visitor.Post(post+"/yorumlar", url.Values{"body": {"Merhaba"}}).AssertForbidden()

	env.u2Browser.From(post).Post(post+"/yorumlar", url.Values{"body": {"   "}}).AssertRedirectBackWithErrors("body")
	env.u2Browser.Post(post+"/yorumlar", url.Values{"body": {"Harika bir gündü"}}).AssertRedirect(post)
	commentID := medyaSayisi(t, env.c, `SELECT id::int FROM media_comments WHERE post_id = ?`, postID)
	env.orgBrowser.From(panel).Post(fmt.Sprintf("%s/yorumlar/%d/gizle", panel, commentID), url.Values{}).AssertRedirectBackWithErrors("reason")
	env.orgBrowser.Post(fmt.Sprintf("%s/yorumlar/%d/gizle", panel, commentID), url.Values{"reason": {"Hakaret"}}).AssertRedirect(panel)
	env.u1Browser.Get(post).AssertPropMissing("page.comments.0")
	veritabaniEtkinlikHatasi(t, env.c, "23514", `UPDATE media_comments SET hidden_at = NULL, hidden_by = NULL, hidden_reason = NULL WHERE id = ?`, commentID)
	veritabaniEtkinlikHatasi(t, env.c, "23514", `DELETE FROM media_comments WHERE id = ?`, commentID)

	env.u1Browser.Post(post+"/bildir", url.Values{"reason": {"Yüzüm izinsiz paylaşıldı"}}).AssertRedirect(post)
	env.u1Browser.From(post).Post(post+"/bildir", url.Values{"reason": {"Tekrar"}}).AssertRedirectBackWithErrors("reason")
	visitor.Post(post+"/bildir", url.Values{"reason": {"Uygunsuz"}}).AssertRedirect(post)
	reportID := medyaSayisi(t, env.c, `SELECT min(id)::int FROM media_reports WHERE post_id = ?`, postID)
	env.orgBrowser.From(panel).Post(fmt.Sprintf("%s/bildirimler/%d", panel, reportID), url.Values{"action": {"kaldir"}}).
		AssertRedirectBackWithErrors("reason")
	env.orgBrowser.Post(fmt.Sprintf("%s/bildirimler/%d", panel, reportID), url.Values{"action": {"kaldir"}, "reason": {"Rıza yok"}}).
		AssertRedirect(panel)
	env.c.AssertDatabaseHas("media_posts", db.Values{"id": postID, "status": "removed", "status_reason": "Rıza yok"})
	if n := medyaSayisi(t, env.c, `SELECT count(*)::int FROM media_reports WHERE post_id = ? AND resolution = 'kaldirildi'`, postID); n != 2 {
		t.Fatalf("iki açık bildirim de kapanmalıydı, kapanan %d", n)
	}
	env.u2Browser.Post(post+"/yorumlar", url.Values{"body": {"Hâlâ burada mı?"}}).AssertNotFound()

	arsivIcinZamanaGit(t, env.c, map[*laraveltest.Client]string{env.u1Browser: env.u1.Email})
	etkinlikDurum(env.c, env.evID, "archived")
	veritabaniEtkinlikHatasi(t, env.c, "23514", `INSERT INTO media_likes (event_id, post_id, user_id, created_at) VALUES (?, ?, ?, now())`,
		env.evID, postID, env.u2.ID)
	medyaBaglantiPaylas(env.u1Browser, env.slug, "Arşivden sonra", "public", nil).AssertForbidden()
}

func TestMedyaCanliDuvarIcerikTasimayanSinyalVeETag(t *testing.T) {
	// NEDEN: Canlı duvar yayını yalnız "yenile" sinyali olmalı (içerik, yazar veya gerekçe taşımamalı); etkinliğe özel
	// paylaşım genel kanala sinyal vermemeli, ret sinyal üretmemeli; yayın yokken kullanılan sürüm uç noktası
	// değişmeyen duvar için 304 dönmeli ve yalnız izleyicinin görebildiği değişiklikle güncellenmeli.
	env := jamTeslimOrtamHazirla(t, "medya-canli", laraveltest.Env(map[string]string{"BROADCAST_CONNECTION": "log"}))
	yayinlar := broadcasttest.New(env.c)
	wall := duvarYolu(env.slug)
	panel := etkinlikYolu(env.evID) + "/medya"
	guest := env.c.NewBrowser()

	first := guest.Get(wall + "/surum").AssertOK()
	etag := first.Header.Get("ETag")
	if etag == "" {
		t.Fatal("sürüm uç noktası ETag göndermedi")
	}
	guest.WithHeader("If-None-Match", etag).Get(wall + "/surum").AssertNotModified()

	medyaBaglantiPaylas(env.u1Browser, env.slug, "Gizli bekleyen", "public", nil).AssertRedirect(wall)
	pending := sonMedyaID(t, env.c)
	yayinlar.AssertNothingBroadcasted()
	guest.WithHeader("If-None-Match", etag).Get(wall + "/surum").AssertNotModified()
	env.orgBrowser.Post(medyaKararYolu(env.evID, pending), url.Values{"decision": {"reddet"}, "reason": {"Bulanık"}}).AssertRedirect(panel)
	yayinlar.AssertNothingBroadcasted()

	medyaBaglantiPaylas(env.u1Browser, env.slug, "Ekibe özel", "event", nil).AssertRedirect(wall)
	eventOnly := sonMedyaID(t, env.c)
	env.orgBrowser.Post(medyaKararYolu(env.evID, eventOnly), url.Values{"decision": {"onayla"}}).AssertRedirect(panel)
	guest.WithHeader("If-None-Match", etag).Get(wall + "/surum").AssertNotModified()
	env.u2Browser.WithHeader("If-None-Match", etag).Get(wall + "/surum").AssertOK()

	medyaBaglantiPaylas(env.u1Browser, env.slug, "Herkese açık", "public", nil).AssertRedirect(wall)
	public := sonMedyaID(t, env.c)
	env.orgBrowser.Post(medyaKararYolu(env.evID, public), url.Values{"decision": {"onayla"}}).AssertRedirect(panel)
	guest.WithHeader("If-None-Match", etag).Get(wall + "/surum").AssertOK()

	sent := yayinlar.Broadcasted[events.MedyaDuvariGuncellendi]()
	if len(sent) != 2 {
		t.Fatalf("iki onay için iki sinyal bekleniyordu, gelen %d", len(sent))
	}
	if len(sent[0].Channels) != 1 || sent[0].Channels[0] != broadcast.Private(fmt.Sprintf("etkinlik.%d.duvar", env.evID)) {
		t.Fatalf("etkinliğe özel paylaşım yalnız üye kanalına gitmeli: %v", sent[0].Channels)
	}
	if len(sent[1].Channels) != 2 || sent[1].Channels[1] != broadcast.Public(fmt.Sprintf("etkinlik.%d.duvar.genel", env.evID)) {
		t.Fatalf("açık paylaşım genel kanala da gitmeli: %v", sent[1].Channels)
	}
	payload := sent[1].Payload()
	if len(payload) != 1 || payload["etkinlik_id"] != float64(env.evID) {
		t.Fatalf("sinyal yükü yalnız etkinlik kimliği taşımalı: %v", payload)
	}

	// Canlı prop üye için özel, misafir için genel kanalı dinler.
	if body := env.u2Browser.Get(wall).AssertOK().Body; !strings.Contains(body, fmt.Sprintf("etkinlik.%d.duvar", env.evID)) {
		t.Fatal("üye sayfası özel duvar kanalını dinlemiyor")
	}
	if body := guest.Get(wall).AssertOK().Body; strings.Contains(body, fmt.Sprintf(`etkinlik.%d.duvar"`, env.evID)) ||
		!strings.Contains(body, fmt.Sprintf("etkinlik.%d.duvar.genel", env.evID)) {
		t.Fatal("misafir sayfası yalnız genel duvar kanalını dinlemeli")
	}
}
