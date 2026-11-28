package repository_test

import (
	"database/sql"
	"errors"
	"os"
	"sync"
	"testing"

	"github.com/google/uuid"
	"github.com/hiroki-jandararin/apps/backend/domain"
	"github.com/hiroki-jandararin/apps/backend/repository"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// コミットされる実 DB を使うテスト用。作成したルーティンは、テスト後に削除する（共有は CASCADE で消える）
func setupShareDB(t *testing.T, routineIDs ...string) *sql.DB {
	t.Helper()
	godotenv.Load("../.env")

	db, err := sql.Open("postgres", os.Getenv("DATABASE_URL"))
	require.NoError(t, err)

	t.Cleanup(func() {
		for _, id := range routineIDs {
			db.Exec(`DELETE FROM routines WHERE id = $1`, id)
		}
		db.Close()
	})

	for _, id := range routineIDs {
		_, err := db.Exec(
			`INSERT INTO routines (id, user_id, name, target_duration_sec, items) VALUES ($1, $2, '朝トレ', 600, '[]')`,
			id, shareTestUserID,
		)
		require.NoError(t, err)
	}
	return db
}

func TestRoutineShare_CreateOrGetActive_繰り返しても同じトークンを返す(t *testing.T) {
	db := setupShareDB(t, "share-repo-1")
	repo := repository.NewPostgresRoutineShareRepository(db)

	first, err := repo.CreateOrGetActive("share-repo-1", "token-a")
	require.NoError(t, err)
	assert.Equal(t, "token-a", first.Token)
	assert.Equal(t, "share-repo-1", first.RoutineID)
	assert.False(t, first.CreatedAt.IsZero())
	assert.Nil(t, first.RevokedAt)

	second, err := repo.CreateOrGetActive("share-repo-1", "token-b")
	require.NoError(t, err)
	assert.Equal(t, "token-a", second.Token, "有効な共有があれば、新しいトークンは使われない")
}

func TestRoutineShare_FindActive(t *testing.T) {
	db := setupShareDB(t, "share-repo-1")
	repo := repository.NewPostgresRoutineShareRepository(db)

	none, err := repo.FindActive("share-repo-1")
	require.NoError(t, err)
	assert.Nil(t, none, "共有がなければ nil")

	_, err = repo.CreateOrGetActive("share-repo-1", "token-a")
	require.NoError(t, err)

	found, err := repo.FindActive("share-repo-1")
	require.NoError(t, err)
	require.NotNil(t, found)
	assert.Equal(t, "token-a", found.Token)
}

func TestRoutineShare_Revoke_無効化でき繰り返しても成功する(t *testing.T) {
	db := setupShareDB(t, "share-repo-1")
	repo := repository.NewPostgresRoutineShareRepository(db)

	assert.NoError(t, repo.Revoke("share-repo-1"), "共有がなくても成功する")

	_, err := repo.CreateOrGetActive("share-repo-1", "token-a")
	require.NoError(t, err)

	require.NoError(t, repo.Revoke("share-repo-1"))
	active, err := repo.FindActive("share-repo-1")
	require.NoError(t, err)
	assert.Nil(t, active)

	assert.NoError(t, repo.Revoke("share-repo-1"), "すでに無効でも成功する")
}

func TestRoutineShare_無効化したあとの発行は別のトークンになる(t *testing.T) {
	db := setupShareDB(t, "share-repo-1")
	repo := repository.NewPostgresRoutineShareRepository(db)

	_, err := repo.CreateOrGetActive("share-repo-1", "token-a")
	require.NoError(t, err)
	require.NoError(t, repo.Revoke("share-repo-1"))

	reissued, err := repo.CreateOrGetActive("share-repo-1", "token-b")
	require.NoError(t, err)
	assert.Equal(t, "token-b", reissued.Token)
}

func TestRoutineShare_CreateOrGetActive_存在しないルーティンはエラー(t *testing.T) {
	db := setupShareDB(t)
	repo := repository.NewPostgresRoutineShareRepository(db)

	_, err := repo.CreateOrGetActive("no-such-routine", "token-a")

	assert.Error(t, err)
}

var _ domain.RoutineShareRepository = repository.NewPostgresRoutineShareRepository(nil)

func TestRoutineShare_FindSharedRoutine_有効なトークンで現在の内容を返す(t *testing.T) {
	db := setupShareDB(t, "share-repo-1")
	_, err := db.Exec(`UPDATE routines SET name = '夜トレ', target_duration_sec = 900,
		items = '[{"id":"item-1","type":"workout","title":"スクワット","durationSec":30,"voiceText":"いち"},{"id":"item-2","type":"interval","title":"休憩","durationSec":10}]'
		WHERE id = 'share-repo-1'`)
	require.NoError(t, err)
	repo := repository.NewPostgresRoutineShareRepository(db)
	_, err = repo.CreateOrGetActive("share-repo-1", "token-a")
	require.NoError(t, err)

	shared, err := repo.FindSharedRoutine("token-a")

	require.NoError(t, err)
	assert.Equal(t, "夜トレ", shared.Name)
	assert.Equal(t, 900, shared.TargetDurationSec)
	require.Len(t, shared.Items, 2)
	assert.Equal(t, "workout", shared.Items[0].Type)
	assert.Equal(t, "スクワット", shared.Items[0].Title)
	assert.Equal(t, 30, shared.Items[0].DurationSec)
	require.NotNil(t, shared.Items[0].VoiceText)
	assert.Equal(t, "いち", *shared.Items[0].VoiceText)
	assert.Nil(t, shared.Items[1].VoiceText)
}

func TestRoutineShare_FindSharedRoutine_無効化されたトークンは見つからない(t *testing.T) {
	db := setupShareDB(t, "share-repo-1")
	repo := repository.NewPostgresRoutineShareRepository(db)
	_, err := repo.CreateOrGetActive("share-repo-1", "token-a")
	require.NoError(t, err)
	require.NoError(t, repo.Revoke("share-repo-1"))

	_, err = repo.FindSharedRoutine("token-a")

	assert.ErrorIs(t, err, domain.ErrShareNotFound)
}

func TestRoutineShare_FindSharedRoutine_存在しないトークンは見つからない(t *testing.T) {
	db := setupShareDB(t)
	repo := repository.NewPostgresRoutineShareRepository(db)

	_, err := repo.FindSharedRoutine("no-such-token")

	assert.ErrorIs(t, err, domain.ErrShareNotFound)
}

func TestRoutineShare_FindSharedRoutine_削除されたルーティンのトークンは見つからない(t *testing.T) {
	db := setupShareDB(t, "share-repo-1")
	repo := repository.NewPostgresRoutineShareRepository(db)
	_, err := repo.CreateOrGetActive("share-repo-1", "token-a")
	require.NoError(t, err)
	_, err = db.Exec(`DELETE FROM routines WHERE id = 'share-repo-1'`)
	require.NoError(t, err)

	_, err = repo.FindSharedRoutine("token-a")

	assert.ErrorIs(t, err, domain.ErrShareNotFound)
}

const importerUserID = "22222222-2222-2222-2222-222222222222"

func setupImporter(t *testing.T, db *sql.DB, existingRoutines int) {
	t.Helper()
	cleanup := func() { db.Exec(`DELETE FROM routines WHERE user_id = $1`, importerUserID) }
	cleanup()
	t.Cleanup(cleanup)
	for i := range existingRoutines {
		_, err := db.Exec(
			`INSERT INTO routines (id, user_id, name, target_duration_sec, items) VALUES ($1, $2, '既存', 60, '[]')`,
			"importer-existing-"+string(rune('a'+i)), importerUserID,
		)
		require.NoError(t, err)
	}
}

func countRoutines(t *testing.T, db *sql.DB, userID string) int {
	t.Helper()
	var n int
	require.NoError(t, db.QueryRow(`SELECT COUNT(*) FROM routines WHERE user_id = $1`, userID).Scan(&n))
	return n
}

func seedSharedRoutine(t *testing.T, db *sql.DB, repo domain.RoutineShareRepository) {
	t.Helper()
	_, err := db.Exec(`UPDATE routines SET items = '[{"id":"item-1","type":"workout","title":"スクワット","durationSec":30}]' WHERE id = 'share-repo-1'`)
	require.NoError(t, err)
	_, err = repo.CreateOrGetActive("share-repo-1", "token-a")
	require.NoError(t, err)
}

func buildImported(src *domain.SharedRoutine) *domain.Routine {
	n := 0
	return domain.NewImportedRoutine(src, func() string {
		n++
		return "imported-" + string(rune('0'+n)) + "-" + uuid.NewString()
	})
}

func TestRoutineShare_ImportByToken_取り込む人の所有で独立したルーティンを作る(t *testing.T) {
	db := setupShareDB(t, "share-repo-1")
	setupImporter(t, db, 0)
	repo := repository.NewPostgresRoutineShareRepository(db)
	seedSharedRoutine(t, db, repo)

	imported, err := repo.ImportByToken(importerUserID, "token-a", domain.MaxRoutinesPerUser, buildImported)

	require.NoError(t, err)
	assert.NotEqual(t, "share-repo-1", imported.ID)
	assert.Equal(t, "朝トレ", imported.Name)
	assert.Equal(t, 1, countRoutines(t, db, importerUserID))

	var owner string
	require.NoError(t, db.QueryRow(`SELECT user_id FROM routines WHERE id = $1`, imported.ID).Scan(&owner))
	assert.Equal(t, importerUserID, owner)
	assert.Equal(t, 1, countRoutines(t, db, shareTestUserID), "共有元は変わらない")
}

func TestRoutineShare_ImportByToken_上限に達していると拒否する(t *testing.T) {
	db := setupShareDB(t, "share-repo-1")
	setupImporter(t, db, domain.MaxRoutinesPerUser)
	repo := repository.NewPostgresRoutineShareRepository(db)
	seedSharedRoutine(t, db, repo)

	_, err := repo.ImportByToken(importerUserID, "token-a", domain.MaxRoutinesPerUser, buildImported)

	assert.ErrorIs(t, err, domain.ErrRoutineLimitReached)
	assert.Equal(t, domain.MaxRoutinesPerUser, countRoutines(t, db, importerUserID))
}

func TestRoutineShare_ImportByToken_無効なトークンは見つからない(t *testing.T) {
	db := setupShareDB(t, "share-repo-1")
	setupImporter(t, db, 0)
	repo := repository.NewPostgresRoutineShareRepository(db)
	seedSharedRoutine(t, db, repo)
	require.NoError(t, repo.Revoke("share-repo-1"))

	_, err := repo.ImportByToken(importerUserID, "token-a", domain.MaxRoutinesPerUser, buildImported)

	assert.ErrorIs(t, err, domain.ErrShareNotFound)
	assert.Equal(t, 0, countRoutines(t, db, importerUserID))
}

func TestRoutineShare_ImportByToken_検証に失敗したら何も作らない(t *testing.T) {
	db := setupShareDB(t, "share-repo-1")
	setupImporter(t, db, 0)
	repo := repository.NewPostgresRoutineShareRepository(db)
	seedSharedRoutine(t, db, repo)

	invalid := func(src *domain.SharedRoutine) *domain.Routine {
		r := buildImported(src)
		r.Name = ""
		return r
	}
	_, err := repo.ImportByToken(importerUserID, "token-a", domain.MaxRoutinesPerUser, invalid)

	assert.Error(t, err)
	assert.Equal(t, 0, countRoutines(t, db, importerUserID))
}

func TestRoutineShare_ImportByToken_挿入に失敗したら何も作らない(t *testing.T) {
	db := setupShareDB(t, "share-repo-1")
	setupImporter(t, db, 0)
	repo := repository.NewPostgresRoutineShareRepository(db)
	seedSharedRoutine(t, db, repo)

	// 既存の ID と衝突させて、INSERT を失敗させる
	conflicting := func(src *domain.SharedRoutine) *domain.Routine {
		r := buildImported(src)
		r.ID = "share-repo-1"
		return r
	}
	_, err := repo.ImportByToken(importerUserID, "token-a", domain.MaxRoutinesPerUser, conflicting)

	assert.Error(t, err)
	assert.Equal(t, 0, countRoutines(t, db, importerUserID))
}

func TestRoutineShare_ImportByToken_並列に取り込んでも上限を超えない(t *testing.T) {
	db := setupShareDB(t, "share-repo-1")
	setupImporter(t, db, domain.MaxRoutinesPerUser-1)
	repo := repository.NewPostgresRoutineShareRepository(db)
	seedSharedRoutine(t, db, repo)

	const workers = 5
	errs := make(chan error, workers)
	var wg sync.WaitGroup
	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := repo.ImportByToken(importerUserID, "token-a", domain.MaxRoutinesPerUser, buildImported)
			errs <- err
		}()
	}
	wg.Wait()
	close(errs)

	succeeded, limited := 0, 0
	for err := range errs {
		switch {
		case err == nil:
			succeeded++
		case errors.Is(err, domain.ErrRoutineLimitReached):
			limited++
		default:
			t.Errorf("想定外のエラー: %v", err)
		}
	}
	assert.Equal(t, 1, succeeded)
	assert.Equal(t, workers-1, limited)
	assert.Equal(t, domain.MaxRoutinesPerUser, countRoutines(t, db, importerUserID))
}
