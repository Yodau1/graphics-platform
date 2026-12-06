import type { Tag } from './resourceTypes'
import { useLoad } from './useLoad'

export default function TagPicker({ selected = [] }: { selected?: string[] }) {
  const tags = useLoad<Tag[]>('/tags')
  return (
    <fieldset className="tag-picker">
      <legend>Теги</legend>
      {tags.state === 'loading' && <p role="status">Загружаем теги…</p>}
      {tags.state === 'error' && <p role="alert">Не удалось загрузить теги.</p>}
      {tags.state === 'ready' && <>
        <input type="hidden" name="tags_ready" value="1" />
        {tags.data.length === 0 && <p>Тегов пока нет.</p>}
        <div className="tag-options">
          {tags.data.map((tag) => (
            <label key={tag.id}>
              <input type="checkbox" name="tag_ids" value={tag.id} defaultChecked={selected.includes(tag.id)} />
              {tag.name}
            </label>
          ))}
        </div>
      </>}
    </fieldset>
  )
}
