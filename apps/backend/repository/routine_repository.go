package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"

	"github.com/hiroki-jandararin/apps/backend/domain"
)

// *sql.DB と *sql.Tx の両方を受け取れるインターフェース
type dbExecutor interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
}

type postgresRoutineRepository struct {
	db dbExecutor
}

func NewPostgresRoutineRepository(db dbExecutor) domain.RoutineRepository {
	return &postgresRoutineRepository{db: db}
}

func (r *postgresRoutineRepository) FindAll(userID string) ([]domain.Routine, error) {
	query := `SELECT id, name, target_duration_sec, items, created_at, updated_at FROM routines WHERE user_id = $1`
	rows, err := r.db.QueryContext(context.Background(), query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	routines := []domain.Routine{}
	for rows.Next() {
		var routine domain.Routine
		var itemsJSON []byte
		if err := rows.Scan(&routine.ID, &routine.Name, &routine.TargetDurationSec, &itemsJSON, &routine.CreatedAt, &routine.UpdatedAt); err != nil {
			return nil, err
		}
		if err := json.Unmarshal(itemsJSON, &routine.Items); err != nil {
			return nil, err
		}
		routines = append(routines, routine)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return routines, nil
}

func (r *postgresRoutineRepository) FindByID(userID, id string) (*domain.Routine, error) {
	query := `SELECT id, name, target_duration_sec, items, created_at, updated_at FROM routines WHERE id = $1 AND user_id = $2`
	row := r.db.QueryRowContext(context.Background(), query, id, userID)

	var routine domain.Routine
	var itemsJSON []byte
	if err := row.Scan(&routine.ID, &routine.Name, &routine.TargetDurationSec, &itemsJSON, &routine.CreatedAt, &routine.UpdatedAt); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil // 見つからない場合は nil を返す
		}
		return nil, err
	}
	if err := json.Unmarshal(itemsJSON, &routine.Items); err != nil {
		return nil, err
	}
	return &routine, nil
}

func (r *postgresRoutineRepository) Delete(userID, id string) error {
	query := `DELETE FROM routines WHERE id = $1 AND user_id = $2`
	result, err := r.db.ExecContext(context.Background(), query, id, userID)
	if err != nil {
		return err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return domain.ErrRoutineNotFound
	}
	return nil
}

func (r *postgresRoutineRepository) Update(userID string, routine *domain.Routine) (*domain.Routine, error) {
	itemsJSON, err := json.Marshal(routine.Items)
	if err != nil {
		return nil, err
	}
	query := `
		INSERT INTO routines (id, user_id, name, target_duration_sec, items, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, NOW(), NOW())
		ON CONFLICT (id) DO UPDATE SET
			name = EXCLUDED.name,
			target_duration_sec = EXCLUDED.target_duration_sec,
			items = EXCLUDED.items,
			updated_at = NOW()
		WHERE routines.user_id = EXCLUDED.user_id
		RETURNING created_at, updated_at`
	err = r.db.QueryRowContext(context.Background(), query,
		routine.ID, userID, routine.Name, routine.TargetDurationSec, itemsJSON,
	).Scan(&routine.CreatedAt, &routine.UpdatedAt)
	if err != nil {
		// 他人の行と ID が衝突した場合は、更新されず行が返らない
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrRoutineNotFound
		}
		return nil, err
	}
	return routine, nil
}

func (r *postgresRoutineRepository) Create(userID string, routine *domain.Routine) (*domain.Routine, error) {
	itemsJSON, err := json.Marshal(routine.Items)
	if err != nil {
		return nil, err
	}
	query := `INSERT INTO routines (id, user_id, name, target_duration_sec, items, created_at, updated_at) VALUES ($1, $2, $3, $4, $5, NOW(), NOW()) RETURNING created_at, updated_at`
	err = r.db.QueryRowContext(context.Background(), query, routine.ID, userID, routine.Name, routine.TargetDurationSec, itemsJSON).Scan(&routine.CreatedAt, &routine.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return routine, nil
}
