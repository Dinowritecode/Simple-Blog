<script setup>
// 后台：评论管理（列表 + 删除；删除顶级评论会连同回复一起删）
import { onMounted, ref } from 'vue'
import { api } from '../api'
import { formatDateTime } from '../utils/format'
import { cleanName } from '../utils/splitName'

const items = ref([])
const page = ref(1)
const pageSize = 10
const total = ref(0)
const loading = ref(true)
const error = ref('')
const busyId = ref(null)

const totalPages = () => Math.max(1, Math.ceil(total.value / pageSize))

async function load() {
  loading.value = true
  error.value = ''
  try {
    const d = await api.adminListComments({ page: page.value, pageSize })
    items.value = d.items || []
    total.value = d.total || 0
  } catch (e) {
    error.value = e.message
  } finally {
    loading.value = false
  }
}

onMounted(load)

async function remove(c) {
  const label = c.parentId ? `这条回复` : `这条评论及其全部回复`
  if (!confirm(`确定删除${label}吗？此操作不可恢复。`)) return
  busyId.value = c.id
  try {
    await api.adminDeleteComment(c.id)
    await load()
  } catch (e) {
    alert(e.message)
  } finally {
    busyId.value = null
  }
}

function prev() { if (page.value > 1) { page.value--; load() } }
function next() { if (page.value < totalPages()) { page.value++; load() } }
</script>

<template>
  <div class="dash">
    <div class="dash-card">
      <div class="dash-head">
        <div>
          <h1>评论管理</h1>
          <p class="dash-sub">共 {{ total }} 条（删除顶级评论会连同其下回复一起删除）</p>
        </div>
      </div>

      <div v-if="loading" class="dash-state">加载中…</div>
      <div v-else-if="error" class="dash-state dash-error">{{ error }}</div>
      <div v-else-if="!items.length" class="dash-state">还没有任何评论</div>

      <div v-else class="dash-table-wrap">
        <table class="dash-table">
          <thead>
            <tr>
              <th>评论内容</th>
              <th>作者</th>
              <th>所属文章</th>
              <th>类型</th>
              <th>时间</th>
              <th class="th-actions">操作</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="c in items" :key="c.id" class="comment-row">
              <td class="td-content">
                <span v-if="c.replyTo" class="c-reply-to">回复 @{{ cleanName(c.replyTo.nickname) || '用户' }}</span>
                <div class="c-text">{{ c.content }}</div>
              </td>
              <td>
                <span class="c-author">
                  <span class="avatar c-avatar" style="--avatar-size: 28px">
                    <img v-if="c.author.avatar" :src="c.author.avatar" alt="" />
                    <span v-else class="avatar-letter">{{ (cleanName(c.author.nickname) || '?')[0] }}</span>
                  </span>
                  {{ cleanName(c.author.nickname) || '用户' }}
                  <i v-if="c.author.role === 'admin'" class="badge-admin">站长</i>
                </span>
              </td>
              <td class="td-post">
                <router-link :to="`/blog/${c.postSlug || c.postId}`" target="_blank">{{ c.postTitle || `#${c.postId}` }}</router-link>
              </td>
              <td>
                <span class="badge" :class="c.parentId ? 'reply' : 'root'">{{ c.parentId ? '回复' : '评论' }}</span>
              </td>
              <td class="td-date">{{ formatDateTime(c.createdAt) }}</td>
              <td class="td-actions">
                <button class="link-btn danger" @click="remove(c)">
                  {{ busyId === c.id ? '删除中…' : '删除' }}
                </button>
              </td>
            </tr>
          </tbody>
        </table>

        <div v-if="totalPages() > 1" class="pager">
          <button class="btn-sm ghost" :disabled="page <= 1" @click="prev">← 上一页</button>
          <span class="pager-info">{{ page }} / {{ totalPages() }}</span>
          <button class="btn-sm ghost" :disabled="page >= totalPages()" @click="next">下一页 →</button>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.dash { max-width: 1440px; margin: 0 auto; }
.dash-card {
  background: var(--adm-card);
  border: 1px solid var(--adm-border);
  border-radius: 12px;
  padding: 20px 22px;
}
.dash-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 14px;
  margin-bottom: 18px;
  flex-wrap: wrap;
}
.dash-head h1 { font-size: 1.2rem; color: var(--adm-text); margin-bottom: 3px; }
.dash-sub { color: var(--adm-muted); font-size: 12.5px; }

.dash-state { text-align: center; color: var(--adm-muted); padding: 72px 0; font-size: 13.5px; }
.dash-error { color: var(--adm-red); }

.dash-table-wrap { overflow-x: auto; }
.dash-table { width: 100%; border-collapse: collapse; font-size: 13.5px; }
.dash-table th, .dash-table td {
  text-align: left;
  padding: 13px 12px;
  border-bottom: 1px solid var(--adm-border);
  vertical-align: middle;
}
.dash-table th { color: var(--adm-muted); font-weight: 500; font-size: 12.5px; background: transparent; }
.dash-table tbody tr:last-child td { border-bottom: none; }
.dash-table tbody tr:hover { background: var(--adm-bg); }

.td-content { min-width: 260px; }
.c-reply-to { font-size: 12px; color: var(--adm-blue); }
.c-text {
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  max-width: 380px;
  line-height: 1.6;
  margin-top: 1px;
  color: var(--adm-text);
}
.c-author { display: inline-flex; align-items: center; gap: 7px; white-space: nowrap; font-weight: 500; }
.c-avatar { flex-shrink: 0; }
.td-post a { font-size: 13px; color: var(--adm-text); text-decoration: none; }
.td-post a:hover { color: var(--adm-blue); }
.td-date { font-family: var(--font-mono); color: var(--adm-muted); font-size: 12.5px; white-space: nowrap; }

.badge {
  font-size: 11.5px;
  padding: 3px 9px;
  border-radius: 6px;
  font-weight: 600;
}
.badge.root { color: var(--adm-blue); background: var(--adm-blue-soft); }
.badge.reply { color: var(--adm-muted); background: var(--adm-bg); }

.th-actions, .td-actions { text-align: right !important; }
.td-actions { white-space: nowrap; }
.link-btn {
  background: none;
  border: none;
  color: var(--adm-blue);
  font-size: 13px;
  font-weight: 500;
  cursor: pointer;
  padding: 0;
}
.link-btn:hover { text-decoration: underline; }
.link-btn.danger { color: var(--adm-red); }

.pager {
  display: flex;
  align-items: center;
  justify-content: flex-end;
  gap: 12px;
  padding-top: 16px;
  margin-top: 8px;
  border-top: 1px solid var(--adm-border);
}
.pager button:disabled { opacity: 0.4; cursor: not-allowed; }
.pager-info { font-family: var(--font-mono); color: var(--adm-muted); font-size: 13px; }

@media (max-width: 760px) {
  .dash-card { padding: 16px; }
  .td-date { display: none; }
}
</style>
