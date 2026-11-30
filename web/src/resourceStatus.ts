const statusLabels: Record<string, string> = {
  draft: 'Черновик',
  pending: 'На проверке',
  published: 'Опубликована',
  rejected: 'Отклонена',
  hidden: 'Скрыта',
  archived: 'В архиве',
}

export function resourceStatusLabel(status: string) {
  // Для нового статуса без подписи показываем значение из Go.
  return statusLabels[status] ?? status
}