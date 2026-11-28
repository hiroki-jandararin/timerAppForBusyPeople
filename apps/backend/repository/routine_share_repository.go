package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/hiroki-jandararin/apps/backend/domain"
)

type postgresRoutineShareRepository struct {
	db *sql.DB
}

// 取り込みでトランザクションを開始するため、dbExecutor ではなく *sql.DB を受け取る
func NewPostgresRoutineShareRepository(db *sql.DB) domain.RoutineShareRepository {
	return &postgresRoutineShareRepository{db: db}
}

func (r *postgresRoutineShareRepository) FindActive(routineID string) (*domain.RoutineShare, error) {
	query := `SELECT token, routine_id, created_at, revoked_at FROM routine_shares WHERE routine_id = $1 AND revoked_at IS NULL`
	share, err := scanShare(r.db.QueryRowContext(context.Background(), query, routineID))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return share, err
}

func (r *postgresRoutineShareRepository) CreateOrGetActive(routineID, token string) (*domain.RoutineShare, error) {
	insert := `
		INSERT INTO routine_shares (token, routine_id) VALUES ($1, $2)
		ON CONFLICT (routine_id) WHERE revoked_at IS NULL DO NOTHING`
	if _, err := r.db.ExecContext(context.Background(), insert, token, routineID); err != nil {
		return nil, err
	}
	share, err := r.FindActive(routineID)
	if err != nil {
		return nil, err
	}
	if share == nil {
		// 挿入と取得の間に無効化された場合
		return nil, errors.New("有効な共有リンクを取得できませんでした")
	}
	return share, nil
}

func (r *postgresRoutineShareRepository) Revoke(routineID string) error {
	query := `UPDATE routine_shares SET revoked_at = NOW() WHERE routine_id = $1 AND revoked_at IS NULL`
	_, err := r.db.ExecContext(context.Background(), query, routineID)
	return err
}

func scanShare(row *sql.Row) (*domain.RoutineShare, error) {
	var share domain.RoutineShare
	var revokedAt sql.NullTime
	if err := row.Scan(&share.Token, &share.RoutineID, &share.CreatedAt, &revokedAt); err != nil {
		return nil, err
	}
	if revokedAt.Valid {
		share.RevokedAt = &revokedAt.Time
	}
	return &share, nil
}

func (r *postgresRoutineShareRepository) FindSharedRoutine(token string) (*domain.SharedRoutine, error) {
	return findSharedRoutine(r.db, token)
}

func findSharedRoutine(db dbExecutor, token string) (*domain.SharedRoutine, error) {
	query := `
		SELECT r.name, r.target_duration_sec, r.items
		FROM routine_shares s
		JOIN routines r ON r.id = s.routine_id
		WHERE s.token = $1 AND s.revoked_at IS NULL`
	var shared domain.SharedRoutine
	var itemsJSON []byte
	err := db.QueryRowContext(context.Background(), query, token).Scan(&shared.Name, &shared.TargetDurationSec, &itemsJSON)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrShareNotFound
	}
	if err != nil {
		return nil, err
	}

	var items []domain.RoutineItem
	if err := json.Unmarshal(itemsJSON, &items); err != nil {
		return nil, err
	}
	shared.Items = make([]domain.SharedRoutineItem, 0, len(items))
	for _, item := range items {
		shared.Items = append(shared.Items, domain.SharedRoutineItem{
			Type:        item.Type,
			Title:       item.Title,
			DurationSec: item.DurationSec,
			VoiceText:   item.VoiceText,
		})
	}
	return &shared, nil
}

func (r *postgresRoutineShareRepository) ImportByToken(userID, token string, limit int, build func(*domain.SharedRoutine) *domain.Routine) (*domain.Routine, error) {
	ctx := context.Background()
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback() // コミット後は何もしない

	// 同じ人の取り込みを直列にして、件数確認と INSERT の間に他の取り込みが入らないようにする
	if _, err := tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock(hashtext($1))`, userID); err != nil {
		return nil, err
	}

	shared, err := findSharedRoutine(tx, token)
	if err != nil {
		return nil, err
	}

	var count int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM routines WHERE user_id = $1`, userID).Scan(&count); err != nil {
		return nil, err
	}
	if count >= limit {
		return nil, domain.ErrRoutineLimitReached
	}

	routine := build(shared)
	if errs := routine.Validate(); len(errs) > 0 {
		return nil, fmt.Errorf("取り込むルーティンの検証に失敗しました: %s", errs[0])
	}
	itemsJSON, err := json.Marshal(routine.Items)
	if err != nil {
		return nil, err
	}
	insert := `INSERT INTO routines (id, user_id, name, target_duration_sec, items, created_at, updated_at) VALUES ($1, $2, $3, $4, $5, NOW(), NOW()) RETURNING created_at, updated_at`
	if err := tx.QueryRowContext(ctx, insert, routine.ID, userID, routine.Name, routine.TargetDurationSec, itemsJSON).
		Scan(&routine.CreatedAt, &routine.UpdatedAt); err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return routine, nil
}
