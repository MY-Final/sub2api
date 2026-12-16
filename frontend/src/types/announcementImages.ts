import type {
  Announcement,
  CreateAnnouncementRequest,
  UpdateAnnouncementRequest,
  UserAnnouncement
} from '@/types'

export const ANNOUNCEMENT_IMAGE_MAX_COUNT = 9
export const ANNOUNCEMENT_IMAGE_MAX_BYTES = 5 * 1024 * 1024
export const ANNOUNCEMENT_IMAGE_ACCEPT = 'image/png,image/jpeg'

export interface AnnouncementImage {
  id: number
  content_type: string
  size: number
  width: number
  height: number
  created_at: string
}

export interface AnnouncementWithImages extends Announcement {
  images?: AnnouncementImage[]
  image_ids?: number[]
}

export interface UserAnnouncementWithImages extends UserAnnouncement {
  images?: AnnouncementImage[]
}

export interface CreateAnnouncementWithImagesRequest extends CreateAnnouncementRequest {
  image_ids?: number[]
}

export interface UpdateAnnouncementWithImagesRequest extends UpdateAnnouncementRequest {
  image_ids?: number[]
}

export interface AnnouncementReader {
  id: number
  user_id: number
  email?: string
  username: string
  balance?: number
  read_at?: string | null
}

export interface AnnouncementReadersResponse {
  items: AnnouncementReader[]
  read: number
  read_count?: number
  unread_count?: number
  total: number
  audience_total?: number
  filtered_total?: number
  page: number
  page_size: number
  pages: number
}
