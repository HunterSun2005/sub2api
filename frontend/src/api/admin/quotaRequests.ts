/**
 * fork: 额度审批（管理端）
 */

import { apiClient } from '../client'
import type { PaginatedResponse } from '@/types'
import type { QuotaRequestItem, QuotaRequestKind, QuotaRequestStatus } from '../quotaRequest'

export interface QuotaRequestFilters {
  search?: string
  kind?: QuotaRequestKind | ''
  status?: QuotaRequestStatus | ''
  user_id?: number
  start_date?: string // YYYY-MM-DD
  end_date?: string // YYYY-MM-DD（含当天）
  timezone?: string
}

export interface QuotaRequestListParams extends QuotaRequestFilters {
  page?: number
  page_size?: number
  sort_by?: string
  sort_order?: 'asc' | 'desc'
}

export interface QuotaRequestDaySummary {
  date: string // YYYY-MM-DD
  auto_count: number
  auto_amount: number
  pending_count: number
  approved_count: number
  approved_amount: number
  rejected_count: number
  cancelled_count: number
}

export interface QuotaRequestSettings {
  weekly_free_count: number
  free_max_amount: number
  free_balance_limit: number
}

function cleanParams<T extends object>(params: T): Partial<T> {
  const out: Partial<T> = {}
  for (const [key, value] of Object.entries(params) as [keyof T, T[keyof T]][]) {
    if (value !== '' && value !== undefined && value !== null) out[key] = value
  }
  return out
}

export async function list(params: QuotaRequestListParams): Promise<PaginatedResponse<QuotaRequestItem>> {
  const { data } = await apiClient.get<PaginatedResponse<QuotaRequestItem>>('/admin/quota-requests', {
    params: cleanParams(params)
  })
  return data
}

export async function calendar(params: QuotaRequestFilters): Promise<QuotaRequestDaySummary[]> {
  const { data } = await apiClient.get<{ days: QuotaRequestDaySummary[] }>('/admin/quota-requests/calendar', {
    params: cleanParams(params)
  })
  return data.days ?? []
}

export async function pendingCount(): Promise<number> {
  const { data } = await apiClient.get<{ count: number }>('/admin/quota-requests/pending-count')
  return data.count
}

export async function approve(id: number, payload: { amount?: number; note?: string }): Promise<QuotaRequestItem> {
  const { data } = await apiClient.post<QuotaRequestItem>(`/admin/quota-requests/${id}/approve`, payload)
  return data
}

export async function reject(id: number, note: string): Promise<QuotaRequestItem> {
  const { data } = await apiClient.post<QuotaRequestItem>(`/admin/quota-requests/${id}/reject`, { note })
  return data
}

export async function getSettings(): Promise<QuotaRequestSettings> {
  const { data } = await apiClient.get<QuotaRequestSettings>('/admin/quota-requests/settings')
  return data
}

export async function updateSettings(settings: QuotaRequestSettings): Promise<QuotaRequestSettings> {
  const { data } = await apiClient.put<QuotaRequestSettings>('/admin/quota-requests/settings', settings)
  return data
}

export const adminQuotaRequestAPI = {
  list,
  calendar,
  pendingCount,
  approve,
  reject,
  getSettings,
  updateSettings
}

export default adminQuotaRequestAPI
