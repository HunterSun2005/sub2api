/**
 * fork: 额度申请（用户端）
 */

import { apiClient } from './client'
import type { PaginatedResponse } from '@/types'

export type QuotaRequestKind = 'auto' | 'manual'
export type QuotaRequestStatus = 'approved' | 'pending' | 'rejected' | 'cancelled'

export interface QuotaRequestItem {
  id: number
  user_id: number
  user_email?: string
  username?: string
  kind: QuotaRequestKind
  status: QuotaRequestStatus
  requested_amount: number
  granted_amount: number | null
  reason: string
  review_note: string
  reviewed_by?: number
  reviewer_email?: string
  reviewed_at: string | null
  created_at: string
  updated_at: string
}

export interface QuotaRequestOverview {
  weekly_free_count: number
  free_max_amount: number
  /** 当前余额超过此值时不可免审批 */
  free_balance_limit: number
  /** 服务端返回的当前余额，用于判断是否可免审批 */
  balance: number
  used_free_count: number
  remaining_free: number
  week_start: string
  next_reset_at: string
  pending: QuotaRequestItem | null
}

export async function getOverview(): Promise<QuotaRequestOverview> {
  const { data } = await apiClient.get<QuotaRequestOverview>('/quota-requests/overview')
  return data
}

export async function listMine(page = 1, pageSize = 20): Promise<PaginatedResponse<QuotaRequestItem>> {
  const { data } = await apiClient.get<PaginatedResponse<QuotaRequestItem>>('/quota-requests', {
    params: { page, page_size: pageSize }
  })
  return data
}

export async function submit(amount: number, reason: string): Promise<QuotaRequestItem> {
  const { data } = await apiClient.post<QuotaRequestItem>('/quota-requests', { amount, reason })
  return data
}

export async function cancel(id: number): Promise<void> {
  await apiClient.post(`/quota-requests/${id}/cancel`)
}

export const quotaRequestAPI = { getOverview, listMine, submit, cancel }

export default quotaRequestAPI
