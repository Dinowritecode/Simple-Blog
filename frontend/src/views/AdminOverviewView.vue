<script setup>
// ============================================================
// AdminOverviewView.vue —— 后台「工作台 / 总览」
//
// 极简现代 3 行 Bento 仪表盘（无阴影、无荧光，100% 真实实时数据）：
//   Row 1：4 个 KPI 指标卡（数字 + 趋势说明 + 右上柔蓝图标块）
//   Row 2：左「柱状图 + 站点概述 4 项汇总」 | 右「平滑面积曲线访问量图」
//   Row 3：左「新用户 / 主机状态 / 最近文章（分段切换表格）」 | 中「站点信息」 | 右「待办备忘」
// ============================================================
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { api } from '../api'
import { cleanName } from '../utils/splitName'
import { formatDate } from '../utils/format'

const loading = ref(true)
const error = ref('')
const counts = ref({ users: 0, posts: 0, moments: 0, comments: 0 })
const host = ref({
  supported: false,
  loadOK: false,
  cpuOK: false,
  memOK: false,
  diskOK: false,
  load1: 0,
  cpuCount: 0,
  cpuPercent: 0,
  memUsed: 0,
  memTotal: 0,
  diskUsed: 0,
  diskTotal: 0
})
const traffic = ref([])
const recentUsers = ref([])
const recentPosts = ref([])

// 站点信息 + 备忘录
const info = ref({ name: '', version: '', os: '', ip: '', startedAt: '', uptime: '', uptimeSec: 0, storage: '', processCount: 0, memo: '' })
const memo = ref('')
const memoState = ref('idle') // idle | saving | saved | error
const memoAt = ref('')
let memoTimer = null
let memoLoaded = false

// 交互状态
const lineMode = ref('views') // 'views' | 'visitors'
const tableTab = ref('users') // 'users' | 'posts'
const hoverLineIdx = ref(-1)
const hoverBarIdx = ref(-1)

onMounted(async () => {
  try {
    const [ov, si, uList, pList] = await Promise.allSettled([
      api.getOverview(),
      api.getSiteInfo(),
      api.adminListUsers({ page: 1, pageSize: 5 }),
      api.adminListPosts({ page: 1, pageSize: 5 })
    ])
    if (ov.status === 'fulfilled') {
      const d = ov.value
      counts.value = d.counts || counts.value
      host.value = d.host || host.value
      traffic.value = d.traffic || []
    } else {
      error.value = ov.reason?.message || '总览数据加载失败'
    }
    if (si.status === 'fulfilled') {
      info.value = { ...info.value, ...si.value }
      memo.value = si.value.memo || ''
      memoLoaded = true
    }
    if (uList.status === 'fulfilled') {
      recentUsers.value = uList.value.items || []
    }
    if (pList.status === 'fulfilled') {
      recentPosts.value = pList.value.items || []
    }
  } finally {
    loading.value = false
  }
})

// 运行时长每分钟自增
const uptimeTick = ref(0)
const uptimeText = computed(() => {
  const base = Number(info.value.uptimeSec || 0)
  if (!base) return info.value.uptime || '—'
  const total = base + uptimeTick.value * 60
  const d = Math.floor(total / 86400)
  const h = Math.floor((total % 86400) / 3600)
  const m = Math.floor((total % 3600) / 60)
  return [d ? `${d} 天` : '', d || h ? `${h} 小时` : '', `${m} 分`].filter(Boolean).join(' ')
})
const timer = setInterval(() => { uptimeTick.value += 1 }, 60000)

async function saveMemo() {
  if (!memoLoaded) return
  memoState.value = 'saving'
  try {
    await api.saveMemo(memo.value)
    memoState.value = 'saved'
    memoAt.value = new Date().toLocaleTimeString('zh-CN', { hour: '2-digit', minute: '2-digit' })
  } catch {
    memoState.value = 'error'
  }
}

function onMemoInput() {
  memoState.value = 'idle'
  clearTimeout(memoTimer)
  memoTimer = setTimeout(saveMemo, 1200)
}

onBeforeUnmount(() => {
  clearInterval(timer)
  clearTimeout(memoTimer)
})

// ---------- 流量汇总与趋势 ----------
const totalViews = computed(() => traffic.value.reduce((s, d) => s + (Number(d.views) || 0), 0))
const totalVisitors = computed(() => traffic.value.reduce((s, d) => s + (Number(d.visitors) || 0), 0))
const todayTraffic = computed(() => traffic.value[traffic.value.length - 1] || { views: 0, visitors: 0 })

// 前 7 天 vs 后 7 天趋势百分比
const weekDelta = computed(() => {
  const arr = traffic.value
  if (arr.length < 14) return null
  const prev = arr.slice(0, 7).reduce((s, d) => s + (Number(d.views) || 0), 0)
  const curr = arr.slice(7).reduce((s, d) => s + (Number(d.views) || 0), 0)
  if (prev === 0) return curr > 0 ? '+100%' : '0%'
  const pct = Math.round(((curr - prev) / prev) * 100)
  return `${pct >= 0 ? '+' : ''}${pct}%`
})

const weekDeltaPositive = computed(() => !weekDelta.value || !weekDelta.value.startsWith('-'))

// ---------- Row 1：4 个 KPI 卡片 ----------
const kpiCards = computed(() => [
  {
    key: 'views',
    value: loading.value ? '—' : totalViews.value.toLocaleString(),
    subLabel: '近 14 天浏览',
    delta: weekDelta.value || `今日 ${todayTraffic.value.views}`,
    positive: weekDeltaPositive.value,
    icon: 'pie'
  },
  {
    key: 'users',
    value: loading.value ? '—' : counts.value.users.toLocaleString(),
    subLabel: '注册用户',
    delta: `访客 ${totalVisitors.value}`,
    positive: true,
    icon: 'users'
  },
  {
    key: 'posts',
    value: loading.value ? '—' : counts.value.posts.toLocaleString(),
    subLabel: '已发布文章',
    delta: `说说 ${counts.value.moments}`,
    positive: true,
    icon: 'flame'
  },
  {
    key: 'comments',
    value: loading.value ? '—' : counts.value.comments.toLocaleString(),
    subLabel: '文章评论',
    delta: '',
    positive: true,
    icon: 'msg'
  }
])

// ---------- 工具：好看的刻度 ----------
function niceStep(raw) {
  if (!(raw > 0)) return 1
  const p = Math.pow(10, Math.floor(Math.log10(raw)))
  const n = raw / p
  const m = n <= 1 ? 1 : n <= 2 ? 2 : n <= 5 ? 5 : 10
  return m * p
}

// ---------- Row 2 左：近 9 天渐变圆角柱状图 ----------
const BAR_W = 540
const BAR_H = 210
const BAR_PAD = { top: 14, right: 12, bottom: 26, left: 36 }

const barChart = computed(() => {
  const data = traffic.value.slice(-9)
  if (!data.length) return null
  const maxV = Math.max(1, ...data.map((d) => Number(d.views) || 0))
  const step = niceStep(maxV / 4)
  const top = Math.max(step * 4, niceStep(maxV))
  const innerW = BAR_W - BAR_PAD.left - BAR_PAD.right
  const innerH = BAR_H - BAR_PAD.top - BAR_PAD.bottom
  const slot = innerW / data.length
  const barW = Math.min(30, Math.max(14, slot * 0.48))

  const bars = data.map((d, i) => {
    const val = Number(d.views) || 0
    const h = val > 0 ? Math.max(6, (val / top) * innerH) : 4
    const cx = BAR_PAD.left + slot * i + slot / 2
    return {
      day: d.day,
      label: d.day.slice(8), // DD
      fullLabel: d.day.slice(5),
      views: val,
      visitors: Number(d.visitors) || 0,
      x: cx - barW / 2,
      y: BAR_PAD.top + innerH - h,
      cx,
      w: barW,
      h,
      empty: val === 0
    }
  })

  const ticks = [0, 1, 2, 3, 4].map((k) => {
    const v = Math.round((top / 4) * k)
    return { v, y: BAR_PAD.top + innerH - (v / top) * innerH }
  })

  return { bars, ticks, baseY: BAR_PAD.top + innerH }
})

// ---------- Row 2 右：平滑面积曲线图 ----------
const LINE_W = 620
const LINE_H = 264
const LINE_PAD = { top: 18, right: 16, bottom: 30, left: 38 }

// Catmull-Rom 平滑三次贝塞尔路径（同时把控制点 y 夹在基线以上，防止波谷下穿 0 轴）
function smoothCurvePath(pts, minY, maxY) {
  if (!pts.length) return ''
  if (pts.length === 1) return `M${pts[0][0].toFixed(1)} ${pts[0][1].toFixed(1)}`
  const clamp = (v) => Math.max(minY, Math.min(maxY, v))
  let d = `M${pts[0][0].toFixed(1)} ${pts[0][1].toFixed(1)}`
  for (let i = 0; i < pts.length - 1; i++) {
    const p0 = pts[Math.max(0, i - 1)]
    const p1 = pts[i]
    const p2 = pts[i + 1]
    const p3 = pts[Math.min(pts.length - 1, i + 2)]
    const cp1x = p1[0] + (p2[0] - p0[0]) / 6
    const cp1y = clamp(p1[1] + (p2[1] - p0[1]) / 6)
    const cp2x = p2[0] - (p3[0] - p1[0]) / 6
    const cp2y = clamp(p2[1] - (p3[1] - p1[1]) / 6)
    d += ` C${cp1x.toFixed(1)} ${cp1y.toFixed(1)}, ${cp2x.toFixed(1)} ${cp2y.toFixed(1)}, ${p2[0].toFixed(1)} ${p2[1].toFixed(1)}`
  }
  return d
}

const lineChart = computed(() => {
  const data = traffic.value
  if (!data.length) return null
  const key = lineMode.value
  const vals = data.map((d) => Number(d[key]) || 0)
  const maxV = Math.max(1, ...vals)
  const step = niceStep(maxV / 4)
  const top = Math.max(step * 4, niceStep(maxV))
  const innerW = LINE_W - LINE_PAD.left - LINE_PAD.right
  const innerH = LINE_H - LINE_PAD.top - LINE_PAD.bottom
  const baseY = LINE_PAD.top + innerH

  const x = (i) => LINE_PAD.left + (data.length === 1 ? innerW / 2 : (i / (data.length - 1)) * innerW)
  const y = (v) => LINE_PAD.top + innerH - (v / top) * innerH

  const pts = vals.map((v, i) => [x(i), y(v)])
  const line = smoothCurvePath(pts, LINE_PAD.top, baseY)
  const area = `${line} L${pts[pts.length - 1][0].toFixed(1)} ${baseY.toFixed(1)} L${pts[0][0].toFixed(1)} ${baseY.toFixed(1)} Z`

  const ticks = [0, 1, 2, 3, 4].map((k) => {
    const v = Math.round((top / 4) * k)
    return { v, y: y(v) }
  })

  const points = data.map((d, i) => ({
    x: pts[i][0],
    y: pts[i][1],
    day: d.day,
    label: d.day.slice(5),
    views: Number(d.views) || 0,
    visitors: Number(d.visitors) || 0,
    showLabel: i === 0 || i === data.length - 1 || i % 2 === 0
  }))

  return { line, area, ticks, points, baseY }
})

// ---------- Row 3：主机性能状态（圆形环形进度展示） ----------
const GB = (v) => (v >= 100 ? v.toFixed(0) : v.toFixed(v >= 10 ? 1 : 2))
const gauges = computed(() => {
  const h = host.value
  const pct = (used, total) => (total > 0 ? Math.min(100, (used / total) * 100) : 0)
  const NA = '当前平台不支持'
  return [
    {
      key: 'load',
      label: '负载',
      ok: !!h.loadOK,
      value: h.loadOK && h.cpuCount > 0 ? pct(h.load1, h.cpuCount) : 0,
      display: h.loadOK ? h.load1.toFixed(2) : '—',
      unit: '',
      sub: h.loadOK ? `${h.load1.toFixed(2)} / ${h.cpuCount} 核` : 'Windows 无负载均值'
    },
    {
      key: 'cpu',
      label: 'CPU',
      ok: !!h.cpuOK,
      value: h.cpuOK ? h.cpuPercent : 0,
      display: h.cpuOK ? h.cpuPercent.toFixed(1) : '—',
      unit: '%',
      sub: h.cpuOK ? `${h.cpuCount} 核处理器` : NA
    },
    {
      key: 'mem',
      label: '内存',
      ok: !!h.memOK,
      value: h.memOK ? pct(h.memUsed, h.memTotal) : 0,
      display: h.memOK ? pct(h.memUsed, h.memTotal).toFixed(1) : '—',
      unit: '%',
      sub: h.memOK ? `${GB(h.memUsed)} GB / ${GB(h.memTotal)} GB` : NA
    },
    {
      key: 'disk',
      label: '磁盘',
      ok: !!h.diskOK,
      value: h.diskOK ? pct(h.diskUsed, h.diskTotal) : 0,
      display: h.diskOK ? pct(h.diskUsed, h.diskTotal).toFixed(1) : '—',
      unit: '%',
      sub: h.diskOK ? `${GB(h.diskUsed)} GB / ${GB(h.diskTotal)} GB` : NA
    }
  ]
})

const RING_R = 54
const RING_CIRC = 2 * Math.PI * RING_R
const ringDash = (pct) => `${(Math.max(0, Math.min(100, pct)) / 100) * RING_CIRC} ${RING_CIRC}`

// 新用户活跃进度：按评论数相对占比归一化
const maxUserComments = computed(() => Math.max(1, ...recentUsers.value.map((u) => Number(u.commentCount) || 0)))
function userProgress(u) {
  const c = Number(u.commentCount) || 0
  if (c <= 0) return u.role === 'admin' ? 100 : 18
  return Math.min(100, Math.max(20, Math.round((c / maxUserComments.value) * 100)))
}

// ---------- Row 3 中：站点信息列表 ----------
const infoRows = computed(() => [
  { label: '网站名称', value: info.value.name || '—' },
  { label: '当前版本', value: info.value.version || '—' },
  { label: '操作系统', value: info.value.os || '—' },
  { label: '服务 IP', value: info.value.ip || '—' },
  { label: '建站时间', value: info.value.startedAt || '—' },
  { label: '连续运行', value: uptimeText.value }
])
</script>

<template>
  <div class="ov-board">
    <p v-if="error" class="ov-error">{{ error }}</p>

    <!-- ==================== Row 1：4 个 KPI 指标卡片 ==================== -->
    <section class="kpi-row">
      <div v-for="k in kpiCards" :key="k.key" class="b-card kpi-card">
        <div class="kpi-left">
          <div class="kpi-val">{{ k.value }}</div>
          <div class="kpi-sub">
            <span>{{ k.subLabel }}</span>
            <em v-if="k.delta" :class="k.positive ? 'up' : 'down'">{{ k.delta }}</em>
          </div>
        </div>
        <div class="kpi-ico" aria-hidden="true">
          <svg v-if="k.icon === 'pie'" viewBox="0 0 24 24" width="20" height="20" fill="none" stroke="currentColor" stroke-width="1.9" stroke-linecap="round" stroke-linejoin="round"><path d="M21.21 15.89A10 10 0 1 1 8 2.83" /><path d="M22 12A10 10 0 0 0 12 2v10z" /></svg>
          <svg v-else-if="k.icon === 'users'" viewBox="0 0 24 24" width="20" height="20" fill="none" stroke="currentColor" stroke-width="1.9" stroke-linecap="round" stroke-linejoin="round"><path d="M16 21v-2a4 4 0 0 0-4-4H6a4 4 0 0 0-4 4v2" /><circle cx="9" cy="7" r="4" /><path d="M22 21v-2a4 4 0 0 0-3-3.87" /><path d="M16 3.13a4 4 0 0 1 0 7.75" /></svg>
          <svg v-else-if="k.icon === 'flame'" viewBox="0 0 24 24" width="20" height="20" fill="none" stroke="currentColor" stroke-width="1.9" stroke-linecap="round" stroke-linejoin="round"><path d="M8.5 14.5A2.5 2.5 0 0 0 11 12c0-1.38-.5-2-1-3-1.072-2.143-.224-4.054 2-6 .5 2.5 2 4.9 4 6.5 2 1.6 3 3.5 3 5.5a7 7 0 1 1-14 0c0-1.153.433-2.294 1-3a2.5 2.5 0 0 0 2.5 2.5z" /></svg>
          <svg v-else viewBox="0 0 24 24" width="20" height="20" fill="none" stroke="currentColor" stroke-width="1.9" stroke-linecap="round" stroke-linejoin="round"><path d="M21 15a2 2 0 0 1-2 2H7l-4 4V5a2 2 0 0 1 2-2h14a2 2 0 0 1 2 2z" /></svg>
        </div>
      </div>
    </section>

    <!-- ==================== Row 2：主机性能状态（圆形环形进度） ==================== -->
    <section class="b-card host-card">
      <div class="card-head">
        <div>
          <h3 class="card-title">主机性能状态</h3>
          <div class="card-sub">实时负载、CPU、内存与磁盘占用率</div>
        </div>
      </div>

      <div class="gauges-grid">
        <div v-for="g in gauges" :key="g.key" class="gauge-item">
          <div class="ring-wrap">
            <svg class="ring-svg" viewBox="0 0 132 132" aria-hidden="true">
              <circle class="ring-track" cx="66" cy="66" :r="RING_R" />
              <circle
                v-if="g.ok && g.value > 0"
                class="ring-bar"
                cx="66"
                cy="66"
                :r="RING_R"
                :stroke-dasharray="ringDash(g.value)"
                transform="rotate(-90 66 66)"
              />
            </svg>
            <div class="ring-center">
              <b>{{ g.display }}</b><i v-if="g.display !== '—' && g.unit">{{ g.unit }}</i>
            </div>
          </div>
          <div class="gauge-name">{{ g.label }}</div>
          <div class="gauge-spec">{{ g.sub }}</div>
        </div>
      </div>
    </section>

    <!-- ==================== Row 3：左柱状图 + 站点概述 | 右平滑面积访问量图 ==================== -->
    <section class="charts-row">
      <!-- 左卡片：柱状图 + 站点概述 4 项数字 -->
      <div class="b-card overview-card">
        <div class="bar-chart-box">
          <div v-if="!barChart" class="chart-empty">暂无访问记录</div>
          <svg v-else class="svg-chart" :viewBox="`0 0 ${BAR_W} ${BAR_H}`" role="img" aria-label="近 9 天访问柱状图">
            <defs>
              <linearGradient id="ovBarGrad" x1="0" y1="0" x2="0" y2="1">
                <stop offset="0%" stop-color="var(--accent)" stop-opacity="0.58" />
                <stop offset="100%" stop-color="var(--accent)" stop-opacity="1" />
              </linearGradient>
            </defs>
            <g class="grid-lines">
              <template v-for="t in barChart.ticks" :key="t.v">
                <line :x1="BAR_PAD.left" :x2="BAR_W - BAR_PAD.right" :y1="t.y" :y2="t.y" />
                <text :x="BAR_PAD.left - 8" :y="t.y + 4" text-anchor="end">{{ t.v }}</text>
              </template>
            </g>
            <g v-for="(b, idx) in barChart.bars" :key="b.day">
              <rect
                class="bar-rect"
                :class="{ 'is-empty': b.empty, 'is-hover': hoverBarIdx === idx }"
                :x="b.x"
                :y="b.y"
                :width="b.w"
                :height="b.h"
                rx="5"
                @mouseenter="hoverBarIdx = idx"
                @mouseleave="hoverBarIdx = -1"
              >
                <title>{{ b.day }}：{{ b.views }} 浏览 / {{ b.visitors }} 访客</title>
              </rect>
              <text class="axis-x" :x="b.cx" :y="BAR_H - 6" text-anchor="middle">{{ b.label }}</text>
            </g>
          </svg>
        </div>

        <div class="ov-summary">
          <div class="ov-summary-title">站点概述</div>
          <div class="ov-summary-delta">
            近 14 天浏览
            <em :class="weekDeltaPositive ? 'up' : 'down'">{{ weekDelta || `${totalViews} 次` }}</em>
            <span v-if="hoverBarIdx >= 0 && barChart" class="ov-hover-chip">
              {{ barChart.bars[hoverBarIdx].fullLabel }} · {{ barChart.bars[hoverBarIdx].views }} 浏览 / {{ barChart.bars[hoverBarIdx].visitors }} 访客
            </span>
          </div>
          <p class="ov-summary-desc">聚合站点内容规模与近两周访客动态，所有指标实时从数据库读取。</p>

          <div class="mini-metrics">
            <div class="mini-metric">
              <b>{{ counts.users }}</b>
              <span>总用户量</span>
            </div>
            <div class="mini-metric">
              <b>{{ totalViews }}</b>
              <span>14日浏览</span>
            </div>
            <div class="mini-metric">
              <b>{{ counts.posts }}</b>
              <span>发布文章</span>
            </div>
            <div class="mini-metric">
              <b>{{ counts.moments }}</b>
              <span>动态说说</span>
            </div>
          </div>
        </div>
      </div>

      <!-- 右卡片：访问量平滑面积曲线图 -->
      <div class="b-card traffic-card">
        <div class="card-head">
          <div>
            <h3 class="card-title">访问量</h3>
            <div class="card-sub">
              近 14 天累计
              <em class="up">{{ lineMode === 'views' ? `${totalViews} 次浏览` : `${totalVisitors} 位访客` }}</em>
              <span v-if="hoverLineIdx >= 0 && lineChart" class="ov-hover-chip">
                {{ lineChart.points[hoverLineIdx].day }} · {{ lineChart.points[hoverLineIdx].views }} PV / {{ lineChart.points[hoverLineIdx].visitors }} UV
              </span>
            </div>
          </div>
          <div class="seg-ctrl" role="tablist">
            <button type="button" :class="{ on: lineMode === 'views' }" @click="lineMode = 'views'">浏览量</button>
            <button type="button" :class="{ on: lineMode === 'visitors' }" @click="lineMode = 'visitors'">访客数</button>
          </div>
        </div>

        <div class="line-chart-box">
          <div v-if="!lineChart" class="chart-empty">还没有访问数据</div>
          <svg v-else class="svg-chart" :viewBox="`0 0 ${LINE_W} ${LINE_H}`" role="img" aria-label="近 14 天访问量平滑折线图">
            <defs>
              <linearGradient id="ovAreaGrad" x1="0" y1="0" x2="0" y2="1">
                <stop offset="0%" stop-color="var(--accent)" stop-opacity="0.22" />
                <stop offset="100%" stop-color="var(--accent)" stop-opacity="0.01" />
              </linearGradient>
            </defs>
            <g class="grid-lines">
              <template v-for="t in lineChart.ticks" :key="t.v">
                <line :x1="LINE_PAD.left" :x2="LINE_W - LINE_PAD.right" :y1="t.y" :y2="t.y" />
                <text :x="LINE_PAD.left - 8" :y="t.y + 4" text-anchor="end">{{ t.v }}</text>
              </template>
            </g>
            <path class="spline-area" :d="lineChart.area" />
            <path class="spline-line" :d="lineChart.line" />

            <!-- 悬停竖向参考线 -->
            <line
              v-if="hoverLineIdx >= 0"
              class="hover-guide"
              :x1="lineChart.points[hoverLineIdx].x"
              :x2="lineChart.points[hoverLineIdx].x"
              :y1="LINE_PAD.top"
              :y2="lineChart.baseY"
            />

            <g v-for="(pt, idx) in lineChart.points" :key="pt.day">
              <circle
                v-if="hoverLineIdx === idx"
                class="spline-dot-active"
                :cx="pt.x"
                :cy="pt.y"
                r="4.5"
              />
              <!-- 透明交互热区 -->
              <circle
                class="spline-hit"
                :cx="pt.x"
                :cy="pt.y"
                r="14"
                @mouseenter="hoverLineIdx = idx"
                @mouseleave="hoverLineIdx = -1"
              >
                <title>{{ pt.day }}：{{ pt.views }} 浏览 / {{ pt.visitors }} 访客</title>
              </circle>
              <text v-if="pt.showLabel" class="axis-x" :x="pt.x" :y="LINE_H - 8" text-anchor="middle">{{ pt.label }}</text>
            </g>
          </svg>
        </div>
      </div>
    </section>

    <!-- ==================== Row 4：3 列底部 Bento（表格 | 站点信息 | 待办备忘） ==================== -->
    <section class="bottom-row">
      <!-- 左卡片：新用户 / 最近文章 -->
      <div class="b-card list-card">
        <div class="card-head">
          <div>
            <h3 class="card-title">
              {{ tableTab === 'users' ? '新用户' : '最近文章' }}
            </h3>
            <div class="card-sub">
              <template v-if="tableTab === 'users'">共 <em class="up">{{ counts.users }}</em> 位成员</template>
              <template v-else>最近更新的 {{ recentPosts.length }} 篇文章</template>
            </div>
          </div>

          <div class="seg-ctrl" role="tablist">
            <button type="button" :class="{ on: tableTab === 'users' }" @click="tableTab = 'users'">新用户</button>
            <button type="button" :class="{ on: tableTab === 'posts' }" @click="tableTab = 'posts'">最近文章</button>
          </div>
        </div>

        <!-- Tab 1：新用户表格 -->
        <div v-if="tableTab === 'users'" class="clean-table-wrap">
          <div v-if="!recentUsers.length" class="mini-empty">暂无用户数据</div>
          <table v-else class="clean-table">
            <thead>
              <tr>
                <th>用户</th>
                <th>角色</th>
                <th>评论</th>
                <th>活跃度</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="u in recentUsers" :key="u.id">
                <td>
                  <div class="u-cell">
                    <span class="avatar" style="--avatar-size: 30px">
                      <img v-if="u.avatar" :src="u.avatar" alt="" />
                      <span v-else class="avatar-letter">{{ (cleanName(u.nickname) || u.email || '?')[0] }}</span>
                    </span>
                    <div class="u-meta">
                      <b>{{ cleanName(u.nickname) || '未命名' }}</b>
                      <small>{{ u.email }}</small>
                    </div>
                  </div>
                </td>
                <td>
                  <span class="pill" :class="u.role === 'admin' ? 'is-blue' : ''">{{ u.role === 'admin' ? '站长' : '用户' }}</span>
                </td>
                <td class="mono">{{ u.commentCount || 0 }}</td>
                <td class="prog-cell">
                  <div class="prog-bar"><i :style="{ width: userProgress(u) + '%' }"></i></div>
                </td>
              </tr>
            </tbody>
          </table>
        </div>

        <!-- Tab 2：最近文章表格 -->
        <div v-else class="clean-table-wrap">
          <div v-if="!recentPosts.length" class="mini-empty">暂无文章</div>
          <table v-else class="clean-table">
            <thead>
              <tr>
                <th>标题</th>
                <th>状态</th>
                <th>点赞</th>
                <th>更新时间</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="p in recentPosts" :key="p.id">
                <td class="post-title-cell">
                  <router-link :to="`/admin/posts/${p.id}/edit`">{{ p.title }}</router-link>
                </td>
                <td>
                  <span class="pill" :class="p.status === 'published' ? 'is-blue' : ''">{{ p.status === 'published' ? '已发布' : '草稿' }}</span>
                </td>
                <td class="mono">{{ p.likes || 0 }}</td>
                <td class="mono muted">{{ formatDate(p.updatedAt) }}</td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>

      <!-- 中卡片：站点信息（对应截图「动态」列） -->
      <div class="b-card feed-card">
        <div class="card-head">
          <div>
            <h3 class="card-title">站点信息</h3>
            <div class="card-sub">运行状态 <em class="up">正常</em></div>
          </div>
          <span class="ver-tag">{{ info.version || 'dev' }}</span>
        </div>

        <ul class="info-feed">
          <li v-for="r in infoRows" :key="r.label">
            <span class="feed-key">{{ r.label }}</span>
            <span class="feed-val" :title="r.value">{{ r.value }}</span>
          </li>
        </ul>
      </div>

      <!-- 右卡片：待办备忘（对应截图「代办事项」列） -->
      <div class="b-card memo-card">
        <div class="card-head">
          <div>
            <h3 class="card-title">待办备忘</h3>
            <div class="card-sub">
              <template v-if="memoState === 'saving'">正在保存…</template>
              <template v-else-if="memoState === 'saved'">已自动保存 <em class="up">{{ memoAt }}</em></template>
              <template v-else-if="memoState === 'error'"><em class="down">保存失败</em></template>
              <template v-else>自动同步至数据库</template>
            </div>
          </div>
          <button type="button" class="memo-btn" @click="saveMemo">保存</button>
        </div>

        <textarea
          v-model="memo"
          class="memo-area"
          maxlength="5000"
          placeholder="记录今日待办、写作灵感或维护清单…&#10;停止输入 1.2 秒后自动保存"
          @input="onMemoInput"
        ></textarea>
        <div class="memo-foot">
          <span>{{ memo.length }} / 5000</span>
          <span>持久化存储</span>
        </div>
      </div>
    </section>
  </div>
</template>

<style scoped>
.ov-board {
  display: flex;
  flex-direction: column;
  gap: 16px;
  max-width: 1440px;
  margin: 0 auto;
}
.ov-error { color: var(--adm-red); font-size: 13px; }

/* 通用纯白卡片（无阴影无荧光） */
.b-card {
  background: var(--adm-card);
  border: 1px solid var(--adm-border);
  border-radius: 12px;
  padding: 18px 20px;
  min-width: 0;
}

.card-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 14px;
}
.card-title {
  font-size: 15.5px;
  font-weight: 700;
  color: var(--adm-text);
  line-height: 1.35;
}
.card-sub {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 6px;
  font-size: 12px;
  color: var(--adm-muted);
  margin-top: 3px;
}
.up { font-style: normal; color: var(--adm-blue); font-weight: 600; font-family: var(--font-mono); }
.down { font-style: normal; color: var(--adm-red); font-weight: 600; font-family: var(--font-mono); }

/* 分段切换器（对应截图 本月 | 上月 | 今年） */
.seg-ctrl {
  display: inline-flex;
  border: 1px solid var(--adm-border);
  border-radius: 8px;
  overflow: hidden;
  background: var(--adm-card);
  flex-shrink: 0;
}
.seg-ctrl button {
  border: none;
  border-right: 1px solid var(--adm-border);
  background: transparent;
  color: var(--adm-muted);
  font: inherit;
  font-size: 12px;
  padding: 5px 11px;
  cursor: pointer;
  transition: background 0.14s ease, color 0.14s ease;
}
.seg-ctrl button:last-child { border-right: none; }
.seg-ctrl button:hover { color: var(--adm-text); }
.seg-ctrl button.on {
  color: var(--adm-blue);
  background: var(--adm-blue-soft);
  font-weight: 600;
}

/* ==================== Row 1：KPI 卡片 ==================== */
.kpi-row {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 16px;
}
.kpi-card {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 14px;
  padding: 18px 20px;
}
.kpi-left { min-width: 0; }
.kpi-val {
  font-size: 27px;
  font-weight: 700;
  line-height: 1.15;
  color: var(--adm-text);
  font-variant-numeric: tabular-nums;
  margin-bottom: 8px;
}
.kpi-sub {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 12.5px;
  color: var(--adm-muted);
  white-space: nowrap;
}
.kpi-ico {
  width: 44px;
  height: 44px;
  border-radius: 11px;
  background: var(--adm-blue-soft);
  color: var(--adm-blue);
  display: inline-flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
}

/* ==================== Row 2：双栏图表 ==================== */
.charts-row {
  display: grid;
  grid-template-columns: minmax(0, 1fr) minmax(0, 1.16fr);
  gap: 16px;
  align-items: stretch;
}
.overview-card,
.traffic-card {
  display: flex;
  flex-direction: column;
}

.bar-chart-box { width: 100%; }
.line-chart-box { flex: 1; display: flex; align-items: center; }
.chart-empty {
  width: 100%;
  text-align: center;
  color: var(--adm-muted);
  font-size: 13px;
  padding: 70px 0;
}
.svg-chart {
  width: 100%;
  height: auto;
  display: block;
  overflow: visible;
}

.grid-lines line {
  stroke: var(--adm-border);
  stroke-width: 1;
  stroke-dasharray: 3 3;
}
.grid-lines text,
.axis-x {
  fill: var(--adm-muted);
  font-size: 11px;
  font-family: var(--font-mono);
}

.bar-rect {
  fill: url(#ovBarGrad);
  transition: opacity 0.15s ease;
  cursor: pointer;
}
.bar-rect.is-empty {
  fill: var(--adm-border);
}
.bar-rect.is-hover { opacity: 0.85; }

.spline-area { fill: url(#ovAreaGrad); }
.spline-line {
  fill: none;
  stroke: var(--adm-blue);
  stroke-width: 2.2;
  stroke-linecap: round;
  stroke-linejoin: round;
}
.hover-guide {
  stroke: color-mix(in srgb, var(--adm-blue) 45%, transparent);
  stroke-width: 1;
  stroke-dasharray: 3 3;
}
.spline-dot-active {
  fill: var(--adm-card);
  stroke: var(--adm-blue);
  stroke-width: 2.4;
}
.spline-hit { fill: transparent; cursor: pointer; }

/* 左图下方概述与 4 项小指标 */
.ov-summary {
  margin-top: 10px;
  padding-top: 12px;
  border-top: 1px solid var(--adm-border);
}
.ov-summary-title {
  font-size: 15.5px;
  font-weight: 700;
  color: var(--adm-text);
  margin-bottom: 4px;
}
.ov-summary-delta {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 6px;
  font-size: 12.5px;
  color: var(--adm-muted);
  margin-bottom: 6px;
}
.ov-hover-chip {
  font-family: var(--font-mono);
  font-size: 11px;
  color: var(--adm-blue);
  background: var(--adm-blue-soft);
  padding: 1px 7px;
  border-radius: 999px;
}
.ov-summary-desc {
  font-size: 12.5px;
  color: var(--adm-muted);
  line-height: 1.6;
  margin-bottom: 14px;
}
.mini-metrics {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 10px;
}
.mini-metric {
  display: flex;
  flex-direction: column;
  gap: 3px;
}
.mini-metric b {
  font-size: 20px;
  font-weight: 700;
  line-height: 1.2;
  color: var(--adm-text);
  font-variant-numeric: tabular-nums;
}
.mini-metric span {
  font-size: 12px;
  color: var(--adm-muted);
}

/* ==================== Row 3：主机性能环形进度 ==================== */
.gauges-grid {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 16px;
  padding: 4px 0 2px;
}
.gauge-item {
  display: flex;
  flex-direction: column;
  align-items: center;
  text-align: center;
  padding: 6px 8px;
}
.ring-wrap {
  position: relative;
  width: 118px;
  height: 118px;
  margin-bottom: 10px;
}
.ring-svg {
  width: 100%;
  height: 100%;
  display: block;
}
.ring-track {
  fill: none;
  stroke: var(--adm-bg);
  stroke-width: 9;
}
.ring-bar {
  fill: none;
  stroke: var(--adm-blue);
  stroke-width: 9;
  stroke-linecap: round;
  transition: stroke-dasharray 0.45s ease;
}
.ring-center {
  position: absolute;
  inset: 0;
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 1px;
  font-family: var(--font-mono);
  color: var(--adm-text);
}
.ring-center b {
  font-size: 21px;
  font-weight: 700;
  line-height: 1;
  font-variant-numeric: tabular-nums;
}
.ring-center i {
  font-style: normal;
  font-size: 12px;
  color: var(--adm-muted);
  margin-top: 4px;
}
.gauge-name {
  font-size: 13.5px;
  font-weight: 700;
  color: var(--adm-text);
  margin-bottom: 3px;
}
.gauge-spec {
  font-size: 12px;
  color: var(--adm-muted);
  font-family: var(--font-mono);
}

/* ==================== Row 4：底部 3 列 Bento ==================== */
.bottom-row {
  display: grid;
  grid-template-columns: minmax(0, 1.4fr) minmax(0, 0.98fr) minmax(0, 0.92fr);
  gap: 16px;
  align-items: stretch;
}
.list-card,
.feed-card,
.memo-card {
  display: flex;
  flex-direction: column;
}

.clean-table-wrap { overflow-x: auto; flex: 1; }
.clean-table {
  width: 100%;
  border-collapse: collapse;
  font-size: 13px;
}
.clean-table th {
  text-align: left;
  font-size: 12px;
  font-weight: 500;
  color: var(--adm-muted);
  padding: 6px 8px 10px;
  border-bottom: 1px solid var(--adm-border);
  white-space: nowrap;
}
.clean-table td {
  padding: 10px 8px;
  border-bottom: 1px solid color-mix(in srgb, var(--adm-border) 70%, transparent);
  color: var(--adm-text);
  vertical-align: middle;
  white-space: nowrap;
}
.clean-table tbody tr:last-child td { border-bottom: none; }

.u-cell { display: flex; align-items: center; gap: 10px; }
.u-meta { display: flex; flex-direction: column; min-width: 0; }
.u-meta b { font-size: 13px; font-weight: 600; color: var(--adm-text); line-height: 1.3; }
.u-meta small {
  font-size: 11.5px;
  color: var(--adm-muted);
  max-width: 150px;
  overflow: hidden;
  text-overflow: ellipsis;
}

.post-title-cell {
  max-width: 210px;
  overflow: hidden;
  text-overflow: ellipsis;
}
.post-title-cell a {
  color: var(--adm-text);
  font-weight: 600;
  text-decoration: none;
}
.post-title-cell a:hover { color: var(--adm-blue); }

.fw-600 { font-weight: 600; }
.muted { color: var(--adm-muted); font-size: 12px; }
.mono { font-family: var(--font-mono); font-size: 12.5px; font-variant-numeric: tabular-nums; }

.pill {
  display: inline-block;
  font-size: 11.5px;
  padding: 2px 8px;
  border-radius: 6px;
  background: var(--adm-bg);
  color: var(--adm-muted);
}
.pill.is-blue { background: var(--adm-blue-soft); color: var(--adm-blue); font-weight: 600; }
.pill.is-green { background: rgba(22, 163, 74, 0.1); color: var(--adm-green); font-weight: 600; }

.prog-cell { width: 110px; }
.prog-bar {
  width: 100%;
  height: 6px;
  border-radius: 999px;
  background: var(--adm-bg);
  overflow: hidden;
}
.prog-bar i {
  display: block;
  height: 100%;
  border-radius: 999px;
  background: var(--adm-blue);
  transition: width 0.35s ease;
}
.prog-bar i.is-warn { background: #f59e0b; }
.prog-bar i.is-danger { background: var(--adm-red); }

.mini-empty {
  text-align: center;
  color: var(--adm-muted);
  font-size: 13px;
  padding: 40px 0;
}

/* 中栏：站点信息列表 */
.ver-tag {
  font-family: var(--font-mono);
  font-size: 11.5px;
  color: var(--adm-blue);
  background: var(--adm-blue-soft);
  padding: 3px 9px;
  border-radius: 6px;
}
.info-feed {
  list-style: none;
  padding: 0;
  margin: 0;
  display: flex;
  flex-direction: column;
}
.info-feed li {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 10px 0;
  border-bottom: 1px solid color-mix(in srgb, var(--adm-border) 75%, transparent);
  font-size: 13px;
}
.info-feed li:last-child { border-bottom: none; }
.feed-key { color: var(--adm-muted); flex-shrink: 0; }
.feed-val {
  color: var(--adm-text);
  font-family: var(--font-mono);
  font-size: 12.5px;
  text-align: right;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

/* 右栏：待办备忘 */
.memo-btn {
  border: 1px solid var(--adm-border);
  background: var(--adm-card);
  color: var(--adm-blue);
  font: inherit;
  font-size: 12px;
  font-weight: 600;
  padding: 4px 12px;
  border-radius: 7px;
  cursor: pointer;
  transition: background 0.15s ease, border-color 0.15s ease;
}
.memo-btn:hover {
  background: var(--adm-blue-soft);
  border-color: color-mix(in srgb, var(--adm-blue) 40%, var(--adm-border));
}
.memo-area {
  flex: 1;
  width: 100%;
  min-height: 170px;
  resize: none;
  border: 1px solid var(--adm-border);
  border-radius: 10px;
  padding: 11px 12px;
  background: var(--adm-bg);
  color: var(--adm-text);
  font: inherit;
  font-size: 13px;
  line-height: 1.65;
  outline: none;
  transition: border-color 0.15s ease, background 0.15s ease;
}
.memo-area:focus {
  border-color: var(--adm-blue);
  background: var(--adm-card);
}
.memo-foot {
  display: flex;
  justify-content: space-between;
  margin-top: 8px;
  font-size: 11.5px;
  color: var(--adm-muted);
  font-family: var(--font-mono);
}

/* 响应式 */
@media (max-width: 1180px) {
  .kpi-row { grid-template-columns: repeat(2, minmax(0, 1fr)); }
  .charts-row { grid-template-columns: 1fr; }
  .gauges-grid { grid-template-columns: repeat(2, minmax(0, 1fr)); }
  .bottom-row { grid-template-columns: 1fr; }
}
@media (max-width: 600px) {
  .kpi-row { grid-template-columns: 1fr; }
  .mini-metrics { grid-template-columns: repeat(2, minmax(0, 1fr)); }
}
</style>
