import { createElement } from 'react'
import '@google/model-viewer'
import styles from './AccountPages.module.css'

type Props = {
  src: string
  alt: string
}

export default function ModelPreview({ src, alt }: Props) {
  // Импорт выше регистрирует <model-viewer> в браузере.
  return createElement('model-viewer', {
    src, // URL GLB-файла.
    alt, // Текстовое описание модели.
    className: styles.modelPreview,
    'camera-controls': true, // Включаем вращение и приближение.
    'touch-action': 'pan-y', // Сохраняем вертикальную прокрутку на телефоне.
  })
}