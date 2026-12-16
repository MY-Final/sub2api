/**
 * User Announcements API endpoints
 */

import { apiClient, buildApiUrl } from './client'
import type { UserAnnouncementWithImages } from '@/types/announcementImages'

export async function list(unreadOnly: boolean = false): Promise<UserAnnouncementWithImages[]> {
  const { data } = await apiClient.get<UserAnnouncementWithImages[]>('/announcements', {
    params: unreadOnly ? { unread_only: 1 } : {}
  })
  return data
}

export async function markRead(id: number): Promise<{ message: string }> {
  const { data } = await apiClient.post<{ message: string }>(`/announcements/${id}/read`)
  return data
}

export async function getImage(
  id: number,
  options?: { signal?: AbortSignal }
): Promise<Blob> {
  const { data } = await apiClient.get<Blob>(`/user/announcements/images/${id}`, {
    responseType: 'blob',
    signal: options?.signal
  })
  return data
}

export function getPublicImageUrl(id: number): string {
  return buildApiUrl(`/api/v1/announcements/images/${id}`)
}

const announcementsAPI = {
  list,
  markRead,
  getImage,
  getPublicImageUrl
}

export default announcementsAPI

