import { apiClient } from './client'
import { buildApiUrl } from './url'
import type {
  SiteContactEntriesResponse,
  SiteContactEntry,
  SiteFooterConfig,
  SiteFooterConfigInput,
  SiteHeaderNavLink,
  SiteHeaderNavLinksResponse,
  SiteImage,
  SiteImagePurpose,
  SiteSEOConfig,
  SiteSEOConfigInput,
} from '@/types/site'

export async function getPublicContactEntries(
  options?: { signal?: AbortSignal },
): Promise<SiteContactEntriesResponse> {
  const { data } = await apiClient.get<SiteContactEntriesResponse>('/site/contact-entries', {
    signal: options?.signal,
  })
  return data
}

export async function getPublicHeaderLinks(
  options?: { signal?: AbortSignal },
): Promise<SiteHeaderNavLinksResponse> {
  const { data } = await apiClient.get<SiteHeaderNavLinksResponse>('/site/header-links', {
    signal: options?.signal,
  })
  return data
}

export async function getPublicFooter(
  options?: { signal?: AbortSignal },
): Promise<SiteFooterConfig> {
  const { data } = await apiClient.get<SiteFooterConfig>('/site/footer', {
    signal: options?.signal,
  })
  return data
}

export async function getPublicSEO(
  options?: { signal?: AbortSignal },
): Promise<SiteSEOConfig> {
  const { data } = await apiClient.get<SiteSEOConfig>('/site/seo', {
    signal: options?.signal,
  })
  return data
}

export function getPublicSiteImageUrl(imageId: number): string {
  if (!Number.isInteger(imageId) || imageId <= 0) {
    return ''
  }
  return buildApiUrl(`/site/images/${imageId}`)
}

export async function getAdminContactEntries(
  options?: { signal?: AbortSignal },
): Promise<SiteContactEntriesResponse> {
  const { data } = await apiClient.get<SiteContactEntriesResponse>('/admin/site/contact-entries', {
    signal: options?.signal,
  })
  return data
}

export async function saveAdminContactEntries(
  items: SiteContactEntry[],
  options?: { signal?: AbortSignal },
): Promise<SiteContactEntriesResponse> {
  const { data } = await apiClient.put<SiteContactEntriesResponse>(
    '/admin/site/contact-entries',
    { items },
    { signal: options?.signal },
  )
  return data
}

export async function getAdminHeaderLinks(
  options?: { signal?: AbortSignal },
): Promise<SiteHeaderNavLinksResponse> {
  const { data } = await apiClient.get<SiteHeaderNavLinksResponse>('/admin/site/header-links', {
    signal: options?.signal,
  })
  return data
}

export async function saveAdminHeaderLinks(
  items: SiteHeaderNavLink[],
  options?: { signal?: AbortSignal },
): Promise<SiteHeaderNavLinksResponse> {
  const { data } = await apiClient.put<SiteHeaderNavLinksResponse>(
    '/admin/site/header-links',
    { items },
    { signal: options?.signal },
  )
  return data
}

export async function getAdminFooter(
  options?: { signal?: AbortSignal },
): Promise<SiteFooterConfig> {
  const { data } = await apiClient.get<SiteFooterConfig>('/admin/site/footer', {
    signal: options?.signal,
  })
  return data
}

export async function saveAdminFooter(
  config: SiteFooterConfigInput,
  options?: { signal?: AbortSignal },
): Promise<SiteFooterConfig> {
  const { data } = await apiClient.put<SiteFooterConfig>('/admin/site/footer', config, {
    signal: options?.signal,
  })
  return data
}

export async function getAdminSEO(
  options?: { signal?: AbortSignal },
): Promise<SiteSEOConfig> {
  const { data } = await apiClient.get<SiteSEOConfig>('/admin/site/seo', {
    signal: options?.signal,
  })
  return data
}

export async function saveAdminSEO(
  config: SiteSEOConfigInput,
  options?: { signal?: AbortSignal },
): Promise<SiteSEOConfig> {
  const { data } = await apiClient.put<SiteSEOConfig>('/admin/site/seo', config, {
    signal: options?.signal,
  })
  return data
}

export async function uploadSiteImage(
  file: File,
  purpose: SiteImagePurpose,
  options?: { signal?: AbortSignal },
): Promise<SiteImage> {
  const formData = new FormData()
  formData.append('purpose', purpose)
  formData.append('file', file)
  const { data } = await apiClient.post<SiteImage>('/admin/site/images', formData, {
    headers: { 'Content-Type': 'multipart/form-data' },
    signal: options?.signal,
  })
  return data
}

export async function getAdminSiteImageBlob(
  imageId: number,
  options?: { signal?: AbortSignal },
): Promise<Blob> {
  const { data } = await apiClient.get<Blob>(`/admin/site/images/${imageId}`, {
    responseType: 'blob',
    signal: options?.signal,
  })
  return data
}

const siteAPI = {
  getPublicContactEntries,
  getPublicHeaderLinks,
  getPublicFooter,
  getPublicSEO,
  getPublicSiteImageUrl,
  getAdminContactEntries,
  saveAdminContactEntries,
  getAdminHeaderLinks,
  saveAdminHeaderLinks,
  getAdminFooter,
  saveAdminFooter,
  getAdminSEO,
  saveAdminSEO,
  uploadSiteImage,
  getAdminSiteImageBlob,
}

export default siteAPI
