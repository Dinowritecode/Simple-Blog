<script setup>
// 后台：用户管理（列表 + 搜索 + 删除；站长账号与自身不可删）
import { onMounted, ref } from 'vue'
import { api } from '../api'
import { useAuth } from '../composables/useAuth'
import { formatDate } from '../utils/format'
import { cleanName } from '../utils/splitName'

const { user } = useAuth()
const items = ref([])
const page = ref(1)
const pageSize = 10
const total = ref(0)
const loading = ref(true)
const error = ref('')
const keyword = ref('')
const busyId = ref(null)

const totalPages = () => Math.max(1, Math.ceil(total.value / pageSize))

async function load() {
  loading.value = true
  error.value = ''
  try {
    const d = await api.adminListUsers({ page: page.value, pageSize, keyword: keyword.value })
    items.value = d.items || []
    total.value = d.total || 0
  } catch (e) {
    error.value = e.message
  } finally {
    loading.value = false
  }
}

onMounted(load)

function search() {
  page.value = 1
  load()
}

async function remove(u) {
  if (!confirm(`确定删除用户「${u.nickname || u.email}」吗？\n其评论与通知会被一并删除，不可恢复。`)) return
  busyId.value = u.id
  try {
    await api.adminDeleteUser(u.id)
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
          <h1>用户管理</h1>
          <p class="dash-sub">共 {{ total }} 位注册成员（站长账号不可删除）</p>
        </div>
        <div class="search-bar">
          <input v-model="keyword" placeholder="按邮箱 / 昵称搜索" @keyup.enter="search" />
          <button class="btn-sm ghost" @click="search">搜索</button>
        </div>
      </div>

      <div v-if="loading" class="dash-state">加载中…</div>
      <div v-else-if="error" class="dash-state dash-error">{{ error }}</div>
      <div v-else-if="!items.length" class="dash-state">没有找到用户</div>

      <div v-else class="dash-table-wrap">
        <table class="dash-table">
          <thead>
            <tr>
              <th>ID</th>
              <th>用户</th>
              <th>邮箱</th>
              <th>角色</th>
              <th>评论数</th>
              <th>注册时间</th>
              <th class="th-actions">操作</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="u in items" :key="u.id">
              <td class="td-id">{{ u.id }}</td>
              <td>
                <span class="u-user">
                  <span class="avatar u-avatar" style="--avatar-size: 30px">
                    <img v-if="u.avatar" :src="u.avatar" alt="" />
                    <span v-else class="avatar-letter">{{ (cleanName(u.nickname) || u.email || '?')[0] }}</span>
                  </span>
                  <span class="u-name">{{ cleanName(u.nickname) || '(未设置昵称)' }}</span>
                </span>
              </td>
              <td class="td-email">{{ u.email }}</td>
              <td>
                <span class="badge" :class="u.role">{{ u.role === 'admin' ? '站长' : '用户' }}</span>
              </td>
              <td class="td-num">{{ u.commentCount }}</td>
              <td class="td-date">{{ formatDate(u.createdAt) }}</td>
              <td class="td-actions">
                <template v-if="u.id === user?.id">
                  <span class="td-self">当前账号</span>
                </template>
                <template v-else-if="u.role === 'admin'">
                  <span class="td-self">—</span>
                </template>
                <template v-else>
                  <button class="link-btn danger" @click="remove(u)">
                    {{ busyId === u.id ? '删除中…' : '删除' }}
                  </button>
                </template>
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
  margin-bottom: 18px;
  gap: 12px;
  flex-wrap: wrap;
}
.dash-head h1 { font-size: 1.2rem; color: var(--adm-text); margin-bottom: 3px; }
.dash-sub { font-size: 12.5px; color: var(--adm-muted); }

.search-bar { display: flex; gap: 8px; }
.search-bar input {
  padding: 7px 12px;
  border: 1px solid var(--adm-border);
  border-radius: 8px;
  background: var(--adm-bg);
  color: var(--adm-text);
  font-size: 13px;
  outline: none;
  width: 210px;
}
.search-bar input:focus { border-color: var(--adm-blue); background: var(--adm-card); }

.dash-state { text-align: center; color: var(--adm-muted); padding: 72px 0; font-size: 13.5px; }
.dash-error { color: var(--adm-red); }

.dash-table-wrap { overflow-x: auto; }
.dash-table { width: 100%; border-collapse: collapse; font-size: 13.5px; }
.dash-table th, .dash-table td {
  text-align: left;
  padding: 12px 12px;
  border-bottom: 1px solid var(--adm-border);
  white-space: nowrap;
}
.dash-table th { color: var(--adm-muted); font-weight: 500; font-size: 12.5px; background: transparent; }
.dash-table tbody tr:last-child td { border-bottom: none; }
.dash-table tbody tr:hover { background: var(--adm-bg); }

.td-id, .td-num { font-family: var(--font-mono); color: var(--adm-muted); }
.td-email { color: var(--adm-muted); }
.td-date { font-family: var(--font-mono); color: var(--adm-muted); font-size: 12.5px; }

.u-user { display: inline-flex; align-items: center; gap: 9px; }
.u-avatar { border: 1px solid var(--adm-border); }
.u-name { font-weight: 600; color: var(--adm-text); }

.badge {
  font-size: 11.5px;
  padding: 3px 9px;
  border-radius: 6px;
  font-weight: 600;
}
.badge.admin { color: var(--adm-blue); background: var(--adm-blue-soft); }
.badge.user { color: var(--adm-muted); background: var(--adm-bg); }

.th-actions, .td-actions { text-align: right !important; }
.td-self { color: var(--adm-muted); font-size: 12.5px; }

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
  .dash-head { flex-direction: column; align-items: flex-start; }
  .search-bar { width: 100%; }
  .search-bar input { flex: 1; width: auto; }
  .td-email, .td-date { display: none; }
}
</style>
