<template>
  <div class="p-4">
    <!-- Header -->
    <div class="mb-4 flex flex-wrap items-center justify-between gap-3">
      <div class="flex items-center gap-2">
        <button type="button" class="btn btn-secondary btn-sm" :title="t('quotaRequest.admin.calendar.prevMonth')" @click="shiftMonth(-1)">
          <Icon name="chevronLeft" size="sm" />
        </button>
        <h3 class="min-w-[8rem] text-center text-base font-semibold text-gray-900 dark:text-white" data-test="calendar-title">
          {{ monthTitle }}
        </h3>
        <button type="button" class="btn btn-secondary btn-sm" :title="t('quotaRequest.admin.calendar.nextMonth')" @click="shiftMonth(1)">
          <Icon name="chevronRight" size="sm" />
        </button>
        <button type="button" class="btn btn-secondary btn-sm" @click="goToday">
          {{ t('quotaRequest.admin.calendar.today') }}
        </button>
      </div>
      <p class="text-xs text-gray-500 dark:text-dark-400">{{ monthTotalText }}</p>
    </div>

    <!-- Weekday header -->
    <div class="grid grid-cols-7 gap-px overflow-hidden rounded-t-lg bg-gray-200 dark:bg-dark-600">
      <div
        v-for="(label, i) in weekdayLabels"
        :key="i"
        class="bg-gray-50 py-2 text-center text-xs font-medium text-gray-500 dark:bg-dark-700 dark:text-dark-300"
      >
        {{ label }}
      </div>
    </div>

    <!-- Day cells -->
    <div class="relative grid grid-cols-7 gap-px overflow-hidden rounded-b-lg bg-gray-200 dark:bg-dark-600">
      <button
        v-for="cell in cells"
        :key="cell.date"
        type="button"
        :data-test="`calendar-day-${cell.date}`"
        :class="[
          'flex min-h-[6.5rem] flex-col items-stretch gap-1 p-1.5 text-left transition-colors focus:outline-none focus:ring-2 focus:ring-inset focus:ring-primary-500',
          cell.inMonth ? 'bg-white hover:bg-primary-50/60 dark:bg-dark-800 dark:hover:bg-dark-700' : 'bg-gray-50 text-gray-400 hover:bg-gray-100 dark:bg-dark-900/60 dark:hover:bg-dark-800'
        ]"
        @click="emit('select-date', cell.date)"
      >
        <span
          :class="[
            'inline-flex h-6 w-6 items-center justify-center self-start rounded-full text-xs font-medium',
            cell.isToday ? 'bg-primary-600 text-white' : cell.inMonth ? 'text-gray-700 dark:text-dark-200' : ''
          ]"
        >
          {{ cell.day }}
        </span>
        <template v-if="cell.summary">
          <span
            v-if="cell.summary.pending_count > 0"
            class="truncate rounded bg-amber-100 px-1.5 py-0.5 text-[11px] font-semibold text-amber-800 dark:bg-amber-900/40 dark:text-amber-300"
          >
            {{ t('quotaRequest.admin.calendar.pending') }} {{ cell.summary.pending_count }}
          </span>
          <span
            v-if="cell.summary.auto_count > 0"
            class="truncate rounded bg-primary-50 px-1.5 py-0.5 text-[11px] text-primary-700 dark:bg-primary-900/30 dark:text-primary-300"
          >
            {{ t('quotaRequest.admin.calendar.auto') }} {{ cell.summary.auto_count }} · ${{ money(cell.summary.auto_amount) }}
          </span>
          <span
            v-if="cell.summary.approved_count > 0"
            class="truncate rounded bg-emerald-50 px-1.5 py-0.5 text-[11px] text-emerald-700 dark:bg-emerald-900/30 dark:text-emerald-300"
          >
            {{ t('quotaRequest.admin.calendar.approved') }} {{ cell.summary.approved_count }} · ${{ money(cell.summary.approved_amount) }}
          </span>
          <span
            v-if="cell.summary.rejected_count > 0"
            class="truncate rounded bg-red-50 px-1.5 py-0.5 text-[11px] text-red-700 dark:bg-red-900/30 dark:text-red-300"
          >
            {{ t('quotaRequest.admin.calendar.rejected') }} {{ cell.summary.rejected_count }}
          </span>
          <span
            v-if="cell.summary.cancelled_count > 0"
            class="truncate rounded bg-gray-100 px-1.5 py-0.5 text-[11px] text-gray-500 dark:bg-dark-700 dark:text-dark-400"
          >
            {{ t('quotaRequest.admin.calendar.cancelled') }} {{ cell.summary.cancelled_count }}
          </span>
        </template>
      </button>

      <div v-if="loading" class="absolute inset-0 flex items-center justify-center bg-white/60 dark:bg-dark-900/60">
        <LoadingSpinner />
      </div>
    </div>

    <p class="mt-3 text-xs text-gray-400 dark:text-dark-500">{{ t('quotaRequest.admin.calendar.clickHint') }}</p>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import type { QuotaRequestDaySummary } from '@/api/admin/quotaRequests'
import Icon from '@/components/icons/Icon.vue'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'
import { calendarGridDates, toDateKey } from './calendarUtils'

interface Props {
  /** 当前显示月份内任意一天（只用年、月） */
  month: Date
  days: QuotaRequestDaySummary[]
  loading?: boolean
}

const props = withDefaults(defineProps<Props>(), { loading: false })
const emit = defineEmits<{
  (e: 'update:month', value: Date): void
  (e: 'select-date', date: string): void
}>()

const { t, locale } = useI18n()

const money = (v: number) => Number(v || 0).toFixed(2)


const summaryByDate = computed(() => {
  const map = new Map<string, QuotaRequestDaySummary>()
  for (const d of props.days) map.set(d.date, d)
  return map
})

const cells = computed(() => {
  const todayKey = toDateKey(new Date())
  return calendarGridDates(props.month).map((d) => {
    const key = toDateKey(d)
    return {
      date: key,
      day: d.getDate(),
      inMonth: d.getMonth() === props.month.getMonth(),
      isToday: key === todayKey,
      summary: summaryByDate.value.get(key)
    }
  })
})

const weekdayLabels = computed(() => t('quotaRequest.admin.calendar.weekdays').split(','))

const monthTitle = computed(() =>
  new Intl.DateTimeFormat(locale.value === 'zh' ? 'zh-CN' : 'en-US', { year: 'numeric', month: 'long' }).format(props.month)
)

const monthTotalText = computed(() => {
  const monthPrefix = toDateKey(props.month).slice(0, 7)
  let auto = 0
  let autoAmount = 0
  let approved = 0
  let approvedAmount = 0
  let pending = 0
  for (const d of props.days) {
    if (!d.date.startsWith(monthPrefix)) continue
    auto += d.auto_count
    autoAmount += d.auto_amount
    approved += d.approved_count
    approvedAmount += d.approved_amount
    pending += d.pending_count
  }
  return t('quotaRequest.admin.calendar.monthTotal', {
    auto,
    autoAmount: money(autoAmount),
    approved,
    approvedAmount: money(approvedAmount),
    pending
  })
})

function shiftMonth(delta: number) {
  emit('update:month', new Date(props.month.getFullYear(), props.month.getMonth() + delta, 1))
}

function goToday() {
  const now = new Date()
  emit('update:month', new Date(now.getFullYear(), now.getMonth(), 1))
}
</script>
