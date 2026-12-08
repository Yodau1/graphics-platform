export type User = {
  id: string
  name: string
  email: string
  role: 'user' | 'author' | 'admin'
  is_active: boolean
  version: number
}

export type FavoriteResource = {
  id: string
  title: string
  available: boolean
}

export type Category = { id: string; name: string; version: number }

export type Tag = { id: string; name: string; version: number }

export type Resource = {
  id: string
  author_id: string
  title: string
  description: string
  tag_ids?: string[]
  category_id: string
  status: 'draft' | 'pending' | 'published' | 'rejected' | 'hidden' | 'archived'
  version: number
}

export type FileKind = 'original' | 'image' | 'preview_3d'

export type ResourceFile = {
  id: string
  kind: FileKind
  original_name: string
  format: string
  size_bytes: number
}

export type Review = {
  decision: 'approved' | 'rejected'
  comment: string
  reviewed_version: number
}

export const roleLabels: Record<User['role'], string> = {
  user: 'Пользователь',
  author: 'Автор',
  admin: 'Администратор',
}
