<script setup>
// ============================================================
// AlbumPhotoModal.vue —— 站长上传照片弹窗（支持批量选图、填写每张照片的描述与拍摄时间）
// ============================================================
import { computed, ref, watch } from 'vue'
import { api } from '../../api'
import { useToast } from '../../composables/useToast'

const props = defineProps({
  open: { type: Boolean, default: false },
  albumId: { type: Number, default: 0 },
  albumTitle: { type: String, default: '' }
})
const emit = defineEmits(['close', 'uploaded'])

const { toast } = useToast()
const fileInput = ref(null)
const items = ref([]) // [{ url, caption, takenAt, uploading }]
const saving = ref(false)

function nowLocalInput() {
  const d = new Date()
  const p = (n) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${p(d.getMonth() + 1)}-${p(d.getDate())}T${p(d.getHours())}:${p(d.getMinutes())}`
}

watch(
  () => props.open,
  (v) => {
    if (v) items.value = []
  }
)

const canSubmit = computed(() => {
  if (saving.value || !items.value.length) return false
  return items.value.every((x) => !x.uploading && x.url)
})

function pickFiles() {
  fileInput.value && fileInput.value.click()
}

async function onFiles(e) {
  const files = [...(e.target.files || [])]
  e.target.value = ''
  const defaultTime = nowLocalInput()
  for (const f of files) {
    if (!f.type.startsWith('image/')) {
      toast.error(`${f.name} 不是图片文件`)
      continue
    }
    const slot = { url: '', caption: '', takenAt: defaultTime, uploading: true }
    items.value.push(slot)
    try {
      const r = await api.uploadImage(f)
      slot.url = r.url
      slot.uploading = false
    } catch (err) {
      items.value = items.value.filter((x) => x !== slot)
      toast.error(err.message || '图片上传失败')
    }
  }
}

function removeItem(i) {
  items.value.splice(i, 1)
}

async function submit() {
  if (!canSubmit.value) return
  saving.value = true
  try {
    const payload = items.value.map((x) => ({
      url: x.url,
      caption: x.caption.trim(),
      takenAt: x.takenAt
    }))
    await api.adminAddAlbumPhotos(props.albumId, payload)
    toast.success(`已上传 ${payload.length} 张照片`)
    emit('uploaded')
    emit('close')
  } catch (e) {
    toast.error(e.message || '保存失败')
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <transition name="fade">
    <div v-if="open" class="modal-mask" @click.self="emit('close')">
      <div class="modal-card upload-modal">
        <button class="modal-close" type="button" @click="emit('close')">✕</button>
        <h3>上传照片 · {{ albumTitle }}</h3>

        <div class="up-drop" @click="pickFiles">
          <input ref="fileInput" type="file" accept="image/*" multiple hidden @change="onFiles" />
          <svg viewBox="0 0 24 24" width="24" height="24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round">
            <rect x="3" y="4" width="18" height="16" rx="3" />
            <circle cx="8.5" cy="9.5" r="1.5" />
            <path d="M21 16l-5-5-6 6" />
          </svg>
          <span>点击选择图片（支持多选，单张 ≤ 10MB）</span>
        </div>

        <div v-if="items.length" class="up-list">
          <div v-for="(it, i) in items" :key="i" class="up-item">
            <div class="up-thumb">
              <img v-if="it.url" :src="it.url" alt="" />
              <span v-else class="up-loading">上传中…</span>
            </div>
            <div class="up-fields">
              <input
                v-model="it.caption"
                type="text"
                maxlength="500"
                placeholder="写一句这张照片的描述（显示在照片上方，可留空）"
              />
              <div class="up-row">
                <label class="up-time">
                  <span>时间</span>
                  <input v-model="it.takenAt" type="datetime-local" />
                </label>
                <button class="up-del" type="button" @click="removeItem(i)">移除</button>
              </div>
            </div>
          </div>
        </div>

        <div class="up-foot">
          <button class="btn-sm ghost" type="button" @click="emit('close')">取消</button>
          <button class="btn-sm" type="button" :disabled="!canSubmit" @click="submit">
            {{ saving ? '保存中…' : `确认上传 (${items.length})` }}
          </button>
        </div>
      </div>
    </div>
  </transition>
</template>

<style scoped>
.upload-modal { max-width: 580px; }
.up-drop {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 8px;
  padding: 22px 16px;
  border: 1.5px dashed color-mix(in srgb, var(--accent) 45%, var(--border));
  border-radius: 12px;
  background: var(--accent-soft);
  color: var(--accent-ink);
  font-size: 13.5px;
  cursor: pointer;
  transition: background 0.18s ease, border-color 0.18s ease;
}
.up-drop:hover {
  border-color: var(--accent);
  background: color-mix(in srgb, var(--accent) 14%, transparent);
}

.up-list {
  margin-top: 14px;
  display: flex;
  flex-direction: column;
  gap: 10px;
  max-height: 44vh;
  overflow-y: auto;
  padding-right: 4px;
}
.up-item {
  display: flex;
  gap: 12px;
  padding: 10px;
  border: 1px solid var(--border);
  border-radius: 12px;
  background: var(--bg);
}
.up-thumb {
  width: 72px;
  height: 72px;
  flex-shrink: 0;
  border-radius: 9px;
  overflow: hidden;
  background: var(--bg-alt);
  display: flex;
  align-items: center;
  justify-content: center;
}
.up-thumb img { width: 100%; height: 100%; object-fit: cover; display: block; }
.up-loading { font-size: 11px; color: var(--text-dim); }

.up-fields { flex: 1; min-width: 0; display: flex; flex-direction: column; gap: 8px; }
.up-fields > input {
  width: 100%;
  padding: 7px 10px;
  border: 1px solid var(--border);
  border-radius: 8px;
  background: var(--card);
  color: var(--text);
  font-size: 13.5px;
  font-family: inherit;
  outline: none;
}
.up-fields > input:focus { border-color: var(--accent); }

.up-row { display: flex; align-items: center; justify-content: space-between; gap: 8px; flex-wrap: wrap; }
.up-time {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  font-size: 12px;
  color: var(--text-dim);
}
.up-time input {
  padding: 4px 8px;
  border: 1px solid var(--border);
  border-radius: 7px;
  background: var(--card);
  color: var(--text);
  font-family: var(--font-mono);
  font-size: 12px;
  outline: none;
}
.up-del {
  border: none;
  background: transparent;
  color: #e5484d;
  font-size: 12px;
  cursor: pointer;
  padding: 4px 8px;
  border-radius: 6px;
}
.up-del:hover { background: rgba(229, 72, 77, 0.1); }

.up-foot {
  margin-top: 18px;
  display: flex;
  justify-content: flex-end;
  gap: 10px;
}
</style>
