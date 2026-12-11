package services

import (
	"context"

	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/session"
)

type SessionStore struct{}

func (SessionStore) database(ctx context.Context) *session.DatabaseStore {
	settings := config.From(ctx).Session
	return session.NewDatabaseStore(db.From(ctx), settings.Table, settings.Lifetime)
}

func (s SessionStore) Read(ctx context.Context, id string) ([]byte, error) {
	return s.database(ctx).Read(ctx, id)
}

func (s SessionStore) Write(ctx context.Context, id string, data []byte, write session.Write) error {
	// Kimlikli satır, kullanıcı kilidi altında açılır. İptalden sonra geciken
	// bir HTTP yanıtı aynı oturumu yeniden ekleyemez.
	write.Existing = write.Existing || write.UserID != ""
	return s.database(ctx).Write(ctx, id, data, write)
}

func (s SessionStore) Destroy(ctx context.Context, id string) error {
	return s.database(ctx).Destroy(ctx, id)
}

func (s SessionStore) CollectGarbage(ctx context.Context) error {
	return s.database(ctx).CollectGarbage(ctx)
}
