package repository_test

import (
	"database/sql"
	"testing"

	"github.com/lib/pq"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const shareTestUserID = "97649158-71e1-4fdd-b749-963937ac57fe"

func seedShareRoutine(t *testing.T, tx *sql.Tx, id string) {
	t.Helper()
	_, err := tx.Exec(
		`INSERT INTO routines (id, user_id, name, target_duration_sec, items) VALUES ($1, $2, '朝トレ', 600, '[]')`,
		id, shareTestUserID,
	)
	require.NoError(t, err)
}

func TestRoutineSharesSchema(t *testing.T) {
	t.Run("ルーティンごとに、トークン・作成日時・無効化日時を持つ共有を保存できる", func(t *testing.T) {
		tx := setupDB(t)
		seedShareRoutine(t, tx, "share-test-routine")

		_, err := tx.Exec(`INSERT INTO routine_shares (token, routine_id) VALUES ('token-1', 'share-test-routine')`)
		require.NoError(t, err)

		var createdAtSet bool
		var revokedAt sql.NullTime
		err = tx.QueryRow(`SELECT created_at IS NOT NULL, revoked_at FROM routine_shares WHERE token = 'token-1'`).
			Scan(&createdAtSet, &revokedAt)
		require.NoError(t, err)
		assert.True(t, createdAtSet)
		assert.False(t, revokedAt.Valid)
	})

	t.Run("同じルーティンに有効な共有を2件入れようとすると拒否される", func(t *testing.T) {
		tx := setupDB(t)
		seedShareRoutine(t, tx, "share-test-routine")

		_, err := tx.Exec(`INSERT INTO routine_shares (token, routine_id) VALUES ('token-1', 'share-test-routine')`)
		require.NoError(t, err)

		_, err = tx.Exec(`INSERT INTO routine_shares (token, routine_id) VALUES ('token-2', 'share-test-routine')`)
		var pqErr *pq.Error
		require.ErrorAs(t, err, &pqErr)
		assert.Equal(t, pq.ErrorCode("23505"), pqErr.Code) // unique_violation
	})

	t.Run("無効化済みの共有があっても、新しく有効な共有を1件入れられる", func(t *testing.T) {
		tx := setupDB(t)
		seedShareRoutine(t, tx, "share-test-routine")

		_, err := tx.Exec(`INSERT INTO routine_shares (token, routine_id, revoked_at) VALUES ('token-1', 'share-test-routine', NOW())`)
		require.NoError(t, err)
		_, err = tx.Exec(`INSERT INTO routine_shares (token, routine_id) VALUES ('token-2', 'share-test-routine')`)
		assert.NoError(t, err)
	})

	t.Run("ルーティンを削除すると、そのルーティンの共有も消える", func(t *testing.T) {
		tx := setupDB(t)
		seedShareRoutine(t, tx, "share-test-routine")

		_, err := tx.Exec(`INSERT INTO routine_shares (token, routine_id) VALUES ('token-1', 'share-test-routine')`)
		require.NoError(t, err)

		_, err = tx.Exec(`DELETE FROM routines WHERE id = 'share-test-routine'`)
		require.NoError(t, err)

		var count int
		err = tx.QueryRow(`SELECT COUNT(*) FROM routine_shares WHERE token = 'token-1'`).Scan(&count)
		require.NoError(t, err)
		assert.Equal(t, 0, count)
	})

	t.Run("存在しないルーティンの共有は保存できない", func(t *testing.T) {
		tx := setupDB(t)

		_, err := tx.Exec(`INSERT INTO routine_shares (token, routine_id) VALUES ('token-1', 'no-such-routine')`)
		var pqErr *pq.Error
		require.ErrorAs(t, err, &pqErr)
		assert.Equal(t, pq.ErrorCode("23503"), pqErr.Code) // foreign_key_violation
	})
}
