<script setup>
import { onMounted, ref } from 'vue'
import MomentFeed from './MomentFeed.vue'
import { api } from '../api'
// 首页只露最近 3 条，多了会把首页拉得很长
const LIMIT = 3
const items = ref([])
const loading = ref(true)
const error = ref('')

onMounted(async () => {
  try {
    // pageSize 上限 30：多拉一些再筛站长自己的，避免过滤后不够 3 条
    const d = await api.listMoments({ page: 1, pageSize: 30 })
    items.value = (d.items || [])
      .filter((m) => m.author?.role === 'admin')
      .slice(0, LIMIT)
  } catch (e) {
    error.value = e.message || '加载失败'
  } finally {
    loading.value = false
  }
})
</script>

<template>
  <section class="section moments-home" id="moments">
    <div class="section-inner">
      <!-- 标题 + 更多入口 -->
      <div class="ms-head">
        <h2 class="section-title" v-reveal><span class="title-bar"></span> 近期说说</h2>
        <router-link class="ms-more" to="/moments">更多 →</router-link>
      </div>

      <div v-if="loading" class="ms-state">加载中…</div>
      <div v-else-if="error" class="ms-state is-error">{{ error }}</div>
      <div v-else-if="!items.length" class="ms-state">这里空空如也~</div>

      <MomentFeed v-else :items="items" preview />
    </div>
  </section>
</template>

<style scoped>
.ms-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 20px;
}
.ms-head .section-title { margin-bottom: 0; }

.ms-more {
  flex-shrink: 0;
  display: inline-flex;
  align-items: center;
  gap: 4px;
  font-size: 13px;
  color: var(--accent-ink);
  text-decoration: none;
  padding: 6px 10px;
  border-radius: 9px;
  transition: background 0.18s ease;
}
.ms-more:hover { background: var(--accent-soft); text-decoration: none; }

.ms-state {
  text-align: center;
  color: var(--text-dim);
  font-size: 14px;
  padding: 36px 12px;
}
.ms-state.is-error { color: #e5484d; }

.moments-home :deep(.timeline) { background: var(--card); border: 1px solid var(--border); border-radius: 18px; overflow: hidden; }
</style>
