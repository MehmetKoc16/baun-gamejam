package feature_test

import (
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mailtest"

	"app/models"
	"app/services"
	"app/tests"
)

// sonuclariKesinlestir zamanlayıcının her dakika yaptığı işi yapar.
func sonuclariKesinlestir(t *testing.T, c *laraveltest.Client) {
	t.Helper()
	if err := services.From(c.Context()).Jam.FinalizeDueResults(c.Context()); err != nil {
		t.Fatal(err)
	}
}

func TestRetEdilenAdayEskiDavetiOnaylayamaz(t *testing.T) {
	// NEDEN: Davet gönderildikten sonra karar değişince eski bağlantı geçerli kalıyordu; reddedilen
	// aday katılımcı olup kontenjan tüketebiliyordu.
	c := tests.New(t, laraveltest.FakeDisk()).FreezeSecond()
	epostalar := mailtest.New(c)
	etkinlikAdmin(t, c)
	facID, deptID := fakulteVeBolumOlustur(t, c)
	evID := basvuruEtkinligiHazirla(t, c, "davet-ret")
	org := kullanici(t, c, "davet-ret-org", true, false)
	etkinlikRolVer(c, evID, org.Email, "organizer")
	basvuruPenceresineGit(t, c)
	ret := ozelBasvuruGonder(t, c, epostalar, "davet-ret", "ret@"+ornekEpostaAlani, "Ret Adayı", "20272901", "programci", 3, facID, deptID, "")
	onay := ozelBasvuruGonder(t, c, epostalar, "davet-ret", "onay@"+ornekEpostaAlani, "Onay Adayı", "20272902", "programci", 3, facID, deptID, "")
	orgBrowser := c.NewBrowser()
	zamanaGitVeGirisYap(t, c, "2027-03-08T10:00:00+03:00", map[*laraveltest.Client]string{orgBrowser: org.Email})
	kabulKararVer(t, orgBrowser, evID, ret, models.DecisionSelected, "Asil", 0)
	kabulKararVer(t, orgBrowser, evID, onay, models.DecisionSelected, "Asil", 0)
	kabulURL := etkinlikYolu(evID) + "/kabul"
	orgBrowser.Post(kabulURL+"/davet-gonder", url.Values{}).AssertRedirect(kabulURL)

	aday := func(email string) *laraveltest.Client {
		b := c.NewBrowser()
		b.PostJSON("/aktivasyon", baglantiFormu(davetEpostasindanAktivasyonTokeni(t, epostalar, email), yeniParola)).AssertNoContent()
		girisYap(b, email, yeniParola)
		return b
	}
	retAdayi, onayAdayi := aday("ret@"+ornekEpostaAlani), aday("onay@"+ornekEpostaAlani)
	const davet = "/etkinlikler/davet-ret/davet"

	kabulKararVer(t, orgBrowser, evID, ret, models.DecisionRejected, "Belge eksik", 0)
	c.AssertDatabaseHas("invitations", db.Values{"application_id": ret, "status": models.InvitationWithdrawn})
	// Gönderilememiş davet e-postası yeniden denenirse reddedilen adaya davet gitmez.
	delivery, err := db.SelectOne[int64](c.Context(), `UPDATE mail_deliveries SET status = 'queued', sent_at = NULL
		WHERE invitation_id = (SELECT id FROM invitations WHERE application_id = ?) RETURNING id`, ret)
	if err != nil {
		t.Fatal(err)
	}
	c.Attempt(services.SendInvitationMail{DeliveryID: delivery}).AssertSucceeded()
	c.AssertDatabaseHas("mail_deliveries", db.Values{"id": delivery, "status": models.MailStatusSkipped})
	retAdayi.PostJSON(davet+"/onayla", nil).AssertUnprocessable().AssertInvalid("invitation")
	c.AssertDatabaseMissing("event_memberships", db.Values{"event_id": evID, "public_name": "Ret Adayı", "role": "participant"})

	// Düzeltmeden önce kalmış kayıt: davet bekliyor ama son karar ret. Onay yine reddedilmeli.
	if _, err := db.Exec(c.Context(), `INSERT INTO invitations (event_id, application_id, user_id, category, decision_id, created_at, expires_at)
		SELECT event_id, application_id, user_id, category, decision_id, created_at, expires_at FROM invitations WHERE application_id = ?`, ret); err != nil {
		t.Fatal(err)
	}
	retAdayi.PostJSON(davet+"/onayla", nil).AssertUnprocessable().AssertInvalid("invitation")

	// Katılımını onaylamış adayın kararı sessizce değişmez; organizatör önce rolü geri alır.
	onayAdayi.Post(davet+"/onayla", url.Values{})
	c.AssertDatabaseHas("invitations", db.Values{"application_id": onay, "status": models.InvitationConfirmed})
	orgBrowser.PostJSON(fmt.Sprintf("%s/basvurular/%d/karar", etkinlikYolu(evID), onay),
		map[string]any{"outcome": models.DecisionRejected, "reason": "Vazgeçildi"}).AssertUnprocessable().AssertInvalid("outcome")
	c.AssertDatabaseHas("invitations", db.Values{"application_id": onay, "status": models.InvitationConfirmed})
}

func TestYayinSaatineKadarGelenOylarSonucaGirer(t *testing.T) {
	// NEDEN: Organizatör hesapladıktan sonra yayın saatine kadar gelen oylar sayılmıyor, yanlış oyun
	// birinci ilan ediliyordu. Kesin hesap yapılmadan kamuya eski sonuç da gösterilmemeli.
	for _, arsivle := range []bool{false, true} {
		t.Run(fmt.Sprintf("arsivle=%v", arsivle), func(t *testing.T) {
			env := jamTeslimOrtamHazirla(t, "gec-oy")
			now := date.Now(env.c.Context())
			a := jamJuriTestOyunuOlustur(t, env, env.team1ID, "a", "ESKI-BIRINCI", "", true, now)
			b := jamJuriTestOyunuOlustur(t, env, env.team2ID, "b", "GERCEK-BIRINCI", "", true, now)
			jamAyarKaydet(env, "odul_kategorileri", `[{"key":"halk","title":"Halkın Favorisi","kaynak":"halk_oyu","adet":1}]`)
			jamAyarKaydet(env, "halk_oyu_penceresi", `{"baslangic":"2027-03-15T09:00:00+03:00","bitis":"2027-03-16T12:00:00+03:00"}`)
			public := "/etkinlikler/gec-oy"
			path := etkinlikYolu(env.evID) + "/sonuclar"
			_, ilk := jamRolTarayicisi(t, env, "oy1", "visitor")
			ilk.Post(public+"/oyunlar/a/oy", nil).AssertRedirect(public + "/oyunlar/a")
			env.orgBrowser.Post(path, nil).AssertRedirect(path)
			env.c.AssertDatabaseHas("awards", db.Values{"event_id": env.evID, "game_id": a.ID})
			for i := range 2 {
				_, gec := jamRolTarayicisi(t, env, fmt.Sprintf("gec%d", i), "visitor")
				gec.Post(public+"/oyunlar/b/oy", nil).AssertRedirect(public + "/oyunlar/b")
			}

			zamanaGitVeGirisYap(t, env.c, "2027-03-16T12:00:00+03:00", map[*laraveltest.Client]string{env.orgBrowser: env.org.Email})
			guest := env.c.NewBrowser()
			guest.Get(public + "/sonuclar").AssertNotFound()
			env.orgBrowser.Get(path).AssertOK().AssertProp("page.finalizing", true).AssertProp("page.published", false)

			if arsivle {
				env.orgBrowser.Post(etkinlikYolu(env.evID)+"/durum", url.Values{"status": {models.EventArchived}}).AssertRedirect(etkinlikYolu(env.evID))
			} else {
				sonuclariKesinlestir(t, env.c)
				sonuclariKesinlestir(t, env.c) // İkinci çalışma bir şey değiştirmez.
				env.orgBrowser.PostJSON(path, nil).AssertUnprocessable().AssertInvalid("results")
				env.orgBrowser.Get(path).AssertOK().AssertProp("page.finalizing", false).AssertProp("page.published", true)
				guest.Get(public+"/sonuclar").AssertOK().AssertProp("page.awards.0.game_title", "GERCEK-BIRINCI")
			}
			env.c.AssertDatabaseHas("awards", db.Values{"event_id": env.evID, "game_id": b.ID, "placement": 1})
			env.c.AssertDatabaseMissing("awards", db.Values{"event_id": env.evID, "game_id": a.ID})
		})
	}
}

func TestTekRoluOlenIsciyiYenidenBaslatirVeKapanistaBekler(t *testing.T) {
	// NEDEN: Ücretsiz sunucuda kuyruk ya da zamanlayıcı ölünce site ayakta kaldığı için kimse fark
	// etmiyordu. Betik ölen işçiyi geri getirmeli, kapanışta üç sürece de haber verip beklemeli.
	sh, err := exec.LookPath("sh")
	if err != nil {
		t.Skip("sh yok")
	}
	betik, err := filepath.Abs("../../baslat.sh")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	// Sahte uygulama: kuyruk ilk çalışmada hemen ölür; diğerleri TERM gelene kadar bekler.
	sahte := `#!/bin/sh
ad="${1:-web}"
echo "basladi $ad" >> kayit
if [ "$ad" = migrate ]; then exit 0; fi
if [ "$ad" = queue:work ] && [ ! -f oldu ]; then : > oldu; exit 7; fi
trap 'echo "kapandi $ad" >> kayit; exit 0' TERM
while :; do sleep 0.1; done
`
	if err := os.WriteFile(filepath.Join(dir, "app"), []byte(sahte), 0o755); err != nil {
		t.Fatal(err)
	}
	surucu := `: > kayit
sh "$1" tek 2> hata &
pid=$!
i=0
while [ "$(grep -c "basladi queue:work" kayit)" -lt 2 ] || ! grep -q "basladi web" kayit || ! grep -q "basladi schedule:work" kayit; do
  i=$((i+1)); [ "$i" -gt 150 ] && { echo zaman-asimi; break; }; sleep 0.1
done
sleep 0.3
kill -TERM "$pid"; wait "$pid"; echo "cikis $?"; cat kayit hata`
	cmd := exec.Command(sh, "-c", surucu, "surucu", filepath.ToSlash(betik))
	cmd.Dir = dir
	cmd.WaitDelay = time.Second
	cmd.Env = append(os.Environ(), "UYGULAMA_DIZINI=.", "YENIDEN_BASLATMA_SN=0.2", "DEMO_SIFIRLA=false", "APP_KEY=")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	for _, want := range []string{"cikis 0", "kapandi web", "kapandi queue:work", "kapandi schedule:work", "queue:work durdu (kod 7)"} {
		if !strings.Contains(string(out), want) {
			t.Fatalf("%q bekleniyordu:\n%s", want, out)
		}
	}
}
