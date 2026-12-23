<template>
  <AppLayout>
    <div class="mx-auto max-w-3xl space-y-6">
      <!-- Overview -->
      <div class="card overflow-hidden">
        <div class="grid grid-cols-1 gap-px bg-gray-100 dark:bg-dark-700 sm:grid-cols-3">
          <div class="bg-gradient-to-br from-primary-500 to-primary-600 px-6 py-6 text-white">
            <p class="text-sm font-medium text-primary-100">{{ t('quotaRequest.overview.currentBalance') }}</p>
            <p class="mt-2 text-3xl font-bold" data-test="quota-balance">${{ formatMoney(user?.balance ?? 0) }}</p>
          </div>
          <div class="bg-white px-6 py-6 dark:bg-dark-800">
            <p class="text-sm font-medium text-gray-500 dark:text-dark-400">{{ t('quotaRequest.overview.remainingFree') }}</p>
            <div class="mt-2 flex items-baseline gap-2">
              <span class="text-3xl font-bold text-gray-900 dark:text-white" data-test="quota-remaining">
                {{ overview ? overview.remaining_free : '–' }}
              </span>
              <span v-if="overview" class="text-sm text-gray-500 dark:text-dark-400">/ {{ overview.weekly_free_count }}</span>
            </div>
            <div v-if="overview && overview.weekly_free_count > 0 && overview.weekly_free_count <= 10" class="mt-3 flex gap-1.5">
              <span
                v-for="i in overview.weekly_free_count"
                :key="i"
                :class="[
                  'h-1.5 flex-1 rounded-full',
                  i <= overview.remaining_free ? 'bg-emerald-500' : 'bg-gray-200 dark:bg-dark-600'
                ]"
              />
            </div>
          </div>
          <div class="bg-white px-6 py-6 dark:bg-dark-800">
            <p class="text-sm font-medium text-gray-500 dark:text-dark-400">{{ t('quotaRequest.overview.freeMax') }}</p>
            <p class="mt-2 text-3xl font-bold text-gray-900 dark:text-white">
              {{ overview ? '$' + formatMoney(overview.free_max_amount) : '–' }}
            </p>
            <p v-if="overview" class="mt-2 text-xs text-gray-500 dark:text-dark-400" data-test="quota-balance-limit">
              {{ t('quotaRequest.overview.balanceLimit', { limit: formatMoney(overview.free_balance_limit) }) }}
            </p>
            <p v-if="overview" class="mt-1 text-xs text-gray-500 dark:text-dark-400">
              {{ t('quotaRequest.overview.nextReset') }}: {{ formatDateTime(overview.next_reset_at) }}
            </p>
          </div>
        </div>
        <div v-if="overview" class="border-t border-gray-100 px-6 py-2.5 text-xs text-gray-500 dark:border-dark-700 dark:text-dark-400">
          <Icon name="clock" size="xs" class="mr-1 inline" />
          {{ t('quotaRequest.overview.resetRule', { count: overview.weekly_free_count }) }}
        </div>
      </div>

      <!-- Pending request -->
      <div
        v-if="overview?.pending"
        class="card border-amber-200 bg-amber-50 dark:border-amber-800/50 dark:bg-amber-900/20"
        data-test="quota-pending"
      >
        <div class="flex flex-col gap-4 p-5 sm:flex-row sm:items-start sm:justify-between">
          <div class="flex gap-3">
            <div class="flex h-10 w-10 flex-shrink-0 items-center justify-center rounded-xl bg-amber-100 dark:bg-amber-900/40">
              <Icon name="clock" size="md" class="text-amber-600 dark:text-amber-400" />
            </div>
            <div class="min-w-0 text-sm">
              <p class="font-semibold text-amber-900 dark:text-amber-200">{{ t('quotaRequest.pending.title') }}</p>
              <p class="mt-1 text-amber-800 dark:text-amber-300">
                {{ t('quotaRequest.pending.amount') }}:
                <span class="font-semibold">${{ formatMoney(overview.pending.requested_amount) }}</span>
                <span class="mx-2 text-amber-400">·</span>
                {{ t('quotaRequest.pending.submittedAt') }}: {{ formatDateTime(overview.pending.created_at) }}
              </p>
              <p class="mt-1 whitespace-pre-wrap break-words text-amber-700 dark:text-amber-400">
                {{ t('quotaRequest.pending.reason') }}: {{ overview.pending.reason }}
              </p>
            </div>
          </div>
          <button
            type="button"
            class="btn btn-secondary btn-sm flex-shrink-0"
            :disabled="cancelling"
            @click="showCancelDialog = true"
          >
            {{ t('quotaRequest.pending.cancel') }}
          </button>
        </div>
      </div>

      <!-- Form -->
      <div class="card">
        <form class="space-y-5 p-6" @submit.prevent="handleSubmit">
          <h2 class="text-base font-semibold text-gray-900 dark:text-white">{{ t('quotaRequest.form.title') }}</h2>

          <div>
            <label for="quota-amount" class="input-label">{{ t('quotaRequest.form.amount') }}</label>
            <div class="relative mt-1">
              <div class="pointer-events-none absolute inset-y-0 left-0 flex items-center pl-4">
                <Icon name="dollar" size="md" class="text-gray-400 dark:text-dark-500" />
              </div>
              <input
                id="quota-amount"
                v-model.number="amount"
                type="number"
                min="0.01"
                step="0.01"
                inputmode="decimal"
                required
                :placeholder="t('quotaRequest.form.amountPlaceholder')"
                :disabled="submitting"
                class="input py-3 pl-12 text-lg"
                data-test="quota-amount"
              />
            </div>
            <div v-if="quickAmounts.length" class="mt-2 flex flex-wrap items-center gap-2">
              <span class="text-xs text-gray-500 dark:text-dark-400">{{ t('quotaRequest.form.quickAmounts') }}:</span>
              <button
                v-for="value in quickAmounts"
                :key="value"
                type="button"
                :class="[
                  'rounded-lg border px-3 py-1 text-xs font-medium transition-colors',
                  amount === value
                    ? 'border-primary-500 bg-primary-50 text-primary-700 dark:bg-primary-900/30 dark:text-primary-300'
                    : 'border-gray-200 text-gray-600 hover:border-primary-300 dark:border-dark-600 dark:text-dark-300'
                ]"
                @click="amount = value"
              >
                ${{ value }}
              </button>
            </div>
          </div>

          <!-- Mode hint -->
          <div
            v-if="validAmount && overview"
            :class="[
              'flex items-start gap-2 rounded-lg px-3 py-2.5 text-sm',
              needsApproval
                ? 'bg-amber-50 text-amber-800 dark:bg-amber-900/20 dark:text-amber-300'
                : 'bg-emerald-50 text-emerald-800 dark:bg-emerald-900/20 dark:text-emerald-300'
            ]"
            data-test="quota-mode-hint"
          >
            <Icon :name="needsApproval ? 'infoCircle' : 'bolt'" size="sm" class="mt-0.5 flex-shrink-0" />
            <span>{{ modeHint }}</span>
          </div>

          <div v-if="needsApproval">
            <label for="quota-reason" class="input-label">
              {{ t('quotaRequest.form.reason') }} <span class="text-red-500">*</span>
            </label>
            <textarea
              id="quota-reason"
              v-model="reason"
              rows="4"
              maxlength="1000"
              :placeholder="t('quotaRequest.form.reasonPlaceholder')"
              :disabled="submitting || pendingBlocked"
              class="input mt-1"
              data-test="quota-reason"
            />
            <p class="input-hint text-right">{{ reason.length }}/1000</p>
          </div>

          <p v-if="pendingBlocked" class="text-sm text-amber-700 dark:text-amber-400" data-test="quota-pending-blocked">
            {{ t('quotaRequest.form.pendingBlocked') }}
          </p>

          <button
            type="submit"
            class="btn btn-primary w-full py-3"
            :disabled="!canSubmit"
            data-test="quota-submit"
          >
            <Icon v-if="!submitting" :name="needsApproval ? 'document' : 'bolt'" size="md" class="mr-2" />
            {{
              submitting
                ? t('quotaRequest.form.submitting')
                : needsApproval
                  ? t('quotaRequest.form.submitManual')
                  : t('quotaRequest.form.submitAuto')
            }}
          </button>
        </form>
      </div>

      <!-- History -->
      <div class="card">
        <div class="flex items-center justify-between border-b border-gray-100 px-6 py-4 dark:border-dark-700">
          <h2 class="text-base font-semibold text-gray-900 dark:text-white">{{ t('quotaRequest.history.title') }}</h2>
          <button type="button" class="btn btn-secondary btn-sm" :disabled="loadingHistory" @click="refreshAll">
            <Icon name="refresh" size="sm" :class="loadingHistory ? 'animate-spin' : ''" />
          </button>
        </div>

        <div v-if="loadingHistory && history.length === 0" class="flex justify-center py-10">
          <LoadingSpinner />
        </div>
        <div v-else-if="history.length === 0" class="py-10 text-center text-sm text-gray-500 dark:text-dark-400">
          {{ t('quotaRequest.history.empty') }}
        </div>
        <ul v-else class="divide-y divide-gray-100 dark:divide-dark-700" data-test="quota-history">
          <li v-for="item in history" :key="item.id" class="px-6 py-4">
            <div class="flex flex-wrap items-center justify-between gap-2">
              <div class="flex items-center gap-2">
                <span :class="['badge', item.kind === 'auto' ? 'badge-primary' : 'badge-gray']">
                  {{ t('quotaRequest.kind.' + item.kind) }}
                </span>
                <span :class="['badge', statusBadgeClass(item.status)]">
                  {{ t('quotaRequest.status.' + item.status) }}
                </span>
                <span class="text-xs text-gray-500 dark:text-dark-400">{{ formatDateTime(item.created_at) }}</span>
              </div>
              <div class="text-right text-sm">
                <span class="font-semibold text-gray-900 dark:text-white">${{ formatMoney(item.requested_amount) }}</span>
                <span
                  v-if="item.status === 'approved' && item.granted_amount !== null && item.granted_amount !== item.requested_amount"
                  class="ml-2 text-emerald-600 dark:text-emerald-400"
                >
                  {{ t('quotaRequest.history.granted') }} ${{ formatMoney(item.granted_amount) }}
                </span>
              </div>
            </div>
            <p v-if="item.reason" class="mt-2 whitespace-pre-wrap break-words text-sm text-gray-600 dark:text-dark-300">
              {{ item.reason }}
            </p>
            <p
              v-if="item.review_note"
              class="mt-2 whitespace-pre-wrap break-words rounded-lg bg-gray-50 px-3 py-2 text-sm text-gray-600 dark:bg-dark-700/50 dark:text-dark-300"
            >
              <span class="font-medium">{{ t('quotaRequest.history.reviewNote') }}:</span> {{ item.review_note }}
            </p>
          </li>
        </ul>

        <div v-if="historyTotal > historyPageSize" class="border-t border-gray-100 px-4 py-3 dark:border-dark-700">
          <Pagination
            :total="historyTotal"
            :page="historyPage"
            :page-size="historyPageSize"
            :show-page-size-selector="false"
            @update:page="fetchHistory"
          />
        </div>
      </div>
    </div>

    <ConfirmDialog
      :show="showCancelDialog"
      :title="t('quotaRequest.pending.cancelTitle')"
      :message="t('quotaRequest.pending.cancelConfirm')"
      :confirm-text="t('quotaRequest.pending.cancel')"
      :cancel-text="t('common.cancel')"
      danger
      @confirm="handleCancelPending"
      @cancel="showCancelDialog = false"
    />
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAuthStore } from '@/stores/auth'
import { useAppStore } from '@/stores/app'
import { quotaRequestAPI, type QuotaRequestItem, type QuotaRequestOverview, type QuotaRequestStatus } from '@/api/quotaRequest'
import { extractI18nErrorMessage } from '@/utils/apiError'
import { formatDateTime } from '@/utils/format'
import AppLayout from '@/components/layout/AppLayout.vue'
import Pagination from '@/components/common/Pagination.vue'
import ConfirmDialog from '@/components/common/ConfirmDialog.vue'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'
import Icon from '@/components/icons/Icon.vue'

const { t } = useI18n()
const authStore = useAuthStore()
const appStore = useAppStore()

const user = computed(() => authStore.user)

const overview = ref<QuotaRequestOverview | null>(null)
const amount = ref<number | null>(null)
const reason = ref('')
const submitting = ref(false)
const cancelling = ref(false)
const showCancelDialog = ref(false)

const history = ref<QuotaRequestItem[]>([])
const loadingHistory = ref(false)
const historyPage = ref(1)
const historyPageSize = 10
const historyTotal = ref(0)

const formatMoney = (value: number) => Number(value || 0).toFixed(2)

const validAmount = computed(() => typeof amount.value === 'number' && Number.isFinite(amount.value) && amount.value >= 0.01)

const balanceOverLimit = computed(() => !!overview.value && overview.value.balance > overview.value.free_balance_limit)

const needsApproval = computed(() => {
  if (!overview.value || !validAmount.value) return false
  return (
    overview.value.remaining_free <= 0 ||
    balanceOverLimit.value ||
    (amount.value as number) > overview.value.free_max_amount
  )
})

const pendingBlocked = computed(() => needsApproval.value && !!overview.value?.pending)

const modeHint = computed(() => {
  if (!overview.value) return ''
  if (!needsApproval.value) return t('quotaRequest.form.autoHint')
  // 余额超限时改金额也无法免审批，优先提示
  if (balanceOverLimit.value) {
    return t('quotaRequest.form.manualBalanceOverLimit', { limit: formatMoney(overview.value.free_balance_limit) })
  }
  if ((amount.value as number) > overview.value.free_max_amount) {
    return t('quotaRequest.form.manualOverLimit', { max: formatMoney(overview.value.free_max_amount) })
  }
  return t('quotaRequest.form.manualNoQuota')
})

const quickAmounts = computed(() => {
  const max = overview.value?.free_max_amount ?? 0
  if (max <= 0) return []
  const candidates = [10, 20, 50, 100].filter((v) => v <= max)
  if (!candidates.includes(max)) candidates.push(max)
  return candidates
})

const canSubmit = computed(() => {
  if (submitting.value || !overview.value || !validAmount.value) return false
  if (needsApproval.value) return !pendingBlocked.value && reason.value.trim().length > 0
  return true
})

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

function errorMessage(err: unknown): string {
  return extractI18nErrorMessage(err, t, 'quotaRequest.errors', t('common.error'))
}

async function fetchOverview() {
  try {
    overview.value = await quotaRequestAPI.getOverview()
  } catch (err) {
    appStore.showError(errorMessage(err))
  }
}

async function fetchHistory(page = 1) {
  loadingHistory.value = true
  try {
    const result = await quotaRequestAPI.listMine(page, historyPageSize)
    history.value = result.items
    historyTotal.value = result.total
    historyPage.value = page
  } catch (err) {
    appStore.showError(t('quotaRequest.history.loadFailed'))
    console.error('Failed to load quota request history:', err)
  } finally {
    loadingHistory.value = false
  }
}

async function refreshAll() {
  await Promise.all([fetchOverview(), fetchHistory(historyPage.value)])
}

async function handleSubmit() {
  if (!canSubmit.value || amount.value === null) return
  submitting.value = true
  try {
    const created = await quotaRequestAPI.submit(amount.value, needsApproval.value ? reason.value.trim() : '')
    if (created.kind === 'auto') {
      appStore.showSuccess(t('quotaRequest.form.autoGranted', { amount: formatMoney(created.granted_amount ?? created.requested_amount) }))
      authStore.refreshUser().catch((err) => console.error('Failed to refresh user after quota grant:', err))
    } else {
      appStore.showSuccess(t('quotaRequest.form.submitted'))
    }
    amount.value = null
    reason.value = ''
    await Promise.all([fetchOverview(), fetchHistory(1)])
  } catch (err) {
    appStore.showError(errorMessage(err))
    // 规则或状态可能已变化（例如另一个标签页用掉了次数），刷新概览
    fetchOverview()
  } finally {
    submitting.value = false
  }
}

async function handleCancelPending() {
  showCancelDialog.value = false
  const pending = overview.value?.pending
  if (!pending) return
  cancelling.value = true
  try {
    await quotaRequestAPI.cancel(pending.id)
    appStore.showSuccess(t('quotaRequest.pending.cancelled'))
    await Promise.all([fetchOverview(), fetchHistory(1)])
  } catch (err) {
    appStore.showError(errorMessage(err))
    fetchOverview()
  } finally {
    cancelling.value = false
  }
}

onMounted(() => {
  refreshAll()
})
</script>
