// ============================================================
// useImageViewer.js —— 全站共用一个图片查看器
// 任意组件调用 openImageViewer(图片地址数组, 初始下标) 即可，
// 真正的弹窗只由 App.vue 里的 <ImageViewer /> 渲染一次。
// ============================================================
import { reactive } from 'vue'

export const imageViewer = reactive({
  open: false,
  images: [],
  index: 0
})

export function openImageViewer(images, index = 0) {
  const list = (Array.isArray(images) ? images : [images]).filter(Boolean)
  if (!list.length) return
  imageViewer.images = list
  imageViewer.index = Math.max(0, Math.min(index, list.length - 1))
  imageViewer.open = true
}

export function closeImageViewer() {
  imageViewer.open = false
}

export function setImageViewerIndex(index) {
  const n = imageViewer.images.length
  if (!n) return
  imageViewer.index = ((index % n) + n) % n
}

export function useImageViewer() {
  return { imageViewer, openImageViewer, closeImageViewer, setImageViewerIndex }
}
