<script setup>
// ============================================================
// AdminBackupView.vue —— 后台「备份与迁移」
//
// 两件事：
//   ① 把当前数据导出成一个 zip（数据库 + 文章正文 + 上传文件，可勾选）
//   ② 上传一个备份 zip 并恢复（**整体替换**，需要输入确认词）
//
// 导出的下载走 fetch + Blob 而不是直接用 <a href>：
// 导出接口要带 Authorization 头，浏览器直接导航是不会带上的。
// 代价是文件要先落在内存里 —— 所以特别大的站（几百 MB 以上）建议改用
// 服务端的 `backup` 命令，那一份是直接流式写盘的。
// ============================================================

import { computed, onMounted, ref } from 'vue'
import { api } from '../api'
import { useToast } from '../composables/useToast'

const { toast } = useToast()

const loading = ref(true)
const info = ref(null)

// ---------- 导出 ----------
const wantDB = ref(true)
const wantPosts = ref(true)
const wantUploads = ref(true)
const exporting = ref(false)

// ---------- 恢复 ----------
const CONFIRM_WORD = 'REPLACE'
const fileInput = ref(null)
const picked = ref(null) // 选中的 File
const confirmText = ref('')
const restoring = ref(false)
const report = ref(null)

const parts = computed(() => {
  const out = []
  if (wantDB.value) out.push('db')
  if (wantPosts.value) out.push('posts')
  if (wantUploads.value) out.push('uploads')
  return out
})
const canExport = computed(() => parts.value.length > 0 && !exporting.value)
const canRestore = computed(
  () => !!picked.value && confirmText.value.trim() === CONFIRM_WORD && !restoring.value
)

// 本次导出的大致体积（数据库部分很小，主要看文件）
const exportSize = computed(() => {
  if (!info.value) return 0
  let n = 0
  if (wantPosts.value) n += info.value.postsBytes || 0
  if (wantUploads.value) n += info.value.uploadsBytes || 0
  return n
})

function human(bytes) {
  const n = Number(bytes) || 0
  if (n < 1024) return n + ' B'
  const units = ['KB', 'MB', 'GB', 'TB']
  let v = n
  for (const u of units) {
    v /= 1024
    if (v < 1024) return v.toFixed(1) + ' ' + u
  }
  return v.toFixed(1) + ' PB'
}

async function load() {
  loading.value = true
  try {
    info.value = await api.backupInfo()
  } catch (e) {
    toast.error(e.message)
  } finally {
    loading.value = false
  }
}
onMounted(load)

// ---------- 导出 ----------
async function doExport() {
  if (!canExport.value) return
  exporting.value = true
  try {
    // 手动带上 JWT：这是唯一一处不能走 request() 的接口（要拿二进制）
    const res = await fetch(api.backupExportUrl(parts.value.join(',')), {
      headers: { Authorization: 'Bearer ' + (localStorage.getItem('token') || '') }
    })
    if (!res.ok) {
      let msg = `导出失败 (${res.status})`
      try {
        const j = await res.json()
        if (j.error) msg = j.error
      } catch {
        /* 非 JSON 响应，用默认文案 */
      }
      throw new Error(msg)
    }
    const blob = await res.blob()
    const name = filenameFrom(res.headers.get('Content-Disposition'))
    const url = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = name
    document.body.appendChild(a)
    a.click()
    a.remove()
    // 立刻 revoke 会让部分浏览器来不及开始下载，延后一点
    setTimeout(() => URL.revokeObjectURL(url), 10000)
    toast.success(`已导出 ${name}（${human(blob.size)}）`)
  } catch (e) {
    toast.error(e.message)
  } finally {
    exporting.value = false
  }
}

// 从 Content-Disposition 里取文件名，取不到就自己拼一个
function filenameFrom(header) {
  const m = /filename="?([^";]+)"?/.exec(header || '')
  if (m) return m[1]
  const t = new Date()
  const p = (n) => String(n).padStart(2, '0')
  return `rinblog-backup-${t.getFullYear()}${p(t.getMonth() + 1)}${p(t.getDate())}-${p(t.getHours())}${p(t.getMinutes())}${p(t.getSeconds())}.zip`
}

// ---------- 恢复 ----------
function pickFile() {
  fileInput.value && fileInput.value.click()
}
function onFile(e) {
  const f = e.target.files && e.target.files[0]
  e.target.value = ''
  if (!f) return
  if (!/\.zip$/i.test(f.name)) return toast.error('请选择 .zip 备份文件')
  picked.value = f
  report.value = null
}

async function doRestore() {
  if (!canRestore.value) return
  restoring.value = true
  report.value = null
  try {
    const d = await api.importBackup(picked.value, confirmText.value.trim())
    report.value = d.report || null
    confirmText.value = ''
    picked.value = null
    toast.success('恢复完成，数据已替换为备份内容')
    load() // 概览重新统计
  } catch (e) {
    toast.error(e.message)
  } finally {
    restoring.value = false
  }
}

// 概览里的表名排序：行数多的在前
const tableRows = computed(() => {
  const t = (info.value && info.value.tables) || {}
  return Object.entries(t).sort((a, b) => b[1] - a[1] || a[0].localeCompare(b[0]))
})
</script>

<template>
  <div class="adm-page">
    <header class="adm-hero">
      <div class="adm-hero-text">
        <span class="adm-kicker">Backup &amp; Migrate</span>
        <h1><span class="title-bar"></span>备份与迁移</h1>
        <p>把整站数据打包成一份 zip 归档，或从备份整体恢复。换服务器时在新机器上执行一次恢复，数据库、文章正文与上传图片即可一并迁入。</p>
      </div>
      <div class="adm-hero-actions">
        <button class="btn btn-ghost" type="button" :disabled="loading" @click="load">
          🔄 刷新数据概览
        </button>
      </div>
    </header>

    <div v-if="loading" class="adm-state">加载中…</div>

    <template v-else-if="info">
      <!-- ================= ① 数据概览 ================= -->
      <section class="adm-section">
        <div class="adm-section-head">
          <h2><span class="title-bar"></span>数据概览</h2>
          <span class="en">Snapshot</span>
          <span class="sub">当前站点可备份的数据规模</span>
        </div>

        <div class="adm-card">
          <div class="snap-stats">
            <div class="snap-stat">
              <span class="snap-ico" aria-hidden="true">🗃️</span>
              <div class="snap-meta">
                <b>{{ info.totalRows }}</b>
                <span>数据库记录 · {{ tableRows.length }} 张表</span>
              </div>
            </div>
            <div class="snap-stat">
              <span class="snap-ico" aria-hidden="true">📝</span>
              <div class="snap-meta">
                <b>{{ info.posts }}</b>
                <span>文章正文 · {{ human(info.postsBytes) }}</span>
              </div>
            </div>
            <div class="snap-stat">
              <span class="snap-ico" aria-hidden="true">🖼️</span>
              <div class="snap-meta">
                <b>{{ info.uploads }}</b>
                <span>上传文件 · {{ human(info.uploadsBytes) }}</span>
              </div>
            </div>
          </div>

          <div v-if="tableRows.length" class="tables">
            <span v-for="[name, n] in tableRows" :key="name" class="tbl">
              {{ name }}<em>{{ n }}</em>
            </span>
          </div>
        </div>
      </section>

      <!-- ================= ② 导出与恢复（左右平铺） ================= -->
      <section class="adm-section">
        <div class="adm-section-head">
          <h2><span class="title-bar"></span>导出与恢复</h2>
          <span class="en">Export &amp; Restore</span>
          <span class="sub">按需勾选导出，或上传 .zip 归档整体替换</span>
        </div>

        <div class="adm-grid cols-2">
          <!-- 左：导出备份 -->
          <div class="adm-card">
            <div class="adm-card-head">
              <span class="adm-ico" aria-hidden="true">📤</span>
              <div class="adm-card-title">
                <h3>导出备份</h3>
                <p>生成包含 <code>manifest.json</code>、<code>db/*.ndjson</code>、<code>posts/</code> 与 <code>uploads/</code> 的 zip 归档。</p>
              </div>
            </div>

            <div class="adm-card-body">
              <div class="adm-choices">
                <label class="adm-choice" :class="{ on: wantDB }">
                  <input type="checkbox" v-model="wantDB" />
                  <span class="adm-choice-body">
                    <b>数据库（{{ info.totalRows }} 行 / {{ tableRows.length }} 张表）</b>
                    <small>用户、文章元数据、说说、评论、私信与站点设置</small>
                  </span>
                </label>

                <label class="adm-choice" :class="{ on: wantPosts, disabled: !info.posts }">
                  <input type="checkbox" v-model="wantPosts" :disabled="!info.posts" />
                  <span class="adm-choice-body">
                    <b>文章正文（{{ info.posts }} 个文件 · {{ human(info.postsBytes) }}）</b>
                    <small>不勾选则恢复后文章只保留标题和摘要</small>
                  </span>
                </label>

                <label class="adm-choice" :class="{ on: wantUploads, disabled: !info.uploads }">
                  <input type="checkbox" v-model="wantUploads" :disabled="!info.uploads" />
                  <span class="adm-choice-body">
                    <b>上传文件（{{ info.uploads }} 个文件 · {{ human(info.uploadsBytes) }}）</b>
                    <small>文章封面、说说配图、背景图与用户头像</small>
                  </span>
                </label>
              </div>
            </div>

            <div class="adm-card-foot">
              <span class="adm-hint">
                预计体积约 <strong>{{ human(exportSize) }}</strong>（不含数据库文本）
              </span>
              <div class="btns">
                <button class="btn-sm" :disabled="!canExport" @click="doExport">
                  {{ exporting ? '正在打包…' : '⬇️ 下载备份' }}
                </button>
              </div>
            </div>
          </div>

          <!-- 右：从备份恢复 -->
          <div class="adm-card danger">
            <div class="adm-card-head">
              <span class="adm-ico" aria-hidden="true">📥</span>
              <div class="adm-card-title">
                <h3>从备份恢复</h3>
                <p>上传备份归档并整体覆盖本机数据；执行前建议先在左侧导出一份当前快照。</p>
              </div>
            </div>

            <div class="adm-card-body restore-body">
              <div class="warn">
                <strong>破坏性操作：</strong>恢复会<strong>清空当前数据库与文件</strong>并替换为备份内容，无法撤销。
              </div>

              <div class="file-drop" :class="{ picked: !!picked }" @click="pickFile">
                <input ref="fileInput" type="file" accept=".zip,application/zip" class="hidden-file" @change="onFile" />
                <div class="file-drop-main">
                  <span class="file-ico" aria-hidden="true">📦</span>
                  <div class="file-meta">
                    <b v-if="picked">{{ picked.name }}</b>
                    <b v-else>点击选择 .zip 备份文件</b>
                    <small v-if="picked">文件大小 {{ human(picked.size) }} · 点击可重新选择</small>
                    <small v-else>仅支持本站导出的 .zip 归档</small>
                  </div>
                </div>
                <button class="btn-sm ghost" type="button" @click.stop="pickFile">
                  {{ picked ? '更换' : '浏览…' }}
                </button>
              </div>

              <label class="m-field confirm-field">
                <span>输入确认词 <code>{{ CONFIRM_WORD }}</code> 解锁恢复按钮</span>
                <input
                  v-model="confirmText"
                  class="adm-input mono"
                  type="text"
                  autocomplete="off"
                  :placeholder="`请输入 ${CONFIRM_WORD}`"
                />
              </label>

              <!-- 恢复完成报告 -->
              <div v-if="report" class="report">
                <h4>✅ 恢复完成（备份时间：{{ report.manifest.createdAt }}）</h4>
                <p>已写入文章正文 {{ report.posts }} 个 · 上传文件 {{ report.uploads }} 个</p>
                <div class="tables">
                  <span v-for="(n, name) in report.tables" :key="name" class="tbl">{{ name }}<em>{{ n }}</em></span>
                </div>
                <p v-if="report.missing && report.missing.length" class="warn-line">
                  ⚠️ 备份与本机对不上的表：{{ report.missing.join('、') }}
                </p>
              </div>
            </div>

            <div class="adm-card-foot">
              <span class="adm-hint">
                {{ canRestore ? '确认无误，可执行恢复' : `需选定文件并输入 ${CONFIRM_WORD}` }}
              </span>
              <div class="btns">
                <button class="btn-sm danger-solid" :disabled="!canRestore" @click="doRestore">
                  {{ restoring ? '正在恢复…' : '♻️ 恢复并覆盖' }}
                </button>
              </div>
            </div>
          </div>
        </div>
      </section>

      <!-- ================= ③ 命令行迁移 ================= -->
      <section class="adm-section">
        <div class="adm-section-head">
          <h2><span class="title-bar"></span>命令行迁移</h2>
          <span class="en">CLI Guide</span>
          <span class="sub">适合几百 MB 以上大体积站点或尚未启动后台的新服务器</span>
        </div>

        <div class="adm-card">
          <div class="cli-grid">
            <div class="cli-col">
              <span class="adm-label">常用命令（流式写盘，不占浏览器内存）</span>
              <pre class="code"># 1. 完整导出（无需启动 Web 服务）
blog-server backup /path/backup-20260926.zip

# 2. 仅备份数据库与文章正文
blog-server backup out.zip db,posts

# 3. 在新机器上整体恢复（REPLACE 为必填确认词）
blog-server restore /path/backup-20260926.zip REPLACE</pre>
            </div>

            <div class="cli-col">
              <span class="adm-label">新服务器迁移顺序</span>
              <ol class="cli-steps">
                <li><b>准备环境</b><span>上传二进制并配置好 <code>DB_*</code> 数据库环境变量。</span></li>
                <li><b>初始化表结构</b><span>首次运行一次服务让程序自动建表，随后停止服务。</span></li>
                <li><b>执行恢复</b><span>运行 <code>blog-server restore 备份包.zip REPLACE</code> 导入全部数据与文件。</span></li>
                <li><b>启动站点</b><span>正常启动服务，登录后台检查页面与图片显示。</span></li>
              </ol>
            </div>
          </div>
        </div>
      </section>
    </template>
  </div>
</template>

<style scoped>
/* ---------- 数据概览三列指标 ---------- */
.snap-stats {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 14px;
  margin-bottom: 14px;
}
.snap-stat {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 14px 16px;
  border-radius: 12px;
  background: color-mix(in srgb, var(--accent) 6%, transparent);
  border: 1px solid color-mix(in srgb, var(--accent) 14%, transparent);
}
.snap-ico {
  width: 40px;
  height: 40px;
  flex-shrink: 0;
  display: grid;
  place-items: center;
  border-radius: 11px;
  background: var(--card);
  border: 1px solid color-mix(in srgb, var(--accent) 20%, var(--glass-border));
  font-size: 18px;
}
.snap-meta { display: flex; flex-direction: column; gap: 2px; min-width: 0; }
.snap-meta b {
  font-family: var(--font-mono);
  font-size: 1.35rem;
  line-height: 1.15;
  color: var(--accent-ink);
  font-variant-numeric: tabular-nums;
}
.snap-meta span { font-size: 12px; color: var(--text-dim); }

.tables { display: flex; flex-wrap: wrap; gap: 6px; }
.tbl {
  font-family: var(--font-mono);
  font-size: 11.5px;
  color: var(--text-dim);
  background: color-mix(in srgb, var(--text) 6%, transparent);
  border: 1px solid var(--border);
  border-radius: 7px;
  padding: 3px 9px;
}
.tbl em { font-style: normal; font-weight: 700; margin-left: 6px; color: var(--accent-ink); }

.adm-choice.disabled { opacity: 0.5; cursor: not-allowed; }

/* ---------- 恢复卡片内部 ---------- */
.restore-body { display: flex; flex-direction: column; gap: 12px; }
.warn {
  background: color-mix(in srgb, #e5484d 9%, transparent);
  border: 1px solid color-mix(in srgb, #e5484d 28%, transparent);
  border-radius: 11px;
  padding: 10px 13px;
  font-size: 12.5px;
  line-height: 1.7;
  color: var(--text);
}
.warn-line { color: #e5484d; font-size: 12px; margin-top: 6px; }

.hidden-file { display: none; }
.file-drop {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 12px 14px;
  border-radius: 12px;
  border: 1px dashed var(--border);
  background: color-mix(in srgb, var(--text) 3%, transparent);
  cursor: pointer;
  transition: border-color 0.18s ease, background 0.18s ease;
}
.file-drop:hover {
  border-color: var(--accent);
  background: var(--accent-soft);
}
.file-drop.picked {
  border-style: solid;
  border-color: color-mix(in srgb, var(--accent) 45%, var(--border));
  background: color-mix(in srgb, var(--accent) 6%, transparent);
}
.file-drop-main { display: flex; align-items: center; gap: 10px; min-width: 0; }
.file-ico { font-size: 20px; flex-shrink: 0; }
.file-meta { display: flex; flex-direction: column; gap: 2px; min-width: 0; }
.file-meta b {
  font-size: 13px;
  color: var(--text);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.file-meta small { font-size: 11.5px; color: var(--text-dim); }

.confirm-field { margin-bottom: 0; }
.mono { font-family: var(--font-mono); }

.btn-sm.danger-solid { background: #e5484d; color: #fff; }
.btn-sm.danger-solid:hover:not(:disabled) { filter: brightness(1.08); }
.btn-sm.danger-solid:disabled { opacity: 0.45; cursor: not-allowed; }

.report {
  padding: 13px 15px;
  border-radius: 11px;
  background: color-mix(in srgb, #22c55e 10%, transparent);
  border: 1px solid color-mix(in srgb, #22c55e 30%, transparent);
  display: flex;
  flex-direction: column;
  gap: 8px;
}
.report h4 { font-size: 13.5px; margin: 0; }
.report p { font-size: 12.5px; color: var(--text-dim); margin: 0; }

/* ---------- 命令行双栏 ---------- */
.cli-grid {
  display: grid;
  grid-template-columns: 1.25fr 1fr;
  gap: 22px;
  align-items: start;
}
.cli-col { min-width: 0; }
.code {
  background: var(--bg-alt);
  border: 1px solid var(--border);
  border-radius: 11px;
  padding: 13px 15px;
  font-family: var(--font-mono);
  font-size: 12px;
  line-height: 1.85;
  overflow-x: auto;
  white-space: pre;
  color: var(--text);
  margin: 0;
}
.cli-steps {
  list-style: none;
  counter-reset: step;
  display: flex;
  flex-direction: column;
  gap: 10px;
}
.cli-steps li {
  counter-increment: step;
  position: relative;
  padding: 9px 12px 9px 38px;
  border-radius: 10px;
  background: color-mix(in srgb, var(--text) 4%, transparent);
  display: flex;
  flex-direction: column;
  gap: 2px;
}
.cli-steps li::before {
  content: counter(step);
  position: absolute;
  left: 11px;
  top: 10px;
  width: 20px;
  height: 20px;
  border-radius: 50%;
  background: var(--accent-soft);
  color: var(--accent-ink);
  font-family: var(--font-mono);
  font-size: 11.5px;
  font-weight: 700;
  display: grid;
  place-items: center;
}
.cli-steps b { font-size: 13px; color: var(--text); }
.cli-steps span { font-size: 12px; color: var(--text-dim); line-height: 1.6; }

@media (max-width: 860px) {
  .snap-stats { grid-template-columns: minmax(0, 1fr); }
  .cli-grid { grid-template-columns: minmax(0, 1fr); }
}
</style>
