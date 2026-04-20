import { useRef } from 'react'
import {
  DndContext,
  PointerSensor,
  closestCenter,
  useSensor,
  useSensors,
  type DragEndEvent,
} from '@dnd-kit/core'
import {
  SortableContext,
  arrayMove,
  horizontalListSortingStrategy,
  useSortable,
} from '@dnd-kit/sortable'
import { CSS } from '@dnd-kit/utilities'

interface Props {
  urls: string[]
  uploading: boolean
  saving: boolean
  error: string | null
  onUpload: (file: File) => void
  onReorder: (urls: string[]) => void
  onSaveOrder: (urls: string[]) => void
  onRemove: (url: string) => void
}

export function ImageManager(props: Props) {
  const { urls, uploading, saving, error, onUpload, onReorder, onSaveOrder, onRemove } = props
  const fileInput = useRef<HTMLInputElement>(null)

  const sensors = useSensors(
    useSensor(PointerSensor, { activationConstraint: { distance: 5 } }),
  )

  function handleDragEnd(e: DragEndEvent) {
    const { active, over } = e
    if (!over || active.id === over.id) return
    const from = urls.indexOf(String(active.id))
    const to = urls.indexOf(String(over.id))
    if (from === -1 || to === -1) return
    onReorder(arrayMove(urls, from, to))
  }

  return (
    <div className="image-manager">
      <div className="image-manager__controls">
        <input
          ref={fileInput}
          type="file"
          accept="image/jpeg,image/png,image/webp"
          style={{ display: 'none' }}
          onChange={(e) => {
            const f = e.target.files?.[0]
            if (f) onUpload(f)
            if (fileInput.current) fileInput.current.value = ''
          }}
        />
        <button type="button" onClick={() => fileInput.current?.click()} disabled={uploading}>
          {uploading ? 'Загружаем…' : 'Добавить картинку'}
        </button>
        <button
          type="button"
          onClick={() => onSaveOrder(urls)}
          disabled={saving || urls.length === 0}
        >
          {saving ? 'Сохраняем…' : 'Сохранить порядок'}
        </button>
      </div>

      {error && <p className="error">{error}</p>}

      {urls.length === 0 ? (
        <p className="hint">У товара пока нет картинок.</p>
      ) : (
        <DndContext sensors={sensors} collisionDetection={closestCenter} onDragEnd={handleDragEnd}>
          <SortableContext items={urls} strategy={horizontalListSortingStrategy}>
            <div className="image-manager__row">
              {urls.map((u) => (
                <SortableImage key={u} url={u} onRemove={() => onRemove(u)} />
              ))}
            </div>
          </SortableContext>
        </DndContext>
      )}
    </div>
  )
}

function SortableImage({ url, onRemove }: { url: string; onRemove: () => void }) {
  const { attributes, listeners, setNodeRef, transform, transition, isDragging } = useSortable({
    id: url,
  })
  const style = {
    transform: CSS.Transform.toString(transform),
    transition,
    opacity: isDragging ? 0.5 : 1,
  }
  return (
    <div ref={setNodeRef} style={style} className="image-manager__item">
      <img src={url} alt="" draggable={false} />
      <div className="image-manager__item-controls">
        <button
          type="button"
          className="image-manager__drag"
          {...attributes}
          {...listeners}
          aria-label="Перетащить"
        >
          ⠿
        </button>
        <button
          type="button"
          className="image-manager__remove"
          onClick={onRemove}
          aria-label="Удалить"
        >
          ×
        </button>
      </div>
    </div>
  )
}
