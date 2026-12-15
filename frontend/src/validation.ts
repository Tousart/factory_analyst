// Идентификаторы (cell_id, batch_id, model_id) — положительные int64.
// В JSON они передаются строкой, поэтому проверяем строку, без перевода в number.
const ID_PATTERN = /^[1-9]\d{0,18}$/

export function isId(value: string): boolean {
  return ID_PATTERN.test(value) && BigInt(value) <= 9223372036854775807n
}

// Разбирает список ID через запятую, точку с запятой или пробел. null — в списке есть некорректный ID.
export function parseIds(input: string): string[] | null {
  const ids = input.split(/[\s,;]+/).filter(Boolean)
  return ids.every(isId) ? ids : null
}
