<script setup>
// ============================================================
// AdminSubnav.vue —— 后台页面顶部的吸顶分区导航
// sections: [{ id, label, icon }]；点击平滑滚到对应分区，滚动时自动高亮当前分区。
// 用按钮 + scrollIntoView 而不是 <a href="#id">：避免改动路由 hash。
// ============================================================
import { onBeforeUnmount, onMounted, ref } from 'vue'

const props = defineProps({
  sections: { type: Array, required: true }
})

const active = ref(props.sections[0]?.id || '')
let ticking = false
let lock = 0 // 点击跳转期间暂停滚动高亮，避免高亮在途中来回跳

function go(id) {
  const el = document.getElementById(id)
  if (!el) return
  active.value = id
  lock = Date.now() + 700
  el.scrollIntoView({ behavior: 'smooth', block: 'start' })
}

function spy() {
  if (Date.now() < lock) return
  const line = 140
  let cur = props.sections[0]?.id || ''
  for (const s of props.sections) {
    const el = document.getElementById(s.id)
    if (el && el.getBoundingClientRect().top <= line) cur = s.id
  }
  // 滚到底时最后一个分区可能永远够不到阅读线，直接点亮它
  if (window.innerHeight + window.scrollY >= document.documentElement.scrollHeight - 4) {
    cur = props.sections[props.sections.length - 1]?.id || cur
  }
  active.value = cur
}

function onScroll() {
  if (ticking) return
  ticking = true
  requestAnimationFrame(() => {
    ticking = false
    spy()
  })
}

onMounted(() => window.addEventListener('scroll', onScroll, { passive: true }))
onBeforeUnmount(() => window.removeEventListener('scroll', onScroll))
</script>

<template>
  <nav class="adm-subnav" aria-label="分区导航">
    <button
      v-for="s in sections"
      :key="s.id"
      type="button"
      :class="{ on: active === s.id }"
      @click="go(s.id)"
    >
      <span v-if="s.icon" aria-hidden="true">{{ s.icon }}</span>{{ s.label }}
    </button>
  </nav>
</template>
