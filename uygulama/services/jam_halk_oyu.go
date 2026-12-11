package services

import (
	"context"
	"database/sql"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/models"
)

type JamVoteAccess struct {
	CanVote      bool  `json:"can_vote"`
	AlreadyVoted bool  `json:"already_voted"`
	GameID       int64 `json:"-"`
	EventID      int64 `json:"-"`
	OwnGame      bool  `json:"-"`
	Open         bool  `json:"-"`
	Eligible     bool  `json:"-"`
}

func (Jam) PublicVoteAccess(ctx context.Context, slug, game string) (JamVoteAccess, error) {
	user := models.CurrentUser(ctx)
	if user == nil {
		return JamVoteAccess{}, nil
	}
	now := date.Now(ctx)
	row, err := db.SelectOne[JamVoteAccess](ctx, `SELECT g.id AS game_id, e.id AS event_id,
		coalesce(e.status = 'published' AND e.results_publish_at > ?
			AND (s.value->>'baslangic')::timestamptz <= ? AND (s.value->>'bitis')::timestamptz > ?, false) AS open,
		EXISTS (SELECT 1 FROM event_memberships m JOIN users u ON u.id = m.user_id
			WHERE m.event_id = e.id AND m.user_id = ? AND m.role IN ('participant', 'visitor')
			AND m.revoked_at IS NULL AND u.is_active) AS eligible,
		EXISTS (SELECT 1 FROM team_members tm WHERE tm.event_id = e.id AND tm.team_id = g.team_id AND tm.user_id = ?) AS own_game,
		EXISTS (SELECT 1 FROM public_votes v WHERE v.event_id = e.id AND v.voter_user_id = ?) AS already_voted
		`+juryGamesSQL+` JOIN events e ON e.id = g.event_id
		LEFT JOIN event_settings s ON s.event_id = e.id AND s.setting_key = 'halk_oyu_penceresi'
		WHERE e.slug = ? AND g.slug = ? AND e.visibility = 'public' AND e.status IN ('published', 'archived')
		AND g.status = 'published'`, now, now, now, user.ID, user.ID, user.ID, slug, game)
	row.CanVote = row.Open && row.Eligible && !row.OwnGame && !row.AlreadyVoted
	return row, err
}

const insertPublicVoteSQL = `INSERT INTO public_votes (event_id, game_id, voter_user_id, created_at)
	VALUES (?, ?, ?, ?) ON CONFLICT (event_id, voter_user_id) DO NOTHING`

func (j Jam) CastPublicVote(ctx context.Context, slug, game string) error {
	return db.Transaction(ctx, func(tx context.Context) error {
		user := models.CurrentUser(tx)
		if user == nil {
			return sql.ErrNoRows
		}
		// Paylaşımlı kilit oyların yarışmasına izin verir ve pencere/rol/sonuç değişikliklerini sıralar.
		if _, err := db.SelectOne[int64](tx, `SELECT id FROM events WHERE slug = ? FOR SHARE`, slug); err != nil {
			return err
		}
		state, err := j.PublicVoteAccess(tx, slug, game)
		if err != nil {
			return err
		}
		if !state.Eligible {
			return sql.ErrNoRows
		}
		if !state.Open {
			return eventInput("vote", "Halk oylaması şu anda açık değil.")
		}
		if state.OwnGame {
			return eventInput("vote", "Kendi takımınızın oyununa oy veremezsiniz.")
		}
		result, err := db.Exec(tx, insertPublicVoteSQL, state.EventID, state.GameID, user.ID, date.Now(tx))
		if err != nil {
			return err
		}
		written, err := result.RowsAffected()
		if err != nil {
			return err
		}
		if written == 0 {
			return eventInput("vote", "Bu etkinlikte zaten oy verdiniz.")
		}
		return eventAudit(tx, state.EventID, state.GameID, "halk_oyu_verildi", "game", nil, nil)
	})
}
