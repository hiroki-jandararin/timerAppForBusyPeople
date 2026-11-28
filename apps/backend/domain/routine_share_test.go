package domain_test

import (
	"encoding/base64"
	"fmt"
	"testing"

	"github.com/hiroki-jandararin/apps/backend/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGenerateShareToken_十分な長さで毎回異なる(t *testing.T) {
	seen := map[string]bool{}
	for range 100 {
		token, err := domain.GenerateShareToken()
		require.NoError(t, err)

		raw, err := base64.RawURLEncoding.DecodeString(token)
		require.NoError(t, err, "base64url（パディングなし）であること")
		assert.Len(t, raw, 32, "256 ビットのランダム値であること")

		assert.False(t, seen[token], "トークンが重複しないこと")
		seen[token] = true
	}
}

func TestMaxRoutinesPerUser(t *testing.T) {
	assert.Equal(t, 3, domain.MaxRoutinesPerUser)
}

func sampleSharedRoutine() *domain.SharedRoutine {
	voice := "いち、に、さん"
	return &domain.SharedRoutine{
		Name:              "朝トレ",
		TargetDurationSec: 600,
		Items: []domain.SharedRoutineItem{
			{Type: "workout", Title: "スクワット", DurationSec: 30, VoiceText: &voice},
			{Type: "interval", Title: "休憩", DurationSec: 10},
		},
	}
}

func TestNewImportedRoutine_新しいIDを採番し内容を保つ(t *testing.T) {
	n := 0
	newID := func() string {
		n++
		return fmt.Sprintf("new-%d", n)
	}

	routine := domain.NewImportedRoutine(sampleSharedRoutine(), newID)

	assert.Equal(t, "new-1", routine.ID)
	assert.Equal(t, "朝トレ", routine.Name)
	require.NotNil(t, routine.TargetDurationSec)
	assert.Equal(t, 600, *routine.TargetDurationSec)
	require.Len(t, routine.Items, 2)
	assert.Equal(t, "new-2", routine.Items[0].Id)
	assert.Equal(t, "new-3", routine.Items[1].Id)
	assert.Equal(t, "workout", routine.Items[0].Type)
	assert.Equal(t, "スクワット", routine.Items[0].Title)
	assert.Equal(t, 30, routine.Items[0].DurationSec)
	require.NotNil(t, routine.Items[0].VoiceText)
	assert.Equal(t, "いち、に、さん", *routine.Items[0].VoiceText)
	assert.Nil(t, routine.Items[1].VoiceText)
}

func TestNewImportedRoutine_結果は既存の検証を通る(t *testing.T) {
	routine := domain.NewImportedRoutine(sampleSharedRoutine(), func() string { return "id" })

	assert.Empty(t, routine.Validate())
}

func TestNewImportedRoutine_共有元とメモリを共有しない(t *testing.T) {
	src := sampleSharedRoutine()

	routine := domain.NewImportedRoutine(src, func() string { return "id" })
	*routine.Items[0].VoiceText = "変更"
	*routine.TargetDurationSec = 1

	assert.Equal(t, "いち、に、さん", *src.Items[0].VoiceText)
	assert.Equal(t, 600, src.TargetDurationSec)
}
