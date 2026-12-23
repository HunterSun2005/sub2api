<template>
  <AppLayout>
    <TablePageLayout>
      <template #filters>
        <div class="space-y-3">
          <!-- Row 1: view toggle + pending + actions -->
          <div class="flex flex-wrap items-center gap-3">
            <div class="inline-flex rounded-lg border border-gray-200 p-0.5 dark:border-dark-600" role="tablist">
              <button
                v-for="mode in viewModes"
                :key="mode.value"
                type="button"
                role="tab"
                :aria-selected="viewMode === mode.value"
                :data-test="`view-${mode.value}`"
                :class="[
                  'flex items-center gap-1.5 rounded-md px-3 py-1.5 text-sm font-medium transition-colors',
                  viewMode === mode.value
                    ? 'bg-primary-600 text-white'
                    : 'text-gray-600 hover:bg-gray-100 dark:text-dark-300 dark:hover:bg-dark-700'
                ]"
                @click="setViewMode(mode.value)"
              >
                <Icon :name="mode.icon" size="sm" />
                {{ mode.label }}
              </button>
            </div>

            <button
              v-if="pendingTotal > 0"
              type="button"
              class="badge badge-warning cursor-pointer px-3 py-1.5 text-sm"
              data-test="pending-count"
              @click="showOnlyPending"
            >
              {{ t('quotaRequest.admin.pendingCount', { count: pendingTotal }) }}
            </button>

            <div class="flex flex-1 flex-wrap items-center justify-end gap-2">
              <button type="button" class="btn btn-secondary" :disabled="loading" :title="t('common.refresh')" @click="reload">
                <Icon name="refresh" size="md" :class="loading ? 'animate-spin' : ''" />
              </button>
              <button type="button" class="btn btn-secondary" data-test="open-settings" @click="openSettings">
                <Icon name="cog" size="md" class="mr-1.5" />
                {{ t('quotaRequest.admin.settings.button') }}
              </button>
            </div>
          </div>

          <!-- Row 2: filters (shared by list & calendar) -->
          <div class="flex flex-wrap items-center gap-3">
            <div class="w-full sm:w-64">
              <input
                v-model="filters.search"
                type="text"
                class="input"
                :placeholder="t('quotaRequest.admin.searchPlaceholder')"
                data-test="filter-search"
                @input="onSearchInput"
              />
            </div>
            <Select v-model="filters.kind" :options="kindOptions" class="w-36" @change="onFilterChange" />
            <Select v-model="filters.status" :options="statusOptions" class="w-36" @change="onFilterChange" />
            <template v-if="viewMode === 'list'">
              <input
                v-model="filters.start_date"
                type="date"
                class="input w-40"
                :max="filters.end_date || undefined"
                data-test="filter-start"
                @change="onFilterChange"
              />
              <span class="text-gray-400">–</span>
              <input
                v-model="filters.end_date"
                type="date"
                class="input w-40"
                :min="filters.start_date || undefined"
                data-test="filter-end"
                @change="onFilterChange"
              />
              <button
                v-if="filters.start_date || filters.end_date"
                type="button"
                class="text-xs font-medium text-primary-600 hover:text-primary-700 dark:text-primary-400"
                @click="clearDates"
              >
                {{ t('quotaRequest.admin.clearDate') }}
              </button>
            </template>
          </div>
        </div>
      </template>

      <template #table>
        <QuotaRequestCalendar
          v-if="viewMode === 'calendar'"
          v-model:month="calendarMonth"
          :days="calendarDays"
          :loading="loading"
          @select-date="openDay"
        />

        <DataTable
          v-else
          :columns="columns"
          :data="items"
          :loading="loading"
          :server-side-sort="true"
          default-sort-key="created_at"
          default-sort-order="desc"
          @sort="handleSort"
        >
          <template #cell-user="{ row }">
            <div class="min-w-0 text-sm">
              <div class="truncate font-medium text-gray-900 dark:text-white">{{ row.user_email || '#' + row.user_id }}</div>
              <div class="truncate text-xs text-gray-500 dark:text-dark-400">
                <span v-if="row.username">{{ row.username }} · </span>ID {{ row.user_id }}
              </div>
            </div>
          </template>

          <template #cell-kind="{ value }">
            <span :class="['badge', value === 'auto' ? 'badge-primary' : 'badge-gray']">
              {{ t('quotaRequest.kind.' + value) }}
            </span>
          </template>

          <template #cell-requested_amount="{ value }">
            <span class="text-sm font-medium text-gray-900 dark:text-white">${{ money(value) }}</span>
          </template>

          <template #cell-granted_amount="{ value, row }">
            <span
              v-if="value !== null"
              :class="[
                'text-sm font-medium',
                value !== row.requested_amount ? 'text-amber-600 dark:text-amber-400' : 'text-emerald-600 dark:text-emerald-400'
              ]"
            >
              ${{ money(value) }}
            </span>
            <span v-else class="text-sm text-gray-400">-</span>
          </template>

          <template #cell-status="{ value }">
            <span :class="['badge', statusBadgeClass(value)]">{{ t('quotaRequest.status.' + value) }}</span>
          </template>

          <template #cell-reason="{ row }">
            <div class="max-w-xs text-sm">
              <p v-if="row.reason" class="line-clamp-2 break-words text-gray-700 dark:text-dark-200" :title="row.reason">
                {{ row.reason }}
              </p>
              <p v-if="row.review_note" class="mt-0.5 line-clamp-2 break-words text-xs text-gray-500 dark:text-dark-400" :title="row.review_note">
                ↳ {{ row.review_note }}
              </p>
              <span v-if="!row.reason && !row.review_note" class="text-gray-400">-</span>
            </div>
          </template>

          <template #cell-created_at="{ value }">
            <span class="whitespace-nowrap text-sm text-gray-500 dark:text-dark-400">{{ formatDateTime(value) }}</span>
          </template>

          <template #cell-reviewed_at="{ value, row }">
            <div v-if="row.kind === 'manual' && value" class="text-xs text-gray-500 dark:text-dark-400">
              <div class="whitespace-nowrap">{{ formatDateTime(value) }}</div>
              <div v-if="row.reviewer_email" class="truncate">{{ row.reviewer_email }}</div>
            </div>
            <span v-else class="text-sm text-gray-400">-</span>
          </template>

          <template #cell-actions="{ row }">
            <div v-if="row.status === 'pending'" class="flex items-center gap-2">
              <button
                type="button"
                class="btn btn-primary btn-sm"
                :data-test="`approve-${row.id}`"
                @click="openApprove(row)"
              >
                {{ t('quotaRequest.admin.approve') }}
              </button>
              <button
                type="button"
                class="btn btn-secondary btn-sm text-red-600 dark:text-red-400"
                :data-test="`reject-${row.id}`"
                @click="openReject(row)"
              >
                {{ t('quotaRequest.admin.reject') }}
              </button>
            </div>
          </template>
        </DataTable>
      </template>

      <template v-if="viewMode === 'list'" #pagination>
        <Pagination
          v-if="pagination.total > 0"
          :page="pagination.page"
          :total="pagination.total"
          :page-size="pagination.page_size"
          @update:page="handlePageChange"
          @update:pageSize="handlePageSizeChange"
        />
      </template>
    </TablePageLayout>

    <!-- Approve -->
    <BaseDialog :show="!!approveTarget" :title="t('quotaRequest.admin.approveTitle')" width="normal" @close="approveTarget = null">
      <div v-if="approveTarget" class="space-y-4">
        <ReviewSummary :item="approveTarget" />
        <div>
          <label class="input-label" for="approve-amount">{{ t('quotaRequest.admin.grantAmount') }}</label>
          <input
            id="approve-amount"
            v-model.number="approveAmount"
            type="number"
            min="0.01"
            step="0.01"
            class="input mt-1"
            data-test="approve-amount"
          />
          <p class="input-hint">{{ t('quotaRequest.admin.grantAmountHint') }}</p>
        </div>
        <div>
          <label class="input-label" for="approve-note">{{ t('quotaRequest.admin.note') }}</label>
          <textarea id="approve-note" v-model="approveNote" rows="3" maxlength="1000" class="input mt-1" />
        </div>
      </div>
      <template #footer>
        <button type="button" class="btn btn-secondary" @click="approveTarget = null">{{ t('common.cancel') }}</button>
        <button
          type="button"
          class="btn btn-primary"
          :disabled="reviewing || !(approveAmount && approveAmount >= 0.01)"
          data-test="approve-confirm"
          @click="confirmApprove"
        >
          {{ t('quotaRequest.admin.approve') }}
        </button>
      </template>
    </BaseDialog>

    <!-- Reject -->
    <BaseDialog :show="!!rejectTarget" :title="t('quotaRequest.admin.rejectTitle')" width="normal" @close="rejectTarget = null">
      <div v-if="rejectTarget" class="space-y-4">
        <ReviewSummary :item="rejectTarget" />
        <div>
          <label class="input-label" for="reject-note">
            {{ t('quotaRequest.admin.rejectNote') }} <span class="text-red-500">*</span>
          </label>
          <textarea id="reject-note" v-model="rejectNote" rows="3" maxlength="1000" class="input mt-1" data-test="reject-note" />
        </div>
      </div>
      <template #footer>
        <button type="button" class="btn btn-secondary" @click="rejectTarget = null">{{ t('common.cancel') }}</button>
        <button
          type="button"
          class="btn btn-danger"
          :disabled="reviewing || !rejectNote.trim()"
          data-test="reject-confirm"
          @click="confirmReject"
        >
          {{ t('quotaRequest.admin.reject') }}
        </button>
      </template>
    </BaseDialog>

    <!-- Settings -->
    <BaseDialog :show="showSettings" :title="t('quotaRequest.admin.settings.title')" width="narrow" @close="showSettings = false">
      <div class="space-y-4">
        <div>
          <label class="input-label" for="settings-weekly">{{ t('quotaRequest.admin.settings.weeklyFreeCount') }}</label>
          <input
            id="settings-weekly"
            v-model.number="settingsForm.weekly_free_count"
            type="number"
            min="0"
            max="100"
            step="1"
            class="input mt-1"
            data-test="settings-weekly"
          />
          <p class="input-hint">{{ t('quotaRequest.admin.settings.weeklyFreeCountHint') }}</p>
        </div>
        <div>
          <label class="input-label" for="settings-max">{{ t('quotaRequest.admin.settings.freeMaxAmount') }}</label>
          <input
            id="settings-max"
            v-model.number="settingsForm.free_max_amount"
            type="number"
            min="0"
            step="0.01"
            class="input mt-1"
            data-test="settings-max"
          />
          <p class="input-hint">{{ t('quotaRequest.admin.settings.freeMaxAmountHint') }}</p>
        </div>
        <div>
          <label class="input-label" for="settings-balance-limit">{{ t('quotaRequest.admin.settings.freeBalanceLimit') }}</label>
          <input
            id="settings-balance-limit"
            v-model.number="settingsForm.free_balance_limit"
            type="number"
            min="0"
            step="0.01"
            class="input mt-1"
            data-test="settings-balance-limit"
          />
          <p class="input-hint">{{ t('quotaRequest.admin.settings.freeBalanceLimitHint') }}</p>
        </div>
      </div>
      <template #footer>
        <button type="button" class="btn btn-secondary" @click="showSettings = false">{{ t('common.cancel') }}</button>
        <button type="button" class="btn btn-primary" :disabled="savingSettings" data-test="settings-save" @click="saveSettings">
          {{ t('common.save') }}
        </button>
      </template>
    </BaseDialog>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, defineComponent, h, onMounted, onUnmounted, reactive, ref, watch, type PropType } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/stores/app'
import { getPersistedPageSize } from '@/composables/usePersistedPageSize'
import { adminQuotaRequestAPI, type QuotaRequestDaySummary, type QuotaRequestListParams, type QuotaRequestSettings } from '@/api/admin/quotaRequests'
import type { QuotaRequestItem, QuotaRequestKind, QuotaRequestStatus } from '@/api/quotaRequest'
import type { Column } from '@/components/common/types'
import { extractI18nErrorMessage } from '@/utils/apiError'
import { formatDateTime, getBrowserTimeZone } from '@/utils/format'
import AppLayout from '@/components/layout/AppLayout.vue'
import TablePageLayout from '@/components/layout/TablePageLayout.vue'
import DataTable from '@/components/common/DataTable.vue'
import Pagination from '@/components/common/Pagination.vue'
import BaseDialog from '@/components/common/BaseDialog.vue'
import Select from '@/components/common/Select.vue'
import Icon from '@/components/icons/Icon.vue'
import QuotaRequestCalendar from '@/components/quotaRequest/QuotaRequestCalendar.vue'
import { calendarGridRange, toDateKey } from '@/components/quotaRequest/calendarUtils'

type ViewMode = 'list' | 'calendar'

const { t } = useI18n()
const appStore = useAppStore()

const money = (v: number | null | undefined) => Number(v || 0).toFixed(2)

// ---------------------------------------------------------------------------
// Review summary (shared by approve / reject dialogs)
// ---------------------------------------------------------------------------
const ReviewSummary = defineComponent({
  props: { item: { type: Object as PropType<QuotaRequestItem>, required: true } },
  setup(props) {
    return () =>
      h('dl', { class: 'grid grid-cols-3 gap-x-4 gap-y-2 rounded-lg bg-gray-50 p-4 text-sm dark:bg-dark-700/50' }, [
        h('dt', { class: 'text-gray-500 dark:text-dark-400' }, t('quotaRequest.admin.applicant')),
        h('dd', { class: 'col-span-2 break-all font-medium text-gray-900 dark:text-white' }, `${props.item.user_email || '#' + props.item.user_id}${props.item.username ? ' (' + props.item.username + ')' : ''}`),
        h('dt', { class: 'text-gray-500 dark:text-dark-400' }, t('quotaRequest.admin.requestedAmount')),
        h('dd', { class: 'col-span-2 font-semibold text-gray-900 dark:text-white' }, `$${money(props.item.requested_amount)}`),
        h('dt', { class: 'text-gray-500 dark:text-dark-400' }, t('quotaRequest.admin.reason')),
        h('dd', { class: 'col-span-2 whitespace-pre-wrap break-words text-gray-700 dark:text-dark-200' }, props.item.reason || '-')
      ])
  }
})

// ---------------------------------------------------------------------------
// View / filters
// ---------------------------------------------------------------------------
const viewMode = ref<ViewMode>('list')
const viewModes = computed(() => [
  { value: 'list' as ViewMode, label: t('quotaRequest.admin.viewList'), icon: 'menu' as const },
  { value: 'calendar' as ViewMode, label: t('quotaRequest.admin.viewCalendar'), icon: 'calendar' as const }
])

const filters = reactive({
  search: '',
  kind: '' as QuotaRequestKind | '',
  status: '' as QuotaRequestStatus | '',
  start_date: '',
  end_date: ''
})

const kindOptions = computed(() => [
  { value: '', label: t('quotaRequest.admin.allKinds') },
  { value: 'auto', label: t('quotaRequest.kind.auto') },
  { value: 'manual', label: t('quotaRequest.kind.manual') }
])

const statusOptions = computed(() => [
  { value: '', label: t('quotaRequest.admin.allStatuses') },
  { value: 'pending', label: t('quotaRequest.status.pending') },
  { value: 'approved', label: t('quotaRequest.status.approved') },
  { value: 'rejected', label: t('quotaRequest.status.rejected') },
  { value: 'cancelled', label: t('quotaRequest.status.cancelled') }
])

const columns = computed<Column[]>(() => [
  { key: 'id', label: t('quotaRequest.admin.columns.id'), sortable: true },
  { key: 'user', label: t('quotaRequest.admin.columns.user') },
  { key: 'kind', label: t('quotaRequest.admin.columns.kind') },
  { key: 'requested_amount', label: t('quotaRequest.admin.columns.requested'), sortable: true },
  { key: 'granted_amount', label: t('quotaRequest.admin.columns.granted'), sortable: true },
  { key: 'status', label: t('quotaRequest.admin.columns.status') },
  { key: 'reason', label: t('quotaRequest.admin.columns.reason') },
  { key: 'created_at', label: t('quotaRequest.admin.columns.createdAt'), sortable: true },
  { key: 'reviewed_at', label: t('quotaRequest.admin.columns.reviewedAt'), sortable: true },
  { key: 'actions', label: t('quotaRequest.admin.columns.actions') }
])

// ---------------------------------------------------------------------------
// Data
// ---------------------------------------------------------------------------
const loading = ref(false)
const items = ref<QuotaRequestItem[]>([])
const pagination = reactive({ page: 1, page_size: getPersistedPageSize(), total: 0 })
const sort = reactive({ sort_by: 'created_at', sort_order: 'desc' as 'asc' | 'desc' })
const pendingTotal = ref(0)

const calendarMonth = ref(new Date(new Date().getFullYear(), new Date().getMonth(), 1))
const calendarDays = ref<QuotaRequestDaySummary[]>([])

let requestSeq = 0

function errorMessage(err: unknown): string {
  return extractI18nErrorMessage(err, t, 'quotaRequest.errors', t('quotaRequest.admin.loadFailed'))
}

function baseFilterParams() {
  return {
    search: filters.search.trim(),
    kind: filters.kind,
    status: filters.status,
    timezone: getBrowserTimeZone()
  }
}

async function loadList() {
  const seq = ++requestSeq
  loading.value = true
  try {
    const params: QuotaRequestListParams = {
      ...baseFilterParams(),
      start_date: filters.start_date,
      end_date: filters.end_date,
      page: pagination.page,
      page_size: pagination.page_size,
      sort_by: sort.sort_by,
      sort_order: sort.sort_order
    }
    const result = await adminQuotaRequestAPI.list(params)
    if (seq !== requestSeq) return
    items.value = result.items
    pagination.total = result.total
  } catch (err) {
    if (seq === requestSeq) appStore.showError(errorMessage(err))
  } finally {
    if (seq === requestSeq) loading.value = false
  }
}

async function loadCalendar() {
  const seq = ++requestSeq
  loading.value = true
  try {
    const { start, end } = calendarGridRange(calendarMonth.value)
    const days = await adminQuotaRequestAPI.calendar({
      ...baseFilterParams(),
      start_date: toDateKey(start),
      end_date: toDateKey(end)
    })
    if (seq !== requestSeq) return
    calendarDays.value = days
  } catch (err) {
    if (seq === requestSeq) appStore.showError(errorMessage(err))
  } finally {
    if (seq === requestSeq) loading.value = false
  }
}

async function loadPendingCount() {
  try {
    pendingTotal.value = await adminQuotaRequestAPI.pendingCount()
  } catch {
    // 非关键信息，忽略
  }
}

function reload() {
  loadPendingCount()
  return viewMode.value === 'list' ? loadList() : loadCalendar()
}

function onFilterChange() {
  pagination.page = 1
  reload()
}

let searchTimer: ReturnType<typeof setTimeout> | undefined
function onSearchInput() {
  if (searchTimer) clearTimeout(searchTimer)
  searchTimer = setTimeout(onFilterChange, 300)
}

function clearDates() {
  filters.start_date = ''
  filters.end_date = ''
  onFilterChange()
}

function setViewMode(mode: ViewMode) {
  if (viewMode.value === mode) return
  viewMode.value = mode
  reload()
}

function showOnlyPending() {
  filters.status = 'pending'
  filters.kind = ''
  if (viewMode.value !== 'list') viewMode.value = 'list'
  onFilterChange()
}

function openDay(date: string) {
  filters.start_date = date
  filters.end_date = date
  viewMode.value = 'list'
  onFilterChange()
}

watch(calendarMonth, () => {
  if (viewMode.value === 'calendar') loadCalendar()
})

function handleSort(key: string, order: 'asc' | 'desc') {
  sort.sort_by = key
  sort.sort_order = order
  pagination.page = 1
  loadList()
}

function handlePageChange(page: number) {
  pagination.page = page
  loadList()
}

function handlePageSizeChange(size: number) {
  pagination.page_size = size
  pagination.page = 1
  loadList()
}

function statusBadgeClass(status: QuotaRequestStatus): string {
  switch (status) {
    case 'approved':
      return 'badge-success'
    case 'pending':
      return 'badge-warning'
    case 'rejected':
      return 'badge-danger'
    default:
      return 'badge-gray'
  }
}

// ---------------------------------------------------------------------------
// Review
// ---------------------------------------------------------------------------
const reviewing = ref(false)
const approveTarget = ref<QuotaRequestItem | null>(null)
const approveAmount = ref<number | null>(null)
const approveNote = ref('')
const rejectTarget = ref<QuotaRequestItem | null>(null)
const rejectNote = ref('')

function openApprove(row: QuotaRequestItem) {
  approveTarget.value = row
  approveAmount.value = row.requested_amount
  approveNote.value = ''
}

function openReject(row: QuotaRequestItem) {
  rejectTarget.value = row
  rejectNote.value = ''
}

async function confirmApprove() {
  const target = approveTarget.value
  if (!target || !approveAmount.value) return
  reviewing.value = true
  try {
    await adminQuotaRequestAPI.approve(target.id, { amount: approveAmount.value, note: approveNote.value.trim() })
    appStore.showSuccess(t('quotaRequest.admin.approved'))
    approveTarget.value = null
    await reload()
  } catch (err) {
    appStore.showError(errorMessage(err))
  } finally {
    reviewing.value = false
  }
}

async function confirmReject() {
  const target = rejectTarget.value
  if (!target || !rejectNote.value.trim()) return
  reviewing.value = true
  try {
    await adminQuotaRequestAPI.reject(target.id, rejectNote.value.trim())
    appStore.showSuccess(t('quotaRequest.admin.rejected'))
    rejectTarget.value = null
    await reload()
  } catch (err) {
    appStore.showError(errorMessage(err))
  } finally {
    reviewing.value = false
  }
}

// ---------------------------------------------------------------------------
// Settings
// ---------------------------------------------------------------------------
const showSettings = ref(false)
const savingSettings = ref(false)
const settingsForm = reactive<QuotaRequestSettings>({ weekly_free_count: 2, free_max_amount: 100, free_balance_limit: 200 })

async function openSettings() {
  try {
    Object.assign(settingsForm, await adminQuotaRequestAPI.getSettings())
    showSettings.value = true
  } catch (err) {
    appStore.showError(errorMessage(err))
  }
}

async function saveSettings() {
  savingSettings.value = true
  try {
    Object.assign(
      settingsForm,
      await adminQuotaRequestAPI.updateSettings({
        weekly_free_count: Math.trunc(Number(settingsForm.weekly_free_count)),
        free_max_amount: Number(settingsForm.free_max_amount),
        free_balance_limit: Number(settingsForm.free_balance_limit)
      })
    )
    appStore.showSuccess(t('quotaRequest.admin.settings.saved'))
    showSettings.value = false
  } catch (err) {
    appStore.showError(errorMessage(err))
  } finally {
    savingSettings.value = false
  }
}

onMounted(() => {
  reload()
})

onUnmounted(() => {
  if (searchTimer) clearTimeout(searchTimer)
})
</script>
