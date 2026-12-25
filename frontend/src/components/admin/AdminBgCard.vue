<script setup>
// ============================================================
// AdminBgCard.vue —— 后台「一张背景图」的通用设置卡片
//
// 首页背景图与文章页背景图除了标题、说明和保存接口以外完全一样，
// 所以抽成一个组件复用：填地址 / 上传裁剪 → 清除 → 应用（预览走小窗，不占版面）。
//
// 父组件通过 saveFn 把「保存到哪个设置项」传进来（api.saveHomeBg / api.savePostBg），
// 保存成功后 emit('saved', 新地址)，父组件据此同步更新 useSite 里的值，
// 这样在同一浏览器里切到前台立刻就能看到新背景，不用刷新。
// ============================================================

import { computed, ref, watch } from 'vue'
import { api } from '../../api'
import { useToast } from '../../composables/useToast'
import ImageUrlField from './ImageUrlField.vue'

const props = defineProps({
  title: { type: String, required: true },
  desc: { type: String, default: '' },
  current: { type: String, default: '' }, // 已保存的地址
  saveFn: { type: Function, required: true }, // (url) => Promise<{...}>
  emptyText: { type: String, default: '未设置背景（使用默认纯色网格背景）' },
  placeholder: { type: String, default: 'https://… 或 /uploads/xxx.jpg' }
})
const emit = defineEmits(['saved'])

const { toast } = useToast()

const input = ref(props.current)
const saving = ref(false)
const bgAspect = computed(() => {
  const w = typeof window !== 'undefined' ? window.innerWidth : 1440
  const h = typeof window !== 'undefined' ? window.innerHeight : 900
  return Math.min(2.4, Math.max(1, w / Math.max(h, 1)))
})

// 外部（例如重新拉设置）改了 current，输入框跟着走
watch(
  () => props.current,
  (v) => {
    input.value = v || ''
  }
)

async function save() {
  const v = input.value.trim()
  if (v && !/^(https?:\/\/|\/)/.test(v)) {
    return toast.error('仅支持 http(s):// 或站内 /uploads 路径')
  }
  saving.value = true
  try {
    const d = await props.saveFn(v)
    const saved = (d && (d.homeBg ?? d.postBg)) ?? v
    input.value = saved || ''
    emit('saved', saved || '')
    toast.success(saved ? '背景图已应用' : '已清除背景图')
  } catch (err) {
    toast.error(err.message)
  } finally {
    saving.value = false
  }
}

function clear() {
  input.value = ''
}
</script>

<template>
  <div class="adm-card bg-card">
    <div class="adm-card-head">
      <div class="adm-card-title">
        <h3><span class="card-bar"></span>{{ title }}</h3>
        <p v-html="desc"></p>
      </div>
      <span class="bg-status" :class="{ on: !!current }">
        <i class="adm-dot" :class="{ on: !!current }"></i>{{ current ? '已应用' : '默认' }}
      </span>
    </div>

    <div class="adm-card-body">
      <!-- 紧凑视觉预览条：一眼看清当前背景效果 -->
      <div class="bg-thumb" :class="{ empty: !input }">
        <img v-if="input" :src="input" :alt="title" />
        <div v-else class="bg-thumb-empty">
          <svg viewBox="0 0 24 24" width="22" height="22" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round"><rect x="3" y="4" width="18" height="16" rx="3" /><circle cx="8.5" cy="9.5" r="1.5" /><path d="M21 16l-5-5-6 6" /></svg>
          <span>{{ emptyText }}</span>
        </div>
      </div>

      <ImageUrlField
        v-model="input"
        :aspect="bgAspect"
        :out-width="1920"
        :crop-title="`裁剪${title}`"
        :crop-note="`裁剪框比例 ${bgAspect.toFixed(2)} : 1 取自你当前窗口的宽高比。`"
        placeholder="/uploads/xxx.jpg 或 https://…"
      />
    </div>

    <div class="adm-card-foot">
      <span class="adm-hint">支持本地上传裁剪或外链图片</span>
      <div class="btns">
        <button class="btn-sm ghost" :disabled="!input" @click="clear">清除</button>
        <button class="btn-sm" :disabled="saving || input === current" @click="save">
          {{ saving ? '保存中…' : '应用背景' }}
        </button>
      </div>
    </div>
  </div>
</template>

<style scoped>
.bg-card .adm-card-head {
  align-items: center;
  justify-content: space-between;
}
.bg-card h3 {
  display: flex;
  align-items: center;
  gap: 8px;
}
.card-bar {
  width: 3px;
  height: 14px;
  border-radius: 999px;
  background: var(--adm-blue);
  flex-shrink: 0;
}
.bg-status {
  display: inline-flex;
  align-items: center;
  font-size: 12px;
  color: var(--adm-muted);
  background: var(--adm-bg);
  border: 1px solid var(--adm-border);
  padding: 3px 10px;
  border-radius: 999px;
  white-space: nowrap;
  flex-shrink: 0;
}
.bg-status.on {
  color: var(--adm-blue);
  background: var(--adm-blue-soft);
  border-color: color-mix(in srgb, var(--adm-blue) 24%, transparent);
}
.bg-thumb {
  width: 100%;
  height: 142px;
  border-radius: 10px;
  overflow: hidden;
  border: 1px solid var(--adm-border);
  background: var(--adm-bg);
  margin-bottom: 14px;
}
.bg-thumb img {
  width: 100%;
  height: 100%;
  object-fit: cover;
  display: block;
}
.bg-thumb-empty {
  width: 100%;
  height: 100%;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 6px;
  color: var(--adm-muted);
  font-size: 12.5px;
}
</style>
