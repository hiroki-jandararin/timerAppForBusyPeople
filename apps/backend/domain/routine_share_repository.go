package domain

type RoutineShareRepository interface {
	// 有効な共有があれば返す。なければ nil, nil
	FindActive(routineID string) (*RoutineShare, error)
	// 有効な共有がなければ token で作成し、あれば既存を返す（冪等）
	CreateOrGetActive(routineID, token string) (*RoutineShare, error)
	// 有効な共有を無効化する。なければ何もしない（冪等）
	Revoke(routineID string) error
	// 有効なトークンの共有内容を返す。無効・不存在・削除済みは ErrShareNotFound
	FindSharedRoutine(token string) (*SharedRoutine, error)
	// 取り込み。同一トランザクションで、ユーザー単位のロック → 件数確認 → INSERT。失敗時は何も作らない
	// 上限超過は ErrRoutineLimitReached、無効・不存在は ErrShareNotFound
	ImportByToken(userID, token string, limit int, build func(*SharedRoutine) *Routine) (*Routine, error)
}
