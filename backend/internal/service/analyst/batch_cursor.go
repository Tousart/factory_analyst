package analyst

import (
	"encoding/base64"
	"encoding/json"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// batchCursor - ID последней отданной партии, как он лежит в курсоре: JSON в base64url без паддинга.
type batchCursor struct {
	BatchID int64 `json:"batch_id"`
}

// encodeBatchCursor кодирует ID партии в строку курсора.
func encodeBatchCursor(batchID int64) string {
	// Маршалинг структуры из одного int64 не возвращает ошибку.
	b, _ := json.Marshal(batchCursor{BatchID: batchID})
	return base64.RawURLEncoding.EncodeToString(b)
}

// decodeBatchCursor раскодирует строку курсора. Некорректный курсор - ошибка InvalidArgument.
func decodeBatchCursor(s string) (int64, error) {
	b, err := base64.RawURLEncoding.DecodeString(s)
	if err != nil {
		return 0, status.Error(codes.InvalidArgument, "invalid cursor")
	}

	// Партии с ID 0 не бывает: ноль означает, что поля в курсоре нет.
	var c batchCursor
	if err := json.Unmarshal(b, &c); err != nil || c.BatchID == 0 {
		return 0, status.Error(codes.InvalidArgument, "invalid cursor")
	}

	return c.BatchID, nil
}
