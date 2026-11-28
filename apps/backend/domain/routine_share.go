package domain

import (
	"crypto/rand"
	"encoding/base64"
	"errors"
	"time"
)

// 1 ユーザーが持てるルーティン数の上限（暫定）
const MaxRoutinesPerUser = 3

var (
	ErrRoutineNotFound     = errors.New("ルーティンが見つかりません")
	ErrShareNotFound       = errors.New("共有リンクが見つかりません")
	ErrRoutineLimitReached = errors.New("ルーティンの上限に達しています")
)

type RoutineShare struct {
	Token     string
	RoutineID string
	CreatedAt time.Time
	RevokedAt *time.Time
}

// 共有元の個人情報・ID を含まない、プレビュー用の内容
type SharedRoutine struct {
	Name              string
	TargetDurationSec int // routines.target_duration_sec は NOT NULL
	Items             []SharedRoutineItem
}

type SharedRoutineItem struct {
	Type        string // "workout" | "interval"
	Title       string
	DurationSec int
	VoiceText   *string
}

// crypto/rand の 32 バイト（256 ビット）を base64url（パディングなし）にする
func GenerateShareToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

// 共有内容から、ルーティン ID とアイテム ID をすべて新規採番した独立のルーティンを作る
func NewImportedRoutine(src *SharedRoutine, newID func() string) *Routine {
	target := src.TargetDurationSec
	routine := &Routine{
		ID:                newID(),
		Name:              src.Name,
		TargetDurationSec: &target,
		Items:             make([]RoutineItem, 0, len(src.Items)),
	}
	for _, item := range src.Items {
		var voiceText *string
		if item.VoiceText != nil {
			v := *item.VoiceText
			voiceText = &v
		}
		routine.Items = append(routine.Items, RoutineItem{
			Id:          newID(),
			Type:        item.Type,
			Title:       item.Title,
			DurationSec: item.DurationSec,
			VoiceText:   voiceText,
		})
	}
	return routine
}
