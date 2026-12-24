<script setup>
// ============================================================
// AlbumLightbox.vue —— 相册大图预览灯箱（支持键盘左右切图 / Esc 关闭 / 点赞）
// ============================================================
import { computed, onBeforeUnmount, onMounted } from 'vue'

const props = defineProps({
  photos: { type: Array, default: () => [] },
  index: { type: Number, default: -1 }
})
const emit = defineEmits(['close', 'change', 'like'])

const photo = computed(() => (props.index >= 0 && props.index < props.photos.length ? props.photos[props.index] : null))
const hasPrev = computed(() => props.index > 0)
const hasNext = computed(() => props.index >= 0 && props.index < props.photos.length - 1)

function prev() {
  if (hasPrev.value) emit('change', props.index - 1)
}
function next() {
  if (hasNext.value) emit('change', props.index + 1)
}
function onKey(e) {
  if (!photo.value) return
  if (e.key === 'Escape') emit('close')
  else if (e.key === 'ArrowLeft') prev()
  else if (e.key === 'ArrowRight') next()
}

function fmtTime(s) {
  if (!s) return ''
  const d = new Date(s)
  if (Number.isNaN(d.getTime())) return ''
  const p = (n) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${p(d.getMonth() + 1)}-${p(d.getDate())} ${p(d.getHours())}:${p(d.getMinutes())}`
}

onMounted(() => window.addEventListener('keydown', onKey))
onBeforeUnmount(() => window.removeEventListener('keydown', onKey))
</script>

<template>
  <transition name="fade">
    <div v-if="photo" class="lb-mask" @click.self="emit('close')">
      <button class="lb-close" type="button" aria-label="关闭" @click="emit('close')">✕</button>

      <button v-if="hasPrev" class="lb-nav lb-prev" type="button" aria-label="上一张" @click="prev">‹</button>
      <button v-if="hasNext" class="lb-nav lb-next" type="button" aria-label="下一张" @click="next">›</button>

      <div class="lb-stage" @click.self="emit('close')">
        <img class="lb-img" :src="photo.url" :alt="photo.name || photo.caption || '相册照片'" />
        <div class="lb-bar">
          <div class="lb-info">
            <p v-if="photo.name || photo.caption" class="lb-cap">{{ photo.name || photo.caption }}</p>
            <span class="lb-meta">{{ fmtTime(photo.takenAt) }} · {{ index + 1 }} / {{ photos.length }}</span>
          </div>
          <button
            class="lb-like"
            :class="{ on: photo.liked }"
            type="button"
            @click="emit('like', photo)"
          >
            <svg viewBox="0 0 24 24" width="16" height="16" :fill="photo.liked ? 'currentColor' : 'none'" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
              <path d="M20.8 4.6a5.5 5.5 0 0 0-7.8 0L12 5.7l-1-1.1a5.5 5.5 0 0 0-7.8 7.8l1 1.1L12 21.3l7.8-7.8 1-1.1a5.5 5.5 0 0 0 0-7.8z" />
            </svg>
            <span>{{ photo.likes || 0 }}</span>
          </button>
        </div>
      </div>
    </div>
  </transition>
</template>

<style scoped>
.lb-mask {
  position: fixed;
  inset: 0;
  z-index: 2000;
  background: rgba(10, 14, 22, 0.86);
  backdrop-filter: blur(8px);
  -webkit-backdrop-filter: blur(8px);
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 28px 56px;
}
.lb-close {
  position: fixed;
  top: 18px;
  right: 22px;
  width: 38px;
  height: 38px;
  border: 1px solid rgba(255, 255, 255, 0.22);
  border-radius: 50%;
  background: rgba(255, 255, 255, 0.1);
  color: #fff;
  font-size: 16px;
  cursor: pointer;
  transition: background 0.18s ease;
}
.lb-close:hover { background: rgba(255, 255, 255, 0.22); }

.lb-nav {
  position: fixed;
  top: 50%;
  transform: translateY(-50%);
  width: 42px;
  height: 42px;
  border: 1px solid rgba(255, 255, 255, 0.2);
  border-radius: 50%;
  background: rgba(255, 255, 255, 0.1);
  color: #fff;
  font-size: 24px;
  line-height: 1;
  cursor: pointer;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  transition: background 0.18s ease;
}
.lb-nav:hover { background: rgba(255, 255, 255, 0.24); }
.lb-prev { left: 16px; }
.lb-next { right: 16px; }

.lb-stage {
  max-width: min(1040px, 100%);
  max-height: 100%;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 14px;
}
.lb-img {
  max-width: 100%;
  max-height: calc(100vh - 150px);
  object-fit: contain;
  border-radius: 12px;
  box-shadow: 0 20px 60px rgba(0, 0, 0, 0.45);
}
.lb-bar {
  width: 100%;
  max-width: 760px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  padding: 10px 16px;
  border-radius: 12px;
  background: rgba(255, 255, 255, 0.1);
  border: 1px solid rgba(255, 255, 255, 0.16);
  color: #fff;
}
.lb-info { min-width: 0; display: flex; flex-direction: column; gap: 3px; }
.lb-cap { font-size: 14px; line-height: 1.5; margin: 0; color: #fff; }
.lb-meta { font-family: var(--font-mono); font-size: 12px; color: rgba(255, 255, 255, 0.72); }

.lb-like {
  flex-shrink: 0;
  display: inline-flex;
  align-items: center;
  gap: 6px;
  border: 1px solid rgba(255, 255, 255, 0.24);
  background: rgba(255, 255, 255, 0.1);
  color: #fff;
  border-radius: 999px;
  padding: 6px 14px;
  font-family: var(--font-mono);
  font-size: 13px;
  cursor: pointer;
  transition: all 0.18s ease;
}
.lb-like:hover { background: rgba(255, 255, 255, 0.2); }
.lb-like.on { background: rgba(229, 72, 77, 0.25); border-color: #ff6b81; color: #ff8fa0; }

@media (max-width: 760px) {
  .lb-mask { padding: 16px; }
  .lb-nav { width: 34px; height: 34px; font-size: 20px; }
}
</style>
