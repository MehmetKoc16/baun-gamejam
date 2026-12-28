package services

import (
	"context"
	"net/url"
	"regexp"
	"strings"
	"unicode"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/models"
)

const ProfilGuncellendi = "profil_guncellendi"

type Profil struct{}

type ProfilBilgisi struct {
	Name               string  `json:"name"`
	Email              string  `json:"email"`
	Phone              *string `json:"phone"`
	GitHubURL          *string `json:"github_url" db:"github_url"`
	Bio                *string `json:"bio"`
	ArchiveNameConsent bool    `json:"archive_name_consent"`
}

type ProfilGirdisi struct {
	Name               string
	Phone              string
	GitHubURL          string
	Bio                string
	ArchiveNameConsent bool
}

var githubProfile = regexp.MustCompile(`^https://github\.com/([A-Za-z0-9](?:[A-Za-z0-9-]{0,37}[A-Za-z0-9])?)$`)

func (Profil) Show(ctx context.Context, userID int64) (ProfilBilgisi, error) {
	return db.SelectOne[ProfilBilgisi](ctx, `SELECT name, email, phone, github_url, bio, archive_name_consent
		FROM users WHERE id = ?`, userID)
}

func (Profil) Update(ctx context.Context, input ProfilGirdisi, info IstekBilgisi) error {
	input.Name = strings.TrimSpace(input.Name)
	input.Phone = strings.TrimSpace(input.Phone)
	input.GitHubURL = strings.TrimSpace(input.GitHubURL)
	input.Bio = strings.TrimSpace(input.Bio)
	if len([]rune(input.Name)) < 2 || len([]rune(input.Name)) > 100 || hasControl(input.Name) {
		return eventInput("name", "Ad 2-100 karakter olmalı ve denetim karakteri içermemeli.")
	}
	if input.Phone != "" {
		if len([]rune(input.Phone)) > 32 {
			return eventInput("phone", "Telefon en fazla 32 karakter olabilir.")
		}
		digits := 0
		for _, r := range input.Phone {
			if r >= '0' && r <= '9' {
				digits++
				continue
			}
			if !strings.ContainsRune(" +-()", r) {
				return eventInput("phone", "Telefon yalnızca rakam, boşluk, +, - ve parantez içerebilir.")
			}
		}
		if digits < 7 || digits > 20 {
			return eventInput("phone", "Telefon 7-20 rakam içermeli.")
		}
	}
	if input.GitHubURL != "" {
		parsed, err := url.Parse(input.GitHubURL)
		if err != nil || parsed.User != nil || parsed.RawQuery != "" || parsed.Fragment != "" || !githubProfile.MatchString(input.GitHubURL) {
			return eventInput("github_url", "GitHub adresi https://github.com/kullanici biçiminde olmalı.")
		}
	}
	if len([]rune(input.Bio)) > 500 || strings.ContainsRune(input.Bio, 0) {
		return eventInput("bio", "Tanıtım en fazla 500 karakter olmalı.")
	}

	return db.Transaction(ctx, func(tx context.Context) error {
		user, err := db.SelectOne[ProfilBilgisi](tx, `SELECT name, email, phone, github_url, bio, archive_name_consent
			FROM users WHERE id = ? FOR UPDATE`, models.CurrentUser(tx).ID)
		if err != nil {
			return err
		}
		phone := nullable(input.Phone)
		github := nullable(input.GitHubURL)
		bio := nullable(input.Bio)
		fields := make([]string, 0, 5)
		if user.Name != input.Name {
			fields = append(fields, "name")
		}
		if !same(user.Phone, phone) {
			fields = append(fields, "phone")
		}
		if !same(user.GitHubURL, github) {
			fields = append(fields, "github_url")
		}
		if !same(user.Bio, bio) {
			fields = append(fields, "bio")
		}
		if user.ArchiveNameConsent != input.ArchiveNameConsent {
			fields = append(fields, "archive_name_consent")
		}
		if len(fields) == 0 {
			return nil
		}
		if _, err := db.Exec(tx, `UPDATE users SET name = ?, phone = ?, github_url = ?, bio = ?, archive_name_consent = ?, updated_at = ? WHERE id = ?`,
			input.Name, phone, github, bio, input.ArchiveNameConsent, date.Now(tx), models.CurrentUser(tx).ID); err != nil {
			return err
		}
		actor := models.CurrentUser(tx).ID
		return audit(tx, info, &actor, &actor, ProfilGuncellendi, "user", nil, &AuditState{ChangedFields: fields})
	})
}

func nullable(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}

func same(a, b *string) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return *a == *b
}

func hasControl(value string) bool {
	for _, r := range value {
		if unicode.IsControl(r) {
			return true
		}
	}
	return false
}
