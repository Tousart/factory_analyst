package log_event

import (
	"encoding/base64"
	"encoding/json"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/tousart/factory_analyst/internal/models"
)

// cursor - позиция последнего отданного события, как она лежит в курсоре: JSON в base64url без паддинга.
type cursor struct {
	// T - created_at в микросекундах: с такой точностью время хранится в timestamptz.
	T  int64 `json:"t"`
	ID int64 `json:"id"`
}

// encodeCursor кодирует позицию события в строку курсора.
func encodeCursor(c models.LogEventCursor) string {
	// Маршалинг структуры из двух int64 не возвращает ошибку.
	b, _ := json.Marshal(cursor{T: c.CreatedAt.UnixMicro(), ID: c.ID})
	return base64.RawURLEncoding.EncodeToString(b)
}

// decodeCursor раскодирует строку курсора. Некорректный курсор - ошибка InvalidArgument.
func decodeCursor(s string) (models.LogEventCursor, error) {
	b, err := base64.RawURLEncoding.DecodeString(s)
	if err != nil {
		return models.LogEventCursor{}, status.Error(codes.InvalidArgument, "invalid cursor")
	}

	var c cursor
	if err := json.Unmarshal(b, &c); err != nil || c.ID <= 0 {
		return models.LogEventCursor{}, status.Error(codes.InvalidArgument, "invalid cursor")
	}

	return models.LogEventCursor{CreatedAt: time.UnixMicro(c.T).UTC(), ID: c.ID}, nil
}
