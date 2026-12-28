// Yük ölçümü. Tek başına değil, uygulama/tests/e2e/sunucu_test.go tarafından E2E_ISTEMCI=yuk
// ile izole bir sunucuya karşı çalıştırılır; yalnız standart kütüphane kullanır.
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"os"
	"slices"
	"strings"
	"sync"
	"time"
)

const (
	eventA = "baun-game-jam-2026-guz"
	eventB = "baun-game-jam-2026-bahar"
	eventC = "baun-game-jam-2025-kis"
	stage  = 10 * time.Second
)

var (
	base      = os.Getenv("E2E_ADRES")
	levels    = []int{1, 10, 25, 50}
	transport = &http.Transport{MaxIdleConns: 200, MaxIdleConnsPerHost: 100}
)

type user struct{ client *http.Client }

func newUser() *user {
	jar, _ := cookiejar.New(nil)
	return &user{&http.Client{Jar: jar, Transport: transport, Timeout: 30 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}
}

func (u *user) send(method, path string, form url.Values) (int, time.Duration, error) {
	var body io.Reader
	if form != nil {
		body = strings.NewReader(form.Encode())
	}
	request, err := http.NewRequest(method, base+path, body)
	if err != nil {
		return 0, 0, err
	}
	if method != http.MethodGet {
		request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		request.Header.Set("Accept", "application/json")
		for _, cookie := range u.client.Jar.Cookies(request.URL) {
			if cookie.Name == "XSRF-TOKEN" {
				token, err := url.QueryUnescape(cookie.Value)
				if err != nil {
					return 0, 0, err
				}
				request.Header.Set("X-XSRF-TOKEN", token)
			}
		}
	}
	start := time.Now()
	response, err := u.client.Do(request)
	if err != nil {
		return 0, time.Since(start), err
	}
	_, err = io.Copy(io.Discard, response.Body)
	_ = response.Body.Close()
	return response.StatusCode, time.Since(start), err
}

func login(email string) (*user, error) {
	u := newUser()
	if _, _, err := u.send(http.MethodGet, "/giris", nil); err != nil {
		return nil, err
	}
	status, _, err := u.send(http.MethodPost, "/giris", url.Values{"email": {email}, "password": {os.Getenv("DEMO_PAROLA")}})
	if err != nil || status >= 400 {
		return nil, fmt.Errorf("%s girişi: durum %d, %v", email, status, err)
	}
	if status, _, err = u.send(http.MethodGet, "/profil", nil); err != nil || status != http.StatusOK {
		return nil, fmt.Errorf("%s oturumu açılmadı: durum %d, %v", email, status, err)
	}
	return u, nil
}

type result struct {
	status int
	took   time.Duration
	err    error
}

func percentile(sorted []time.Duration, p int) float64 {
	if len(sorted) == 0 {
		return 0
	}
	// En yakın sıra yöntemi.
	return ms(sorted[(len(sorted)*p+99)/100-1])
}

func ms(d time.Duration) float64 { return float64(d.Microseconds()) / 1000 }

// load n eşzamanlı işçiyle aynı yolu süre dolana kadar ister; 429'lar gecikme ve hata dışında sayılır.
func load(name, path string, n int, users []*user) (failed bool) {
	var (
		mutex   sync.Mutex
		results []result
		group   sync.WaitGroup
	)
	start := time.Now()
	for i := range n {
		group.Add(1)
		go func() {
			defer group.Done()
			u := users[i%len(users)]
			var own []result
			for time.Since(start) < stage {
				status, took, err := u.send(http.MethodGet, path, nil)
				own = append(own, result{status, took, err})
			}
			mutex.Lock()
			results = append(results, own...)
			mutex.Unlock()
		}()
	}
	group.Wait()
	elapsed := time.Since(start)

	var (
		times         []time.Duration
		sum           time.Duration
		limited, errs int
		kinds         = map[string]int{}
	)
	for _, r := range results {
		switch {
		case r.status == http.StatusTooManyRequests:
			limited++
			continue
		case r.err != nil:
			errs++
			kinds[r.err.Error()]++
		case r.status != http.StatusOK:
			errs++
			kinds[fmt.Sprintf("HTTP %d", r.status)]++
		}
		times = append(times, r.took)
		sum += r.took
	}
	slices.Sort(times)
	average := 0.0
	if len(times) > 0 {
		average = ms(sum) / float64(len(times))
	}
	fmt.Printf("| %s | %d | %d | %.0f | %.1f | %.1f | %.1f | %.1f | %%%.2f | %d |\n", name, n, len(results),
		float64(len(results))/elapsed.Seconds(), average, percentile(times, 50), percentile(times, 95), percentile(times, 99),
		100*float64(errs)/float64(max(len(results), 1)), limited)
	for kind, count := range kinds {
		fmt.Printf("  hata: %s × %d\n", kind, count)
	}
	return errs > 0
}

// race her seçmenin aynı oyu iki kez, hepsini aynı anda gönderir.
func race(voters []*user, organizer *user) error {
	now := time.Now().UTC()
	window, err := json.Marshal(map[string]string{
		"baslangic": now.Add(-time.Hour).Format(time.RFC3339), "bitis": now.Add(time.Hour).Format(time.RFC3339)})
	if err != nil {
		return err
	}
	for _, step := range []struct {
		path string
		form url.Values
	}{
		{"/yonetim/etkinlikler/2/ayarlar", url.Values{"key": {"halk_oyu_penceresi"}, "value": {string(window)}}},
		{"/yonetim/etkinlikler/2/oyunlar/" + os.Getenv("E2E_OY_ID") + "/yayinla", url.Values{}},
	} {
		status, _, err := organizer.send(http.MethodPost, step.path, step.form)
		if err != nil || status >= 400 {
			return fmt.Errorf("oylama hazırlığı %s: durum %d, %v", step.path, status, err)
		}
	}

	path := "/etkinlikler/" + eventB + "/oyunlar/" + os.Getenv("E2E_OY_OYUN") + "/oy"
	results := make([][2]result, len(voters))
	ready := make(chan struct{})
	var group sync.WaitGroup
	for i, voter := range voters {
		for attempt := range 2 {
			group.Add(1)
			go func() {
				defer group.Done()
				<-ready
				status, took, err := voter.send(http.MethodPost, path, url.Values{})
				results[i][attempt] = result{status, took, err}
			}()
		}
	}
	start := time.Now()
	close(ready)
	group.Wait()
	elapsed := time.Since(start)

	var times []time.Duration
	counts := map[int]int{}
	wrong := 0
	for _, pair := range results {
		accepted := 0
		for _, r := range pair {
			counts[r.status]++
			times = append(times, r.took)
			if r.err == nil && r.status < 400 {
				accepted++
			}
		}
		if accepted != 1 {
			wrong++
		}
	}
	slices.Sort(times)
	fmt.Printf("\nHalk oyu yarışı: %d seçmen × 2 eşzamanlı istek, toplam süre %.0f ms\n", len(voters), ms(elapsed))
	fmt.Printf("p50 %.1f ms, p95 %.1f ms, en yavaş %.1f ms; yanıt kodu dağılımı %v\n",
		percentile(times, 50), percentile(times, 95), ms(times[len(times)-1]), counts)
	if wrong > 0 {
		return fmt.Errorf("%d seçmende kabul edilen istek sayısı 1 değil", wrong)
	}
	fmt.Println("Her seçmenin iki isteğinden yalnız biri kabul edildi.")
	return nil
}

func run() error {
	if base == "" || !strings.HasPrefix(base, "http://127.0.0.1:") {
		return errors.New("E2E_ADRES yalnız http://127.0.0.1:<port> olabilir")
	}
	var participants []*user
	for i := 1; i <= 24; i++ {
		u, err := login(fmt.Sprintf("katilimci%02d@ornek.edu.tr", i))
		if err != nil {
			return err
		}
		participants = append(participants, u)
	}
	organizer, err := login("org.mali@ornek.edu.tr")
	if err != nil {
		return err
	}
	visitors := make([]*user, levels[len(levels)-1])
	for i := range visitors {
		visitors[i] = newUser()
	}

	fmt.Println("| Senaryo | Eşzamanlı | İstek | RPS | Ort. ms | p50 | p95 | p99 | Hata | 429 |")
	fmt.Println("|---|---|---|---|---|---|---|---|---|---|")
	failed := false
	for _, s := range []struct {
		name, path string
		users      []*user
	}{
		{"Ana sayfa `/`", "/", visitors},
		{"Etkinlik sayfası", "/etkinlikler/" + eventA, visitors},
		{"`/arsiv`", "/arsiv", visitors},
		{"Oyun sayfası", "/etkinlikler/" + eventC + "/oyunlar/" + os.Getenv("E2E_OYUN"), visitors},
		{"Katılımcı: `/oturumlar`", "/oturumlar", participants},
		{"Katılımcı: takım sayfası", "/etkinlikler/" + eventB + "/takim", participants},
		{"Organizatör: başvurular masası", "/yonetim/etkinlikler/1/basvurular", []*user{organizer}},
	} {
		for _, n := range levels {
			failed = load(s.name, s.path, n, s.users) || failed
		}
	}

	var voters []*user
	for _, email := range strings.Split(os.Getenv("E2E_SECMENLER"), ",") {
		u, err := login(email)
		if err != nil {
			return err
		}
		voters = append(voters, u)
	}
	if err := race(voters, organizer); err != nil {
		return err
	}
	if failed {
		return errors.New("okuma ölçümlerinde hatalı yanıt var")
	}
	return nil
}

func main() {
	if err := run(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
