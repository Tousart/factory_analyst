package log_event

import (
	"log/slog"
)

// attributes собирает атрибуты записи в мапу для jsonb: группы - вложенные объекты,
// error - текст ошибки, time.Duration - строка ("1.5s").
func attributes(record slog.Record) map[string]any {
	m := make(map[string]any, record.NumAttrs())

	record.Attrs(func(a slog.Attr) bool {
		addAttr(m, a)
		return true
	})

	return m
}

func addAttr(m map[string]any, a slog.Attr) {
	a.Value = a.Value.Resolve()
	if a.Equal(slog.Attr{}) {
		return
	}

	if a.Value.Kind() == slog.KindGroup {
		attrs := a.Value.Group()
		if len(attrs) == 0 {
			return
		}
		// Группа без ключа раскрывается на текущий уровень, как в стандартных обработчиках slog.
		if a.Key != "" {
			sub, ok := m[a.Key].(map[string]any)
			if !ok {
				sub = make(map[string]any, len(attrs))
				m[a.Key] = sub
			}
			m = sub
		}
		for _, ga := range attrs {
			addAttr(m, ga)
		}
		return
	}

	m[a.Key] = jsonValue(a.Value)
}

// jsonValue приводит значение атрибута к виду, который осмысленно сериализуется в JSON.
func jsonValue(v slog.Value) any {
	switch v.Kind() {
	case slog.KindDuration:
		return v.Duration().String()
	case slog.KindAny:
		// error сериализуется в JSON как {}, поэтому сохраняем текст ошибки.
		if err, ok := v.Any().(error); ok {
			return err.Error()
		}
		return v.Any()
	default:
		return v.Any()
	}
}
