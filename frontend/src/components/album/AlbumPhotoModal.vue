<script setup>
// ============================================================
// AlbumPhotoModal.vue —— 站长按组上传照片弹窗
//   · 顶部填写「这组照片的描述」（类似说说，按组展示）与共享拍摄/记录时间；
//   · 支持一次多选图片，每张图片可单独命名（可选）。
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
const groupDesc = ref('')
const takenAt = ref('')
const items = ref([]) // [{ url, name, uploading }]
const saving = ref(false)

function nowLocalInput() {
  const d = new Date()
  const p = (n) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${p(d.getMonth() + 1)}-${p(d.getDate())}T${p(d.getHours())}:${p(d.getMinutes())}`
}

watch(
  () => props.open,
  (v) => {
    if (v) {
      groupDesc.value = ''
      takenAt.value = nowLocalInput()
      items.value = []
    }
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
  for (const f of files) {
    if (!f.type.startsWith('image/')) {
      toast.error(`${f.name} 不是图片文件`)
      continue
    }
    const slot = { url: '', name: '', uploading: true }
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
    const payload = {
      description: groupDesc.value.trim(),
      takenAt: takenAt.value,
      photos: items.value.map((x) => ({
        url: x.url,
        name: x.name.trim()
      }))
    }
    await api.adminAddAlbumPhotos(props.albumId, payload)
    toast.success(`已上传一组 ${payload.photos.length} 张照片`)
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
        <h3>上传一组照片 · {{ albumTitle }}</h3>

        <!-- 整组描述（按组显示，类似说说） -->
        <label class="m-field">
          <span>这组照片的描述（按组显示，可留空）</span>
          <textarea
            v-model="groupDesc"
            rows="3"
            maxlength="1000"
            placeholder="记录这一刻的故事或心情，类似说说展示在这组照片上方…"
          />
        </label>

        <div class="up-meta-row">
          <label class="up-time">
            <span>拍摄 / 记录时间</span>
            <input v-model="takenAt" type="datetime-local" />
          </label>
          <button class="btn-sm ghost" type="button" @click="pickFiles">
            ＋ 添加图片
          </button>
          <input ref="fileInput" type="file" accept="image/*" multiple hidden @change="onFiles" />
        </div>

        <div v-if="!items.length" class="up-drop" @click="pickFiles">
          <svg viewBox="0 0 24 24" width="22" height="22" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round">
            <rect x="3" y="4" width="18" height="16" rx="3" />
            <circle cx="8.5" cy="9.5" r="1.5" />
            <path d="M21 16l-5-5-6 6" />
          </svg>
          <span>点击选择图片（支持多选，单张 ≤ 10MB）</span>
        </div>

        <div v-else class="up-list">
          <div v-for="(it, i) in items" :key="i" class="up-item">
            <div class="up-thumb">
              <img v-if="it.url" :src="it.url" alt="" />
              <span v-else class="up-loading">上传中…</span>
            </div>
            <div class="up-fields">
              <input
                v-model="it.name"
                type="text"
                maxlength="120"
                :placeholder="`为第 ${i + 1} 张图片单独命名（可选）`"
              />
              <button class="up-del" type="button" @click="removeItem(i)">移除</button>
            </div>
          </div>
        </div>

        <div class="up-foot">
          <button class="btn-sm ghost" type="button" @click="emit('close')">取消</button>
          <button class="btn-sm" type="button" :disabled="!canSubmit" @click="submit">
            {{ saving ? '发布中…' : `确认上传 (${items.length})` }}
          </button>
        </div>
      </div>
    </div>
  </transition>
</template>

<style scoped>
.upload-modal { max-width: 580px; }

.up-meta-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  flex-wrap: wrap;
  margin-bottom: 12px;
}
.up-time {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  font-size: 12.5px;
  color: var(--text-dim);
}
.up-time input {
  padding: 5px 9px;
  border: 1px solid var(--border);
  border-radius: 8px;
  background: var(--bg);
  color: var(--text);
  font-family: var(--font-mono);
  font-size: 12px;
  outline: none;
}
.up-time input:focus { border-color: var(--accent); }

.up-drop {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 8px;
  padding: 24px 16px;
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
  display: flex;
  flex-direction: column;
  gap: 8px;
  max-height: 36vh;
  overflow-y: auto;
  padding-right: 4px;
}
.up-item {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 8px 10px;
  border: 1px solid var(--border);
  border-radius: 11px;
  background: var(--bg);
}
.up-thumb {
  width: 56px;
  height: 56px;
  flex-shrink: 0;
  border-radius: 8px;
  overflow: hidden;
  background: var(--bg-alt);
  display: flex;
  align-items: center;
  justify-content: center;
}
.up-thumb img { width: 100%; height: 100%; object-fit: cover; display: block; }
.up-loading { font-size: 11px; color: var(--text-dim); }

.up-fields {
  flex: 1;
  min-width: 0;
  display: flex;
  align-items: center;
  gap: 8px;
}
.up-fields > input {
  flex: 1;
  min-width: 0;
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

.up-del {
  flex-shrink: 0;
  border: none;
  background: transparent;
  color: #e5484d;
  font-size: 12px;
  cursor: pointer;
  padding: 5px 8px;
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
