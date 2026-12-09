import { createElement, useCallback, useState } from 'react'
import '@google/model-viewer'
import styles from './AccountPages.module.css'

type Props = {
  src: string
  alt: string
}

export default function ModelPreview({ src, alt }: Props) {
  const [failedSrc, setFailedSrc] = useState<string | null>(null)

  // React передаёт сюда DOM-элемент <model-viewer> после его создания.
  const attachViewer = useCallback((element: HTMLElement | null) => {
    if (!element) return

    // Запоминаем адрес модели, которую не удалось открыть
    const handleError = () => setFailedSrc(src)
    element.addEventListener('error', handleError)

    // React вызовет эту функцию при удалении элемента или смене обработчика.
    return () => element.removeEventListener('error', handleError)
  }, [src])

  if (failedSrc === src) {
    return <p role="alert">Не удалось открыть 3D-превью.</p>
  }

  return createElement('model-viewer', {
    ref: attachViewer,
    src,
    alt,
    className: styles.modelPreview,
    'camera-controls': true,
    'touch-action': 'pan-y',
  })
}