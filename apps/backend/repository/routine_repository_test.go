package repository_test

import (
	"database/sql"
	"os"
	"testing"
	"time"

	"github.com/hiroki-jandararin/apps/backend/domain"
	"github.com/hiroki-jandararin/apps/backend/repository"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupDB(t *testing.T) *sql.Tx {
	t.Helper()
	godotenv.Load("../.env")

	db, err := sql.Open("postgres", os.Getenv("DATABASE_URL"))
	require.NoError(t, err)

	tx, err := db.Begin()
	require.NoError(t, err)

	t.Cleanup(func() {
		tx.Rollback()
		db.Close() // 接続を解放しないと、DB の接続数の上限に達する
	})
	return tx
}

func TestFindAll(t *testing.T) {
	tests := []struct {
		name     string
		seed     func(t *testing.T, tx *sql.Tx)
		expected []domain.Routine
	}{
		{
			name:     "データが0件のとき空配列を返す",
			seed:     func(t *testing.T, tx *sql.Tx) {},
			expected: []domain.Routine{},
		},
		{
			name: "データが1件のとき1件返す",
			seed: func(t *testing.T, tx *sql.Tx) {
				_, err := tx.Exec(`INSERT INTO routines (id, user_id, name, target_duration_sec, items, created_at, updated_at) VALUES ('1', '97649158-71e1-4fdd-b749-963937ac57fe', '朝トレ', 600, '[]', '2024-01-01 00:00:00+00', '2024-01-01 12:00:00+00')`)
				require.NoError(t, err)
			},
			expected: []domain.Routine{
				{ID: "1", Name: "朝トレ", Items: []domain.RoutineItem{}},
			},
		},
		{
			name: "データが複数件のとき全件返す",
			seed: func(t *testing.T, tx *sql.Tx) {
				_, err := tx.Exec(`INSERT INTO routines (id, user_id, name, target_duration_sec, items, created_at, updated_at) VALUES ('1', '97649158-71e1-4fdd-b749-963937ac57fe', '朝トレ', 600, '[]', '2024-01-01 00:00:00+00', '2024-01-01 12:00:00+00')`)
				require.NoError(t, err)
				_, err = tx.Exec(`INSERT INTO routines (id, user_id, name, target_duration_sec, items, created_at, updated_at) VALUES ('2', '97649158-71e1-4fdd-b749-963937ac57fe', '夜トレ', 600, '[]', '2024-01-02 00:00:00+00', '2024-01-02 12:00:00+00')`)
				require.NoError(t, err)
			},
			expected: []domain.Routine{
				{ID: "1", Name: "朝トレ", Items: []domain.RoutineItem{}},
				{ID: "2", Name: "夜トレ", Items: []domain.RoutineItem{}},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tx := setupDB(t)
			tt.seed(t, tx)

			repo := repository.NewPostgresRoutineRepository(tx)
			routines, err := repo.FindAll("97649158-71e1-4fdd-b749-963937ac57fe")

			assert.NoError(t, err)
			assert.Len(t, routines, len(tt.expected))
		})
	}
}

func TestFindAll_DBError(t *testing.T) {
	godotenv.Load("../.env")

	db, err := sql.Open("postgres", os.Getenv("DATABASE_URL"))
	require.NoError(t, err)
	db.Close() // 接続を閉じてエラーを再現

	repo := repository.NewPostgresRoutineRepository(db)
	_, err = repo.FindAll("97649158-71e1-4fdd-b749-963937ac57fe")

	assert.Error(t, err)
}

func TestFindByID(t *testing.T) {
	tests := []struct {
		name     string
		seed     func(t *testing.T, tx *sql.Tx)
		expected *domain.Routine
	}{
		{
			name:     "データがないときnilを返す",
			seed:     func(t *testing.T, tx *sql.Tx) {},
			expected: nil,
		},
		{
			name: "データがあるときそのデータを返す",
			seed: func(t *testing.T, tx *sql.Tx) {
				_, err := tx.Exec(`INSERT INTO routines (id, user_id, name, target_duration_sec, items, created_at, updated_at) VALUES ('1', '97649158-71e1-4fdd-b749-963937ac57fe', '朝トレ', 600, '[]', '2024-01-01 00:00:00+00', '2024-01-01 12:00:00+00')`)
				require.NoError(t, err)
			},
			expected: &domain.Routine{ID: "1", Name: "朝トレ", TargetDurationSec: intPtr(600), Items: []domain.RoutineItem{}, CreatedAt: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC), UpdatedAt: time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC)},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tx := setupDB(t)
			tt.seed(t, tx)

			repo := repository.NewPostgresRoutineRepository(tx)
			routine, err := repo.FindByID("97649158-71e1-4fdd-b749-963937ac57fe", "1")

			assert.NoError(t, err)
			assert.Equal(t, tt.expected, routine)
		})
	}
}

func TestFindByID_DBError(t *testing.T) {
	godotenv.Load("../.env")

	db, err := sql.Open("postgres", os.Getenv("DATABASE_URL"))
	require.NoError(t, err)
	db.Close() // 接続を閉じてエラーを再現

	repo := repository.NewPostgresRoutineRepository(db)
	_, err = repo.FindByID("97649158-71e1-4fdd-b749-963937ac57fe", "1")

	assert.Error(t, err)
}

func TestUpdate(t *testing.T) {
	tx := setupDB(t)
	_, err := tx.Exec(`INSERT INTO routines (id, user_id, name, target_duration_sec, items, created_at, updated_at) VALUES ('1', '97649158-71e1-4fdd-b749-963937ac57fe', '朝トレ', 600, '[]', '2024-01-01 00:00:00+00', '2024-01-01 12:00:00+00')`)
	require.NoError(t, err)

	repo := repository.NewPostgresRoutineRepository(tx)
	updated, err := repo.Update("97649158-71e1-4fdd-b749-963937ac57fe", &domain.Routine{ID: "1", Name: "夜トレ", TargetDurationSec: intPtr(600), Items: []domain.RoutineItem{}})

	assert.NoError(t, err)
	assert.Equal(t, "1", updated.ID)
	assert.Equal(t, "夜トレ", updated.Name)
	assert.False(t, updated.UpdatedAt.IsZero())
}

func TestUpdate_CreatesIfNotExists(t *testing.T) {
	tx := setupDB(t)
	// DBにルーティンが存在しない状態でUpdateを呼ぶ

	repo := repository.NewPostgresRoutineRepository(tx)
	created, err := repo.Update("97649158-71e1-4fdd-b749-963937ac57fe", &domain.Routine{ID: "new-1", Name: "新規トレ", TargetDurationSec: intPtr(600), Items: []domain.RoutineItem{}})

	assert.NoError(t, err)
	assert.Equal(t, "new-1", created.ID)
	assert.Equal(t, "新規トレ", created.Name)
	assert.False(t, created.CreatedAt.IsZero())
}

func TestDelete(t *testing.T) {
	tx := setupDB(t)
	_, err := tx.Exec(`INSERT INTO routines (id, user_id, name, target_duration_sec, items, created_at, updated_at) VALUES ('1', '97649158-71e1-4fdd-b749-963937ac57fe', '朝トレ', 600, '[]', '2024-01-01 00:00:00+00', '2024-01-01 12:00:00+00')`)
	require.NoError(t, err)

	repo := repository.NewPostgresRoutineRepository(tx)
	err = repo.Delete("97649158-71e1-4fdd-b749-963937ac57fe", "1")

	assert.NoError(t, err)

	// 削除後は取得できないことを確認
	routine, err := repo.FindByID("97649158-71e1-4fdd-b749-963937ac57fe", "1")
	assert.NoError(t, err)
	assert.Nil(t, routine)
}

func TestDelete_DBError(t *testing.T) {
	godotenv.Load("../.env")

	db, err := sql.Open("postgres", os.Getenv("DATABASE_URL"))
	require.NoError(t, err)
	db.Close()

	repo := repository.NewPostgresRoutineRepository(db)
	err = repo.Delete("97649158-71e1-4fdd-b749-963937ac57fe", "1")

	assert.Error(t, err)
}

func TestUpdate_DBError(t *testing.T) {
	godotenv.Load("../.env")

	db, err := sql.Open("postgres", os.Getenv("DATABASE_URL"))
	require.NoError(t, err)
	db.Close()

	repo := repository.NewPostgresRoutineRepository(db)
	_, err = repo.Update("97649158-71e1-4fdd-b749-963937ac57fe", &domain.Routine{ID: "1", Name: "夜トレ", TargetDurationSec: intPtr(600), Items: []domain.RoutineItem{}})

	assert.Error(t, err)
}

func intPtr(v int) *int { return &v }

const otherUserID = "11111111-1111-1111-1111-111111111111"

func seedOwnedRoutine(t *testing.T, tx *sql.Tx) {
	t.Helper()
	_, err := tx.Exec(`INSERT INTO routines (id, user_id, name, target_duration_sec, items, created_at, updated_at) VALUES ('1', '97649158-71e1-4fdd-b749-963937ac57fe', '朝トレ', 600, '[]', '2024-01-01 00:00:00+00', '2024-01-01 12:00:00+00')`)
	require.NoError(t, err)
}

func TestFindByID_他人のルーティンはnilを返す(t *testing.T) {
	tx := setupDB(t)
	seedOwnedRoutine(t, tx)

	repo := repository.NewPostgresRoutineRepository(tx)
	routine, err := repo.FindByID(otherUserID, "1")

	assert.NoError(t, err)
	assert.Nil(t, routine)
}

func TestDelete_他人のルーティンは削除されずErrRoutineNotFoundを返す(t *testing.T) {
	tx := setupDB(t)
	seedOwnedRoutine(t, tx)

	repo := repository.NewPostgresRoutineRepository(tx)
	err := repo.Delete(otherUserID, "1")

	assert.ErrorIs(t, err, domain.ErrRoutineNotFound)
	routine, err := repo.FindByID("97649158-71e1-4fdd-b749-963937ac57fe", "1")
	assert.NoError(t, err)
	assert.NotNil(t, routine, "所有者のルーティンが残っていること")
}

func TestDelete_存在しないルーティンはErrRoutineNotFoundを返す(t *testing.T) {
	tx := setupDB(t)

	repo := repository.NewPostgresRoutineRepository(tx)
	err := repo.Delete("97649158-71e1-4fdd-b749-963937ac57fe", "no-such-routine")

	assert.ErrorIs(t, err, domain.ErrRoutineNotFound)
}

func TestUpdate_他人のルーティンIDは更新も作成もせずErrRoutineNotFoundを返す(t *testing.T) {
	tx := setupDB(t)
	seedOwnedRoutine(t, tx)

	repo := repository.NewPostgresRoutineRepository(tx)
	_, err := repo.Update(otherUserID, &domain.Routine{ID: "1", Name: "乗っ取り", TargetDurationSec: intPtr(900), Items: []domain.RoutineItem{}})

	assert.ErrorIs(t, err, domain.ErrRoutineNotFound)

	routine, err := repo.FindByID("97649158-71e1-4fdd-b749-963937ac57fe", "1")
	require.NoError(t, err)
	require.NotNil(t, routine)
	assert.Equal(t, "朝トレ", routine.Name, "元の内容が変わらないこと")
	assert.Equal(t, 600, *routine.TargetDurationSec)

	other, err := repo.FindByID(otherUserID, "1")
	assert.NoError(t, err)
	assert.Nil(t, other, "他人のユーザーに行が作られないこと")
}
