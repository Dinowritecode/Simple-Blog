<script setup>
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useAuth } from '../composables/useAuth'
import { useToast } from '../composables/useToast'
import { refreshAdminSetup } from '../composables/useAdminSetup'
// 后台通用排版（卡片 / 表格 / 分区 / 表单）
import '../admin.css'

// 侧栏图标：用 CSS mask + currentColor 上色，
// 所以图标会自动跟随「默认 / 悬停 / 选中」的文字颜色，不用准备两套图。
// 以「原始 SVG 文本」导入，并把写死的 stroke="#333" 换成 currentColor：
// 这样图标颜色会跟着链接的 color 走（默认白 / 悬停白 / 选中蓝），一套图就够。
// 不用 CSS mask 是因为小 SVG 会被 Vite 内联成 data URI，塞进 CSS 变量容易出转义问题。
import editorRaw from '../others/editor.svg?raw'
import commentsRaw from '../others/comments.svg?raw'
import usersRaw from '../others/every-user.svg?raw'
import pageRaw from '../others/page.svg?raw'
import configRaw from '../others/config.svg?raw'
import serverRaw from '../others/server.svg?raw'
import dashboardRaw from '../others/dashboard-one.svg?raw'

// 图标里除了描边，还有实心小圆点（server.svg 的指示灯）用的是 fill="#333"，
// 只换 stroke 的话这几个点会一直是黑的 —— 两种都换成 currentColor。
const toIcon = (raw) =>
  raw
    .replace(/stroke="#333"/g, 'stroke="currentColor"')
    .replace(/fill="#333"/g, 'fill="currentColor"')

const route = useRoute()
const router = useRouter()
const { displayName, avatarUrl, avatarLetter, user, logout } = useAuth()
const { toast } = useToast()

// 首次进后台：还没做初始化（头像 + 邮箱）就先领到引导页，做完才放行。
// 判断结果在一次页面加载里只会请求一次（见 useAdminSetup 的缓存）。
onMounted(async () => {
  const ready = await refreshAdminSetup()
  if (!ready) router.replace('/admin/setup')
})

const pageSubItems = [
  { sec: 'bg', label: '背景图' },
  { sec: 'content', label: '首页内容' },
  { sec: 'look', label: '外观定制' },
  { sec: 'fx', label: '特效与功能' }
]

const navItems = [
  { to: '/admin/overview', label: '总览', icon: toIcon(dashboardRaw) },
  { to: '/admin', exact: true, label: '文章管理', icon: toIcon(editorRaw) },
  { to: '/admin/comments', label: '评论管理', icon: toIcon(commentsRaw) },
  { to: '/admin/users', label: '用户管理', icon: toIcon(usersRaw) },
  { to: '/admin/settings', label: '页面管理', icon: toIcon(pageRaw), children: pageSubItems },
  { to: '/admin/account', label: '设置', icon: toIcon(configRaw) },
  { to: '/admin/backup', label: '备份迁移', icon: toIcon(serverRaw) }
]

// 页面管理侧边栏二级下拉菜单：展开侧栏后点击「页面管理」可展开/收起子项
const settingsSubOpen = ref(route.path === '/admin/settings')
const activeSettingsSec = computed(() => String(route.query.sec || 'bg'))

watch(
  () => route.path,
  (path) => {
    if (path === '/admin/settings') settingsSubOpen.value = true
  }
)

function onNavParentClick(it) {
  if (route.path === it.to) {
    settingsSubOpen.value = !settingsSubOpen.value
  } else {
    settingsSubOpen.value = true
    router.push({ path: it.to, query: { sec: 'bg' } })
  }
}

function goPageSub(sec) {
  router.push({ path: '/admin/settings', query: { sec } })
}

// ---------- 顶部工具栏 & 多标签页（保持左侧边栏结构不变） ----------
function labelOfPath(path) {
  if (path === '/admin/overview') return '工作台'
  if (path === '/admin') return '文章管理'
  if (path === '/admin/posts/new') return '写文章'
  if (/^\/admin\/posts\/\d+\/edit$/.test(path)) return '编辑文章'
  const hit = navItems.find((n) => n.to === path)
  return hit ? hit.label : '后台'
}

const currentLabel = computed(() => labelOfPath(route.path))
const currentSubLabel = computed(() => {
  if (route.path !== '/admin/settings') return ''
  const hit = pageSubItems.find((s) => s.sec === activeSettingsSec.value)
  return hit ? hit.label : ''
})
const viewKey = ref(0)
function reloadView() {
  viewKey.value += 1
}

// 多标签页：常驻「工作台」，自动记录访问过的后台路由，可切换/关闭
const tabs = ref([{ path: '/admin/overview', label: '工作台', pinned: true }])
watch(
  () => route.path,
  (path) => {
    if (!path.startsWith('/admin') || path === '/admin/login' || path === '/admin/setup') return
    if (!tabs.value.some((t) => t.path === path)) {
      tabs.value.push({ path, label: labelOfPath(path), pinned: path === '/admin/overview' })
    }
  },
  { immediate: true }
)

function closeTab(tab) {
  const idx = tabs.value.findIndex((t) => t.path === tab.path)
  if (idx < 0 || tab.pinned) return
  tabs.value.splice(idx, 1)
  if (route.path === tab.path) {
    const next = tabs.value[Math.max(0, idx - 1)] || tabs.value[0]
    if (next) router.push(next.path)
  }
}

// 顶部快速搜索（Ctrl+K / 点击跳转后台页面）
const searchQuery = ref('')
const searchOpen = ref(false)
const searchInput = ref(null)
const quickEntries = [
  { label: '工作台 / 总览', path: '/admin/overview', hint: '统计与主机状态' },
  { label: '文章管理', path: '/admin', hint: '文章列表与上下架' },
  { label: '写新文章', path: '/admin/posts/new', hint: '打开文章编辑器' },
  { label: '评论管理', path: '/admin/comments', hint: '审核与清理评论' },
  { label: '用户管理', path: '/admin/users', hint: '管理注册用户' },
  { label: '页面管理', path: '/admin/settings', hint: '公告 / 主题 / 背景' },
  { label: '账号设置', path: '/admin/account', hint: '站长资料与密码' },
  { label: '备份迁移', path: '/admin/backup', hint: '数据导入与导出' },
  { label: '返回前台首页', path: '/', hint: '访问公开站点' }
]
const filteredEntries = computed(() => {
  const q = searchQuery.value.trim().toLowerCase()
  if (!q) return quickEntries
  return quickEntries.filter(
    (e) => e.label.toLowerCase().includes(q) || e.hint.toLowerCase().includes(q)
  )
})
function pickEntry(entry) {
  searchOpen.value = false
  searchQuery.value = ''
  router.push(entry.path)
}
function onSearchEnter() {
  if (filteredEntries.value.length) pickEntry(filteredEntries.value[0])
}
function onKeydown(e) {
  if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 'k') {
    e.preventDefault()
    searchOpen.value = true
    searchInput.value?.focus()
  } else if (e.key === 'Escape' && searchOpen.value) {
    searchOpen.value = false
    searchInput.value?.blur()
  }
}

// 全屏切换
const isFullscreen = ref(false)
function toggleFullscreen() {
  if (!document.fullscreenElement) {
    document.documentElement.requestFullscreen?.().catch(() => {})
  } else {
    document.exitFullscreen?.().catch(() => {})
  }
}
function onFsChange() {
  isFullscreen.value = !!document.fullscreenElement
}

onMounted(() => {
  window.addEventListener('keydown', onKeydown)
  document.addEventListener('fullscreenchange', onFsChange)
})
onBeforeUnmount(() => {
  window.removeEventListener('keydown', onKeydown)
  document.removeEventListener('fullscreenchange', onFsChange)
})

function doLogout() {
  logout()
  toast.info('已退出登录')
  router.push('/admin/login')
}
</script>

<template>
  <div class="admin">
    <!-- 缩略侧栏：默认只显示图标，鼠标悬停时展开为完整菜单 -->
    <aside class="admin-side">
      <div class="admin-brand">
        <span class="label">网站后台</span>
      </div>
      <nav class="admin-nav">
        <template v-for="it in navItems" :key="it.to">
          <div v-if="it.children" class="nav-group">
            <button
              type="button"
              class="nav-item"
              :class="{ active: route.path === it.to }"
              :title="it.label"
              :aria-expanded="settingsSubOpen"
              @click="onNavParentClick(it)"
            >
              <span class="ico" v-html="it.icon"></span>
              <span class="label nav-label-row">
                <span>{{ it.label }}</span>
                <svg
                  class="nav-arrow"
                  :class="{ open: settingsSubOpen }"
                  viewBox="0 0 24 24"
                  width="14"
                  height="14"
                  fill="none"
                  stroke="currentColor"
                  stroke-width="2.2"
                  stroke-linecap="round"
                  stroke-linejoin="round"
                  aria-hidden="true"
                ><path d="m6 9 6 6 6-6" /></svg>
              </span>
            </button>

            <div class="nav-sub" :class="{ open: settingsSubOpen }">
              <button
                v-for="sub in it.children"
                :key="sub.sec"
                type="button"
                class="nav-sub-item"
                :class="{ active: route.path === it.to && activeSettingsSec === sub.sec }"
                @click="goPageSub(sub.sec)"
              >
                <span class="nav-sub-dot" aria-hidden="true"></span>
                <span>{{ sub.label }}</span>
              </button>
            </div>
          </div>

          <router-link
            v-else
            :to="it.to"
            :exact-active-class="it.exact ? 'active' : undefined"
            active-class="active"
            :title="it.label"
          >
            <span class="ico" v-html="it.icon"></span>
            <span class="label">{{ it.label }}</span>
          </router-link>
        </template>
      </nav>
      <div class="admin-user">
        <span class="avatar admin-avatar" style="--avatar-size: 40px">
          <img v-if="avatarUrl" :src="avatarUrl" alt="" />
          <span v-else class="admin-avatar-letter">{{ avatarLetter }}</span>
        </span>
        <div class="admin-user-id label">
          <div class="admin-name">{{ displayName }}<i class="badge-admin">站长</i></div>
          <div class="admin-email">{{ user?.email }}</div>
          <button class="admin-logout" @click="doLogout">退出登录</button>
        </div>
      </div>
    </aside>

    <main class="admin-main">
      <!-- 顶部极简导航条 + 多标签栏 -->
      <header class="admin-chrome">
        <div class="admin-topbar">
          <div class="tb-left">
            <button type="button" class="tb-icon-btn" title="刷新当前页面" aria-label="刷新" @click="reloadView">
              <svg viewBox="0 0 24 24" width="16" height="16" fill="none" stroke="currentColor" stroke-width="1.9" stroke-linecap="round" stroke-linejoin="round"><path d="M21 12a9 9 0 1 1-2.64-6.36L21 8" /><path d="M21 3v5h-5" /></svg>
            </button>
            <nav class="tb-crumb" aria-label="面包屑">
              <span class="tb-crumb-root">仪表盘</span>
              <span class="tb-crumb-sep">/</span>
              <span :class="currentSubLabel ? 'tb-crumb-root' : 'tb-crumb-cur'">{{ currentLabel }}</span>
              <template v-if="currentSubLabel">
                <span class="tb-crumb-sep">/</span>
                <span class="tb-crumb-cur">{{ currentSubLabel }}</span>
              </template>
            </nav>
          </div>

          <div class="tb-right">
            <div class="tb-search" :class="{ open: searchOpen }">
              <svg class="tb-search-ico" viewBox="0 0 24 24" width="14" height="14" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="11" cy="11" r="7" /><path d="m20 20-3.5-3.5" /></svg>
              <input
                ref="searchInput"
                v-model="searchQuery"
                type="text"
                placeholder="搜索"
                @focus="searchOpen = true"
                @blur="setTimeout(() => (searchOpen = false), 150)"
                @keydown.enter.prevent="onSearchEnter"
              />
              <kbd class="tb-kbd">Ctrl K</kbd>
              <div v-if="searchOpen" class="tb-search-pop">
                <button
                  v-for="e in filteredEntries"
                  :key="e.path"
                  type="button"
                  class="tb-search-item"
                  @mousedown.prevent="pickEntry(e)"
                >
                  <b>{{ e.label }}</b>
                  <span>{{ e.hint }}</span>
                </button>
                <div v-if="!filteredEntries.length" class="tb-search-empty">未找到匹配项</div>
              </div>
            </div>

            <button
              type="button"
              class="tb-icon-btn"
              :title="isFullscreen ? '退出全屏' : '全屏'"
              aria-label="全屏切换"
              @click="toggleFullscreen"
            >
              <svg v-if="!isFullscreen" viewBox="0 0 24 24" width="16" height="16" fill="none" stroke="currentColor" stroke-width="1.9" stroke-linecap="round" stroke-linejoin="round"><path d="M8 3H5a2 2 0 0 0-2 2v3m18 0V5a2 2 0 0 0-2-2h-3m0 18h3a2 2 0 0 0 2-2v-3M3 16v3a2 2 0 0 0 2 2h3" /></svg>
              <svg v-else viewBox="0 0 24 24" width="16" height="16" fill="none" stroke="currentColor" stroke-width="1.9" stroke-linecap="round" stroke-linejoin="round"><path d="M8 3v3a2 2 0 0 1-2 2H3m18 0h-3a2 2 0 0 1-2-2V3m0 18v-3a2 2 0 0 1 2-2h3M3 16h3a2 2 0 0 1 2 2v3" /></svg>
            </button>

            <router-link class="tb-icon-btn" to="/" title="返回前台站点" aria-label="返回前台">
              <svg viewBox="0 0 24 24" width="16" height="16" fill="none" stroke="currentColor" stroke-width="1.9" stroke-linecap="round" stroke-linejoin="round"><path d="M18 13v6a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V8a2 2 0 0 1 2-2h6" /><path d="M15 3h6v6" /><path d="M10 14 21 3" /></svg>
            </router-link>
          </div>
        </div>

        <div class="admin-tabs">
          <div
            v-for="tab in tabs"
            :key="tab.path"
            class="admin-tab"
            :class="{ active: route.path === tab.path }"
            @click="router.push(tab.path)"
          >
            <span>{{ tab.label }}</span>
            <button
              v-if="!tab.pinned"
              type="button"
              class="tab-close"
              aria-label="关闭标签"
              @click.stop="closeTab(tab)"
            >×</button>
          </div>
        </div>
      </header>

      <div class="admin-content">
        <router-view :key="viewKey" />
      </div>
    </main>
  </div>
</template>

<style scoped>
.admin {
  display: flex;
  min-height: 100svh;
  background: var(--bg);
}

/* ============ 缩略侧栏 ============
   默认 68px（只有图标），鼠标悬停整条展开到 220px。
   纯 CSS 实现（:hover + transition），不需要 JS 监听。 */
.admin-side {
  width: 68px;
  flex-shrink: 0;
  /* 侧边栏用站点主题色做底，上面的文字全部走白色系 */
  background: var(--accent);
  border-right: 0;              /* 去掉那条细黑边，缩略时和内容区无缝衔接 */
  display: flex;
  flex-direction: column;
  padding: 20px 0;
  position: sticky;
  top: 0;
  height: 100svh;
  color: #fff;
  overflow: hidden;
  transition: width 0.26s cubic-bezier(0.32, 0.72, 0, 1);
  will-change: width;
}
.admin-side:hover { width: 220px; }

/* 展开时才出现的文字：默认透明，悬停淡入 */
.admin-side .label {
  opacity: 0;
  white-space: nowrap;
  transition: opacity 0.1s ease;
  pointer-events: none;
}
.admin-side:hover .label {
  opacity: 1;
  pointer-events: auto;
  transition: opacity 0.16s ease 0.09s;   /* 等侧栏宽出来一点再显现，避免文字先挤在窄条里 */
}

.admin-brand {
  font-weight: 700;
  font-size: 16px;
  color: #fff;
  padding: 0 22px 20px;
  border-bottom: 1px solid rgba(255, 255, 255, 0.22);
  min-height: 20px;
}

.admin-nav { display: flex; flex-direction: column; padding: 16px 12px; gap: 4px; flex: 1; overflow-y: auto; scrollbar-width: none; }
.admin-nav::-webkit-scrollbar { display: none; }
/* 固定 44px 高 + 44px 宽（68 - 12×2）：缩略时每项正好是个正方形 */
.admin-nav a,
.admin-nav .nav-item {
  display: flex;
  align-items: center;
  justify-content: flex-start;
  gap: 12px;
  width: 100%;
  height: 44px;
  box-sizing: border-box;
  padding: 0 12px;
  border: none;
  background: transparent;
  border-radius: 10px;
  color: rgba(255, 255, 255, 0.82);
  font: inherit;
  font-size: 14.5px;
  text-align: left;
  cursor: pointer;
  transition: background 0.18s ease, color 0.18s ease,
    border-radius 0.26s cubic-bezier(0.32, 0.72, 0, 1);
}

/* 图标容器：SVG 已经用 currentColor 描边，颜色自动跟随链接状态 */
.admin-nav .ico {
  width: 20px;
  height: 20px;
  flex: none;
  display: block;
}
.admin-nav .ico :deep(svg) { width: 100%; height: 100%; display: block; }

/* 悬停：淡白色蒙层 */
.admin-nav a:hover,
.admin-nav .nav-item:hover {
  color: #fff;
  background: rgba(255, 255, 255, 0.16);
  text-decoration: none;
}
/* 选中：白底蓝字（图标同样跟着变蓝） */
.admin-nav a.active,
.admin-nav .nav-item.active {
  color: var(--accent);
  background: #fff;
  font-weight: 600;
}

/* 缩略态：选中项本身是 44×44 的正方形，圆角拉到 50% 就是正圆；
   展开时自动回到 10px 的圆角矩形（.admin-nav a 的默认值）。 */
.admin-side:not(:hover) .admin-nav a.active,
.admin-side:not(:hover) .admin-nav .nav-item.active { border-radius: 50%; }

/* 页面管理二级下拉菜单（侧栏收起时自动隐藏，展开时平滑下拉） */
.nav-group { display: flex; flex-direction: column; }
.nav-label-row {
  flex: 1;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}
.nav-arrow {
  flex-shrink: 0;
  transition: transform 0.2s ease;
}
.nav-arrow.open { transform: rotate(180deg); }

.nav-sub {
  display: flex;
  flex-direction: column;
  gap: 2px;
  padding-left: 16px;
  max-height: 0;
  opacity: 0;
  overflow: hidden;
  pointer-events: none;
  transition: max-height 0.22s ease, opacity 0.16s ease, margin-top 0.18s ease;
}
.admin-side:hover .nav-sub.open {
  max-height: 200px;
  opacity: 1;
  margin-top: 4px;
  pointer-events: auto;
}
.nav-sub-item {
  display: flex;
  align-items: center;
  gap: 10px;
  width: 100%;
  height: 34px;
  padding: 0 12px;
  border: none;
  border-radius: 8px;
  background: transparent;
  color: rgba(255, 255, 255, 0.78);
  font: inherit;
  font-size: 13px;
  text-align: left;
  white-space: nowrap;
  cursor: pointer;
  transition: background 0.15s ease, color 0.15s ease;
}
.nav-sub-item:hover {
  color: #fff;
  background: rgba(255, 255, 255, 0.14);
}
.nav-sub-item.active {
  color: #fff;
  background: rgba(255, 255, 255, 0.22);
  font-weight: 600;
}
.nav-sub-dot {
  width: 5px;
  height: 5px;
  border-radius: 50%;
  background: currentColor;
  opacity: 0.7;
  flex-shrink: 0;
}
.nav-sub-item.active .nav-sub-dot { opacity: 1; }

/* 底部：缩略时只留头像并水平居中，展开时恢复成「头像 + 昵称/邮箱/退出」 */
.admin-user {
  display: flex;
  gap: 10px;
  align-items: center;
  justify-content: center;
  padding: 16px 0 0;
  border-top: 1px solid rgba(255, 255, 255, 0.22);
  margin: 0 12px;
  font-size: 14px;
  color: #fff;
}
/* 缩略态：文字块直接从布局里拿掉（只透明的话仍占宽度，头像会被挤到左边） */
.admin-side:not(:hover) .admin-user { margin: 0; gap: 0; }   /* gap 也要归零：否则 10px 间距会把头像顶偏 */
.admin-side:not(:hover) .admin-user-id { max-width: 0; opacity: 0; }
.admin-side:hover .admin-user {
  justify-content: flex-start;
  padding: 16px 10px 0;
}
.admin-avatar { border: 2px solid rgba(255, 255, 255, 0.6); flex-shrink: 0; }
.admin-avatar-letter {
  width: 100%;
  height: 100%;
  display: grid;
  place-items: center;
  background: rgba(255, 255, 255, 0.22);
  color: #fff;
  font-weight: 700;
  font-size: 16px;
}
.admin-user-id {
  min-width: 0;
  max-width: 200px;
  overflow: hidden;
  transition: max-width 0.26s cubic-bezier(0.32, 0.72, 0, 1), opacity 0.16s ease;
}
.admin-name { font-weight: 600; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.admin-email {
  font-size: 11.5px;
  color: rgba(255, 255, 255, 0.78);
  overflow: hidden;
  text-overflow: ellipsis;
}
.admin-logout {
  background: none;
  border: none;
  color: rgba(255, 255, 255, 0.82);
  font-size: 12.5px;
  cursor: pointer;
  padding: 0;
  margin-top: 2px;
}
.admin-logout:hover { color: #fff; text-decoration: underline; }

.admin-main {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
  background: var(--adm-bg);
}

/* 顶部工具栏 + 多标签栏（参考极简仪表盘风格，无阴影无荧光） */
.admin-chrome {
  position: sticky;
  top: 0;
  z-index: 40;
  background: var(--adm-bg);
  padding: 10px 22px 6px;
}
.admin-topbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 14px;
  min-height: 40px;
}
.tb-left,
.tb-right {
  display: flex;
  align-items: center;
  gap: 10px;
  min-width: 0;
}
.tb-icon-btn {
  width: 32px;
  height: 32px;
  border-radius: 8px;
  border: 1px solid transparent;
  background: transparent;
  color: var(--adm-muted);
  display: inline-flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;
  text-decoration: none;
  transition: background 0.15s ease, color 0.15s ease, border-color 0.15s ease;
}
.tb-icon-btn:hover {
  background: var(--adm-card);
  border-color: var(--adm-border);
  color: var(--adm-text);
  text-decoration: none;
}

.tb-crumb {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  font-size: 13.5px;
  white-space: nowrap;
}
.tb-crumb-root { color: var(--adm-muted); }
.tb-crumb-sep { color: color-mix(in srgb, var(--adm-muted) 55%, transparent); }
.tb-crumb-cur { color: var(--adm-text); font-weight: 600; }

/* 顶部搜索框 */
.tb-search {
  position: relative;
  display: inline-flex;
  align-items: center;
  gap: 7px;
  height: 34px;
  padding: 0 8px 0 11px;
  border-radius: 8px;
  border: 1px solid var(--adm-border);
  background: var(--adm-card);
  width: 196px;
  transition: border-color 0.16s ease, width 0.2s ease;
}
.tb-search.open {
  border-color: var(--adm-blue);
  width: 240px;
}
.tb-search-ico { color: var(--adm-muted); flex-shrink: 0; }
.tb-search input {
  flex: 1;
  min-width: 0;
  border: none;
  background: transparent;
  color: var(--adm-text);
  font: inherit;
  font-size: 13px;
  outline: none;
}
.tb-search input::placeholder { color: var(--adm-muted); }
.tb-kbd {
  font-family: var(--font-mono);
  font-size: 10.5px;
  color: var(--adm-muted);
  background: var(--adm-bg);
  border: 1px solid var(--adm-border);
  border-radius: 5px;
  padding: 1px 5px;
  line-height: 1.4;
  flex-shrink: 0;
}
.tb-search-pop {
  position: absolute;
  top: calc(100% + 6px);
  right: 0;
  width: 260px;
  background: var(--adm-card);
  border: 1px solid var(--adm-border);
  border-radius: 10px;
  padding: 6px;
  z-index: 60;
}
.tb-search-item {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  width: 100%;
  border: none;
  background: transparent;
  padding: 8px 10px;
  border-radius: 7px;
  text-align: left;
  cursor: pointer;
  font: inherit;
  transition: background 0.14s ease;
}
.tb-search-item:hover { background: var(--adm-bg); }
.tb-search-item b { font-size: 13px; color: var(--adm-text); font-weight: 600; }
.tb-search-item span { font-size: 11.5px; color: var(--adm-muted); }
.tb-search-empty { padding: 14px; text-align: center; font-size: 12.5px; color: var(--adm-muted); }

/* 多标签页栏 */
.admin-tabs {
  display: flex;
  align-items: center;
  gap: 6px;
  padding-top: 8px;
  overflow-x: auto;
  scrollbar-width: none;
}
.admin-tabs::-webkit-scrollbar { display: none; }
.admin-tab {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  height: 30px;
  padding: 0 12px;
  border-radius: 7px;
  border: 1px solid var(--adm-border);
  background: var(--adm-card);
  color: var(--adm-muted);
  font-size: 12.5px;
  font-weight: 500;
  cursor: pointer;
  white-space: nowrap;
  user-select: none;
  transition: color 0.15s ease, border-color 0.15s ease, background 0.15s ease;
}
.admin-tab:hover { color: var(--adm-text); }
.admin-tab.active {
  color: var(--adm-blue);
  border-color: color-mix(in srgb, var(--adm-blue) 35%, var(--adm-border));
  background: var(--adm-card);
  font-weight: 600;
}
.tab-close {
  border: none;
  background: transparent;
  color: var(--adm-muted);
  font-size: 14px;
  line-height: 1;
  width: 16px;
  height: 16px;
  border-radius: 4px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;
  padding: 0;
}
.tab-close:hover {
  background: var(--adm-bg);
  color: var(--adm-text);
}

.admin-content {
  flex: 1;
  padding: 12px 22px 28px;
  min-width: 0;
}

@media (max-width: 760px) {
  .admin { flex-direction: column; }
  .admin-side,
  .admin-side:hover {
    width: 100%;
    height: auto;
    position: static;
    flex-direction: row;
    align-items: center;
    padding: 12px 16px;
    gap: 12px;
    overflow-x: auto;
  }
  .admin-brand { border-bottom: none; padding: 0; }
  .admin-brand .label { opacity: 1; pointer-events: auto; }
  .admin-nav { flex-direction: row; padding: 0; gap: 8px; flex: 1; overflow-x: auto; }
  .admin-nav a,
  .admin-nav .nav-item { padding: 6px 10px; font-size: 13px; width: auto; }
  /* 窄屏放不下文字，只留图标 */
  .admin-nav a .label,
  .admin-nav .nav-item .label,
  .nav-sub { display: none; }
  .admin-user { border-top: none; margin: 0; padding: 0; }
  .admin-user-id { display: none; }
  .admin-chrome { padding: 10px 14px 6px; }
  .tb-search { display: none; }
  .admin-content { padding: 10px 14px 24px; }
}
</style>
