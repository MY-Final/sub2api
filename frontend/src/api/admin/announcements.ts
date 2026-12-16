/**
 * Admin Announcements API endpoints
 */

import { apiClient } from '../client'
import type {
  AnnouncementUserReadStatus,
  BasePaginationResponse
} from '@/types'
import type {
  AnnouncementImage,
  AnnouncementReadersResponse,
  AnnouncementWithImages,
  CreateAnnouncementWithImagesRequest,
  UpdateAnnouncementWithImagesRequest
} from '@/types/announcementImages'

export async function list(
  page: number = 1,
  pageSize: number = 20,
  filters?: {
    status?: string
    search?: string
    sort_by?: string
    sort_order?: 'asc' | 'desc'
  },
  options?: {
    signal?: AbortSignal
  }
): Promise<BasePaginationResponse<AnnouncementWithImages>> {
  const { data } = await apiClient.get<BasePaginationResponse<AnnouncementWithImages>>('/admin/announcements', {
    params: { page, page_size: pageSize, ...filters },
    signal: options?.signal
  })
  return data
}

export async function getById(id: number): Promise<AnnouncementWithImages> {
  const { data } = await apiClient.get<AnnouncementWithImages>(`/admin/announcements/${id}`)
  return data
}

export async function create(
  request: CreateAnnouncementWithImagesRequest
): Promise<AnnouncementWithImages> {
  const { data } = await apiClient.post<AnnouncementWithImages>('/admin/announcements', request)
  return data
}

export async function update(
  id: number,
  request: UpdateAnnouncementWithImagesRequest
): Promise<AnnouncementWithImages> {
  const { data } = await apiClient.put<AnnouncementWithImages>(
    `/admin/announcements/${id}`,
    request
  )
  return data
}

export async function deleteAnnouncement(id: number): Promise<{ message: string }> {
  const { data } = await apiClient.delete<{ message: string }>(`/admin/announcements/${id}`)
  return data
}

export async function getReadStatus(
  id: number,
  page: number = 1,
  pageSize: number = 20,
  filters?: {
    search?: string
    sort_by?: string
    sort_order?: 'asc' | 'desc'
  },
  options?: {
    signal?: AbortSignal
  }
): Promise<BasePaginationResponse<AnnouncementUserReadStatus>> {
  const { data } = await apiClient.get<BasePaginationResponse<AnnouncementUserReadStatus>>(
    `/admin/announcements/${id}/read-status`,
    {
      params: { page, page_size: pageSize, ...filters },
      signal: options?.signal
    }
  )
  return data
}

export async function uploadImage(
  data: string,
  options?: { signal?: AbortSignal }
): Promise<AnnouncementImage> {
  const response = await apiClient.post<AnnouncementImage>(
    '/admin/announcements/images',
    { data },
    { signal: options?.signal }
  )
  return response.data
}

export async function getImage(
  id: number,
  options?: { signal?: AbortSignal }
): Promise<Blob> {
  const { data } = await apiClient.get<Blob>(`/admin/announcements/images/${id}`, {
    responseType: 'blob',
    signal: options?.signal
  })
  return data
}

export async function getReaders(
  id: number,
  page: number = 1,
  pageSize: number = 20,
  filters?: {
    filter?: '' | 'read' | 'unread'
    search?: string
    sort_by?: string
    sort_order?: 'asc' | 'desc'
  },
  options?: {
    signal?: AbortSignal
  }
): Promise<AnnouncementReadersResponse> {
  const { data } = await apiClient.get<AnnouncementReadersResponse>(
    `/admin/announcements/${id}/readers`,
    {
      params: { page, page_size: pageSize, ...filters },
      signal: options?.signal
    }
  )
  return data
}

const announcementsAPI = {
  list,
  getById,
  create,
  update,
  delete: deleteAnnouncement,
  getReadStatus,
  uploadImage,
  getImage,
  getReaders
}

export default announcementsAPI
