import { useRef, type ClipboardEvent, type KeyboardEvent, type MouseEvent } from 'react'

// Поле даты и времени по маске «дд.мм.гггг чч:мм:сс» в местном времени, в режиме замены:
// цифра пишется поверх позиции под курсором, остальная дата не сдвигается.
// Значение — строка маски, незаполненные позиции — «_»; пустая строка — поле не заполнено.

const EMPTY = '__.__.____ __:__:__'
const LENGTH = EMPTY.length

// Части даты [начало, конец): день, месяц, год, часы, минуты, секунды. Двойной клик выделяет одну из них.
const SEGMENTS: [number, number][] = [
  [0, 2],
  [3, 5],
  [6, 10],
  [11, 13],
  [14, 16],
  [17, 19],
]

// Позиция под цифру, а не под разделитель.
const isSlot = (i: number) => i >= 0 && i < LENGTH && EMPTY[i] === '_'

// Первая позиция под цифру начиная с pos; -1 — таких нет.
function nextSlot(pos: number): number {
  for (let i = pos; i < LENGTH; i++) if (isSlot(i)) return i
  return -1
}

// Последняя позиция под цифру перед pos; -1 — таких нет.
function prevSlot(pos: number): number {
  for (let i = pos - 1; i >= 0; i--) if (isSlot(i)) return i
  return -1
}

const put = (mask: string, i: number, ch: string) => mask.slice(0, i) + ch + mask.slice(i + 1)

// Стирает цифры в позициях [from, to).
function clear(mask: string, from: number, to: number): string {
  let res = mask
  for (let i = from; i < to; i++) if (isSlot(i)) res = put(res, i, '_')
  return res
}

// Пишет цифры подряд начиная с позиции pos, перескакивая разделители.
// Возвращает новую маску и позицию курсора: перед следующей цифрой.
function write(mask: string, pos: number, digits: string): [string, number] {
  let res = mask
  let caret = pos
  for (const d of digits) {
    const i = nextSlot(caret)
    if (i < 0) break
    res = put(res, i, d)
    caret = i + 1
  }
  const next = nextSlot(caret)
  return [res, next < 0 ? LENGTH : next]
}

// Маска без единой цифры — пустое поле.
const normalize = (mask: string) => (/\d/.test(mask) ? mask : '')

// Дата в формате поля: «дд.мм.гггг чч:мм:сс», местное время.
export function formatDateTime(date: Date): string {
  const p = (n: number, len = 2) => String(n).padStart(len, '0')
  return (
    `${p(date.getDate())}.${p(date.getMonth() + 1)}.${p(date.getFullYear(), 4)} ` +
    `${p(date.getHours())}:${p(date.getMinutes())}:${p(date.getSeconds())}`
  )
}

// Разбирает значение поля. Пустое поле — null (границы нет), незаполненная или несуществующая дата — undefined.
export function parseDateTime(value: string): Date | null | undefined {
  if (value === '') return null
  if (value.includes('_')) return undefined

  const digits = value.replace(/\D/g, '')
  const num = (from: number, len: number) => Number(digits.slice(from, from + len))
  const [d, mo, y, h, mi, s] = [num(0, 2), num(2, 2), num(4, 4), num(8, 2), num(10, 2), num(12, 2)]
  const date = new Date(y, mo - 1, d, h, mi, s)
  // Date переносит лишнее в следующий разряд (31.02 -> 03.03), поэтому компоненты сверяются.
  const valid =
    date.getFullYear() === y &&
    date.getMonth() === mo - 1 &&
    date.getDate() === d &&
    date.getHours() === h &&
    date.getMinutes() === mi &&
    date.getSeconds() === s
  return valid ? date : undefined
}

interface DateTimeInputProps {
  value: string
  onChange: (value: string) => void
  invalid?: boolean
}

export function DateTimeInput({ value, onChange, invalid }: DateTimeInputProps) {
  const ref = useRef<HTMLInputElement>(null)
  // Куда пришёлся первый клик: по нему двойной клик выбирает часть даты.
  // Сам браузер на двойной клик выделяет всю дату целиком.
  const clickPos = useRef(0)

  // Записывает новую маску и ставит курсор, когда React обновит поле.
  const commit = (mask: string, caret: number) => {
    onChange(normalize(mask))
    requestAnimationFrame(() => ref.current?.setSelectionRange(caret, caret))
  }

  const selection = (input: HTMLInputElement): [number, number] => {
    const start = input.selectionStart ?? 0
    return [start, input.selectionEnd ?? start]
  }

  const onKeyDown = (e: KeyboardEvent<HTMLInputElement>) => {
    if (e.ctrlKey || e.metaKey || e.altKey) return
    const [start, end] = selection(e.currentTarget)
    const mask = value || EMPTY

    if (/^\d$/.test(e.key)) {
      e.preventDefault()
      commit(...write(clear(mask, start, end), start, e.key))
    } else if (e.key === 'Backspace' || e.key === 'Delete') {
      e.preventDefault()
      if (start !== end) {
        commit(clear(mask, start, end), start)
        return
      }
      // Стирается одна цифра: перед курсором (Backspace) или после него (Delete).
      const i = e.key === 'Backspace' ? prevSlot(start) : nextSlot(start)
      if (i >= 0) commit(put(mask, i, '_'), e.key === 'Backspace' ? i : i + 1)
    } else if (e.key.length === 1) {
      // Остальные символы не вводятся: разделители стоят в маске.
      e.preventDefault()
    }
  }

  // Полная дата вставляется целиком, несколько цифр — поверх позиций начиная с курсора.
  const onPaste = (e: ClipboardEvent<HTMLInputElement>) => {
    e.preventDefault()
    const digits = e.clipboardData.getData('text').replace(/\D/g, '')
    if (digits === '') return
    const [start, end] = selection(e.currentTarget)
    if (digits.length >= 14) commit(...write(EMPTY, 0, digits.slice(0, 14)))
    else commit(...write(clear(value || EMPTY, start, end), start, digits))
  }

  // Вырезанные цифры стираются, а не сдвигают остальные.
  const onCut = (e: ClipboardEvent<HTMLInputElement>) => {
    const [start, end] = selection(e.currentTarget)
    if (start === end) return
    e.preventDefault()
    e.clipboardData.setData('text/plain', value.slice(start, end))
    commit(clear(value || EMPTY, start, end), start)
  }

  const onMouseUp = (e: MouseEvent<HTMLInputElement>) => {
    if (e.detail === 1) clickPos.current = e.currentTarget.selectionStart ?? 0
  }

  const onDoubleClick = () => {
    const seg = SEGMENTS.find(([from, to]) => clickPos.current >= from && clickPos.current <= to)
    if (seg) ref.current?.setSelectionRange(seg[0], seg[1])
  }

  return (
    <input
      ref={ref}
      className={`input input--datetime${invalid ? ' input--invalid' : ''}`}
      inputMode="numeric"
      placeholder="дд.мм.гггг чч:мм:сс"
      value={value}
      onKeyDown={onKeyDown}
      onPaste={onPaste}
      onCut={onCut}
      onMouseUp={onMouseUp}
      onDoubleClick={onDoubleClick}
      // Ввод в обход клавиатуры (экранная клавиатура, автозаполнение): цифры раскладываются по маске заново.
      onChange={(e) => onChange(normalize(write(EMPTY, 0, e.target.value.replace(/\D/g, '').slice(0, 14))[0]))}
    />
  )
}
