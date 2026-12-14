<script setup>
// ============================================================
// ImageViewer.vue —— 全站图片查看器弹窗（挂在 App.vue，只渲染一次）
//
// 点任意图片 → openImageViewer(...) 打开本窗口：
//   · 放大 / 缩小（工具栏按钮、滚轮、+ / - 键），1:1 复位
//   · 下载当前图片（先 fetch 成 blob 再存；跨域取不到时退回新窗口打开）
//   · 多图时左右切换（按钮 / 方向键）
//   · Esc、点遮罩或右上角关闭
// ============================================================
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useToast } from '../composables/useToast'
import { closeImageViewer, imageViewer, setImageViewerIndex } from '../composables/useImageViewer'

const { toast } = useToast()

const MIN_SCALE = 0.5
const MAX_SCALE = 5
const STEP = 0.25

const scale = ref(1)
let prevOverflow = ''

const images = computed(() => imageViewer.images || [])
const current = computed(() => images.value[imageViewer.index] || '')
const hasMultiple = computed(() => images.value.length > 1)
const percent = computed(() => Math.round(scale.value * 100))

function zoomIn() {
  scale.value = Math.min(MAX_SCALE, Math.round((scale.value + STEP) * 100) / 100)
}
function zoomOut() {
  scale.value = Math.max(MIN_SCALE, Math.round((scale.value - STEP) * 100) / 100)
}
function resetZoom() {
  scale.value = 1
}
function go(step) {
  if (!hasMultiple.value) return
  setImageViewerIndex(imageViewer.index + step)
}

function onWheel(e) {
  if (e.deltaY < 0) zoomIn()
  else zoomOut()
}

function onKey(e) {
  if (!imageViewer.open) return
  if (e.key === 'Escape') closeImageViewer()
  else if (e.key === '+' || e.key === '=') zoomIn()
  else if (e.key === '-') zoomOut()
  else if (e.key === '0') resetZoom()
  else if (e.key === 'ArrowLeft') go(-1)
  else if (e.key === 'ArrowRight') go(1)
}

// 取文件名（去掉查询串）
function fileNameOf(src) {
  const raw = String(src || '').split('?')[0].split('#')[0].split('/').pop() || 'image'
  try {
    return decodeURIComponent(raw)
  } catch {
    return raw
  }
}

async function download() {
  const src = current.value
  if (!src) return
  const name = fileNameOf(src)
  try {
    const res = await fetch(src, { credentials: 'include' })
    if (!res.ok) throw new Error('fetch failed')
    const blob = await res.blob()
    const url = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = name
    document.body.appendChild(a)
    a.click()
    a.remove()
    setTimeout(() => URL.revokeObjectURL(url), 10000)
  } catch {
    // 跨域 / 取不到 blob：在新窗口打开，浏览器里右键另存为
    const a = document.createElement('a')
    a.href = src
    a.download = name
    a.target = '_blank'
    a.rel = 'noopener'
    document.body.appendChild(a)
    a.click()
    a.remove()
    toast.info('已在新窗口打开图片，可右键「图片另存为」')
  }
}

watch(
  () => imageViewer.open,
  (open) => {
    if (open) {
      scale.value = 1
      prevOverflow = document.body.style.overflow
      document.body.style.overflow = 'hidden'
    } else {
      document.body.style.overflow = prevOverflow || ''
    }
  }
)
watch(
  () => imageViewer.index,
  () => {
    scale.value = 1
  }
)

onMounted(() => window.addEventListener('keydown', onKey))
onBeforeUnmount(() => {
  window.removeEventListener('keydown', onKey)
  document.body.style.overflow = prevOverflow || ''
})
</script>

<template>
  <Teleport to="body">
    <Transition name="iv-fade">
      <div v-if="imageViewer.open && current" class="iv-mask" @click.self="closeImageViewer">
        <div class="iv-window" role="dialog" aria-modal="true" aria-label="图片查看器" @click.stop>
          <div class="iv-bar">
            <span class="iv-title">
              {{ hasMultiple ? `${imageViewer.index + 1} / ${images.length}` : '查看图片' }}
            </span>
            <div class="iv-tools">
              <button class="iv-btn" type="button" title="缩小 (-)" @click="zoomOut">−</button>
              <span class="iv-pct">{{ percent }}%</span>
              <button class="iv-btn" type="button" title="放大 (+)" @click="zoomIn">+</button>
              <button class="iv-btn iv-text-btn" type="button" title="恢复 100%" @click="resetZoom">1:1</button>
              <button class="iv-btn iv-text-btn iv-download" type="button" title="下载图片" @click="download">
                下载
              </button>
              <button class="iv-btn iv-close" type="button" title="关闭 (Esc)" @click="closeImageViewer">✕</button>
            </div>
          </div>

          <div class="iv-stage" @wheel.prevent="onWheel">
            <button
              v-if="hasMultiple"
              class="iv-nav iv-prev"
              type="button"
              title="上一张 (←)"
              @click="go(-1)"
            >
              ‹
            </button>
            <img
              :src="current"
              :style="{ transform: `scale(${scale})` }"
              alt=""
              draggable="false"
            />
            <button
              v-if="hasMultiple"
              class="iv-nav iv-next"
              type="button"
              title="下一张 (→)"
              @click="go(1)"
            >
              ›
            </button>
          </div>
        </div>
      </div>
    </Transition>
  </Teleport>
</template>

<style scoped>
.iv-mask {
  position: fixed;
  inset: 0;
  z-index: 500;
  display: grid;
  place-items: center;
  padding: 24px;
  background: rgba(8, 12, 20, 0.72);
  backdrop-filter: blur(6px);
  -webkit-backdrop-filter: blur(6px);
}
.iv-window {
  display: flex;
  flex-direction: column;
  width: min(1000px, 94vw);
  height: min(760px, 88vh);
  overflow: hidden;
  background: var(--card);
  border: 1px solid var(--glass-border);
  border-radius: 16px;
  box-shadow: 0 24px 70px rgba(0, 0, 0, 0.5);
}
.iv-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 10px 14px;
  border-bottom: 1px solid var(--border);
  flex-shrink: 0;
}
.iv-title {
  font-family: var(--font-mono);
  font-size: 13px;
  color: var(--text-dim);
  white-space: nowrap;
}
.iv-tools {
  display: flex;
  align-items: center;
  gap: 6px;
  flex-wrap: wrap;
  justify-content: flex-end;
}
.iv-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-width: 32px;
  height: 32px;
  padding: 0 8px;
  border: 1px solid var(--border);
  border-radius: 9px;
  background: transparent;
  color: var(--text);
  font-size: 14px;
  line-height: 1;
  cursor: pointer;
  transition: background 0.18s ease, color 0.18s ease, border-color 0.18s ease;
}
.iv-btn:hover {
  background: var(--accent-soft);
  color: var(--accent-ink);
  border-color: color-mix(in srgb, var(--accent) 36%, var(--border));
}
.iv-text-btn {
  padding: 0 12px;
  font-size: 13px;
}
.iv-download {
  color: var(--accent-ink);
  border-color: color-mix(in srgb, var(--accent) 40%, var(--border));
}
.iv-close:hover {
  background: rgba(229, 72, 77, 0.12);
  color: #e5484d;
  border-color: rgba(229, 72, 77, 0.4);
}
.iv-pct {
  min-width: 46px;
  text-align: center;
  font-family: var(--font-mono);
  font-size: 12.5px;
  color: var(--text-dim);
}
.iv-stage {
  position: relative;
  flex: 1;
  min-height: 0;
  display: flex;
  align-items: center;
  justify-content: center;
  overflow: hidden;
  background: var(--bg-alt);
}
.iv-stage img {
  max-width: 100%;
  max-height: 100%;
  object-fit: contain;
  transition: transform 0.14s ease;
  transform-origin: center center;
  user-select: none;
  cursor: zoom-in;
}
.iv-nav {
  position: absolute;
  top: 50%;
  transform: translateY(-50%);
  width: 40px;
  height: 40px;
  border: 1px solid var(--border);
  border-radius: 50%;
  background: color-mix(in srgb, var(--card) 82%, transparent);
  color: var(--text);
  font-size: 26px;
  line-height: 1;
  cursor: pointer;
  display: grid;
  place-items: center;
  transition: background 0.18s ease, color 0.18s ease;
}
.iv-nav:hover {
  background: var(--accent-fill);
  color: var(--on-accent);
  border-color: var(--accent-fill);
}
.iv-prev { left: 14px; }
.iv-next { right: 14px; }

.iv-fade-enter-active,
.iv-fade-leave-active { transition: opacity 0.18s ease; }
.iv-fade-enter-from,
.iv-fade-leave-to { opacity: 0; }

@media (max-width: 640px) {
  .iv-mask { padding: 10px; }
  .iv-window { height: min(760px, 92vh); }
  .iv-bar { padding: 8px 10px; }
  .iv-title { display: none; }
  .iv-nav { width: 34px; height: 34px; }
}
</style>
