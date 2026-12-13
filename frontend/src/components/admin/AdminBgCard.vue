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
  icon: { type: String, default: '🖼️' },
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
  <div class="adm-card">
    <div class="adm-card-head">
      <span class="adm-ico" aria-hidden="true">{{ icon }}</span>
      <div class="adm-card-title">
        <h3>{{ title }}</h3>
        <p v-html="desc"></p>
      </div>
    </div>

    <div class="adm-card-body">
      <!-- 只显示地址：点 👁 才在小窗里看效果，不占版面 -->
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
      <span class="adm-hint">
        <i class="adm-dot" :class="{ on: !!current }"></i>{{ current ? '已应用' : emptyText }}
      </span>
      <div class="btns">
        <button class="btn-sm ghost" :disabled="!input" @click="clear">清除</button>
        <button class="btn-sm" :disabled="saving || input === current" @click="save">
          {{ saving ? '保存中…' : '应用背景' }}
        </button>
      </div>
    </div>
  </div>
</template>
