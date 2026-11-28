// fork: 额度审批日历的日期工具（浏览器本地时区）

/** YYYY-MM-DD */
export function toDateKey(d: Date): string {
  const y = d.getFullYear()
  const m = String(d.getMonth() + 1).padStart(2, '0')
  const day = String(d.getDate()).padStart(2, '0')
  return `${y}-${m}-${day}`
}

/** 日历网格范围（周一开头）：从当月 1 日所在周的周一，到月末所在周的周日。 */
export function calendarGridRange(month: Date): { start: Date; end: Date } {
  const first = new Date(month.getFullYear(), month.getMonth(), 1)
  const last = new Date(month.getFullYear(), month.getMonth() + 1, 0)
  const lead = (first.getDay() + 6) % 7
  const trail = 6 - ((last.getDay() + 6) % 7)
  return {
    start: new Date(first.getFullYear(), first.getMonth(), 1 - lead),
    end: new Date(last.getFullYear(), last.getMonth(), last.getDate() + trail)
  }
}

/** 网格内的所有日期 */
export function calendarGridDates(month: Date): Date[] {
  const { start, end } = calendarGridRange(month)
  const out: Date[] = []
  for (let d = new Date(start); d <= end; d = new Date(d.getFullYear(), d.getMonth(), d.getDate() + 1)) {
    out.push(d)
  }
  return out
}
