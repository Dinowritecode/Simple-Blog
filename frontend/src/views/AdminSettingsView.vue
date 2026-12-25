<script setup>
// 后台：页面管理 —— 极简分组视图（由侧边栏二级菜单或顶部选项卡切换，无 emoji）
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { api } from '../api'
import { useToast } from '../composables/useToast'
import {
  applyTheme, applyFont, pickTheme, DEFAULT_THEME, DEFAULT_CLICK_FX, pickClickFx,
  useSite
} from '../composables/useSite'
import AdminBgCard from '../components/admin/AdminBgCard.vue'

const SECTIONS = [
  { id: 'bg', label: '背景图', desc: '管理首页与登录页背景图片（≤10MB，支持裁剪）' },
  { id: 'content', label: '首页内容', desc: '配置首屏文案、首页公告与列表分页条数' },
  { id: 'look', label: '外观定制', desc: '自定义全站主题色及各模块透明度与模糊度' },
  { id: 'fx', label: '特效与功能', desc: '控制点击特效参数、全站字体与 Momo Talk 开关' }
]

const route = useRoute()
const router = useRouter()
const { toast } = useToast()
const { homeBg, heroNickname, heroDesc, heroRoles, loginBg } = useSite()

const activeSec = computed(() => {
  const q = String(route.query.sec || 'bg')
  return SECTIONS.some((s) => s.id === q) ? q : 'bg'
})
const currentSection = computed(() => SECTIONS.find((s) => s.id === activeSec.value) || SECTIONS[0])

function switchSec(id) {
  router.replace({ path: '/admin/settings', query: { sec: id } })
}

// ---------- 背景图 ----------
const currentBg = ref('')
function onHomeBgSaved(v) {
  currentBg.value = v
  homeBg.value = v
}
const loading = ref(true)

// ---------- 首页文案 ----------
const NICKNAME_MAX = 40
const DESC_MAX = 300
const ROLE_MAX = 40
const ROLE_LINES_MAX = 10

const heroNicknameInput = ref('')
const heroDescInput = ref('')
const heroRolesInput = ref('')
const savingHero = ref(false)

async function saveHero() {
  const nickname = heroNicknameInput.value.trim()
  if ([...nickname].length > NICKNAME_MAX) return toast.error(`昵称最多 ${NICKNAME_MAX} 字`)
  if ([...heroDescInput.value.trim()].length > DESC_MAX) return toast.error(`介绍最多 ${DESC_MAX} 字`)
  const roleLines = heroRolesInput.value.split('\n').map((s) => s.trim()).filter(Boolean)
  if (roleLines.length > ROLE_LINES_MAX) return toast.error(`打字动画最多 ${ROLE_LINES_MAX} 行`)
  if (roleLines.some((l) => [...l].length > ROLE_MAX)) return toast.error(`每行最多 ${ROLE_MAX} 字`)

  savingHero.value = true
  try {
    const d = await api.saveContent({
      nickname,
      desc: heroDescInput.value.trim(),
      roles: heroRolesInput.value
    })
    heroNickname.value = d.nickname
    heroDesc.value = d.desc
    heroRoles.value = d.roles
    heroNicknameInput.value = d.nickname
    heroDescInput.value = d.desc
    heroRolesInput.value = d.roles
    toast.success('首页文案已更新')
  } catch (err) {
    toast.error(err.message)
  } finally {
    savingHero.value = false
  }
}

// ---------- 登录页背景图 ----------
const loginBgCurrent = ref('')
async function saveLoginBg(url) {
  const d = await api.saveContent({ loginBg: url })
  loginBgCurrent.value = d.loginBg
  loginBg.value = d.loginBg
  return d
}
function onLoginBgSaved(v) {
  loginBgCurrent.value = v
  loginBg.value = v
}

// ---------- 首页公告 ----------
const NOTICE_MAX = 300
const currentNotice = ref('')
const noticeInput = ref('')
const savingNotice = ref(false)
const noticeLen = computed(() => noticeInput.value.length)

// ---------- 列表分页 ----------
const PAGE_SIZE_MIN = 1
const PAGE_SIZE_MAX = 50
const currentPageSize = ref(20)
const pageSizeInput = ref(20)
const savingPageSize = ref(false)

// ---------- 外观定制 ----------
const themeInput = ref({ ...DEFAULT_THEME })
const currentTheme = ref({ ...DEFAULT_THEME })
const savingTheme = ref(false)

// ---------- 功能开关：Momo Talk ----------
const momoOn = ref(true)
const momoCurrent = ref(true)
const savingMomo = ref(false)

async function saveMomoTalk() {
  savingMomo.value = true
  try {
    const d = await api.saveMomoTalk(momoOn.value)
    momoCurrent.value = !!d.momoTalkEnabled
    momoOn.value = momoCurrent.value
    toast.success(momoCurrent.value ? 'Momo Talk 已启用' : 'Momo Talk 已关闭')
  } catch (e) {
    toast.error(e.message)
  } finally {
    savingMomo.value = false
  }
}

// ---------- 全站字体 ----------
const FONT_OPTIONS = [
  { value: 'system', label: '系统默认', desc: '苹方 / 微软雅黑 / Segoe UI，加载最快' },
  { value: 'rouhei', label: '思源柔黑（Gen Jyuu Gothic）', desc: '站点内置圆润柔黑字体' },
  { value: 'round', label: '圆体', desc: '使用系统圆体字体栈' }
]
const fontInput = ref('system')
const fontCurrent = ref('system')
const savingFont = ref(false)

async function saveFont() {
  savingFont.value = true
  try {
    const d = await api.saveFont(fontInput.value)
    fontCurrent.value = d.siteFont || fontInput.value
    fontInput.value = fontCurrent.value
    applyFont(fontCurrent.value)
    toast.success('全站字体已切换')
  } catch (e) {
    toast.error(e.message)
  } finally {
    savingFont.value = false
  }
}

// ---------- 点击特效 ----------
const fxInput = ref({ ...DEFAULT_CLICK_FX })
const fxCurrent = ref({ ...DEFAULT_CLICK_FX })
const savingFx = ref(false)

const FX_BACKENDS = [
  { value: 'auto', label: '自动', desc: '优先 WebGPU / WebGL2，自动回退 Canvas2D' },
  { value: 'webgl2', label: 'WebGL2', desc: '完整 GPU 特效' },
  { value: 'canvas2d', label: 'Canvas2D', desc: '兼容性最好、最省电' }
]

async function saveClickFx() {
  savingFx.value = true
  try {
    const d = await api.saveClickFx(fxInput.value)
    const saved = pickClickFx(d.clickFx)
    fxCurrent.value = saved
    fxInput.value = { ...saved }
    toast.success(saved.enabled ? '点击特效已保存（前台刷新后生效）' : '点击特效已关闭')
  } catch (e) {
    toast.error(e.message)
  } finally {
    savingFx.value = false
  }
}

// 快捷每页条数预设 & 精选主题色预设
const PAGE_SIZE_PRESETS = [10, 15, 20, 30]
const ACCENT_PRESETS = [
  { name: '蔚蓝', hex: '#00AAEE' },
  { name: '晴空', hex: '#3B82F6' },
  { name: '靛蓝', hex: '#6366F1' },
  { name: '薄荷', hex: '#10B981' },
  { name: '樱粉', hex: '#F472B6' },
  { name: '琥珀', hex: '#F59E0B' }
]
function pickAccentPreset(hex) {
  themeInput.value.accent = hex
  previewTheme()
}

const themeModules = [
  { key: 'card', label: '通用卡片', desc: '名片 / 公告 / 统计', alpha: 'cardAlpha', blur: 'cardBlur' },
  { key: 'post', label: '文章卡片', desc: '首页与列表页文章块', alpha: 'postAlpha', blur: 'postBlur' },
  { key: 'panel', label: '毛玻璃区域', desc: '首页下半部 / 文章面板', alpha: 'panelAlpha', blur: 'panelBlur', color: true },
  { key: 'nav', label: '导航栏', desc: '滚动后吸顶状态', alpha: 'navAlpha', blur: 'navBlur' }
]

const HEX = /^#([0-9a-fA-F]{3}|[0-9a-fA-F]{6})$/

function previewTheme() {
  applyTheme({
    ...themeInput.value,
    accent: (themeInput.value.accent || '').trim() || DEFAULT_THEME.accent,
    panelColor: (themeInput.value.panelColor || '').trim() || DEFAULT_THEME.panelColor
  })
}

onBeforeUnmount(() => applyTheme(currentTheme.value))

function resetTheme() {
  themeInput.value = { ...DEFAULT_THEME }
  previewTheme()
}

async function saveTheme() {
  const accent = (themeInput.value.accent || '').trim()
  const panelColor = (themeInput.value.panelColor || '').trim()
  if (!HEX.test(accent)) return toast.error('主题色需为 #RRGGBB 或 #RGB 格式')
  if (!HEX.test(panelColor)) return toast.error('毛玻璃区域底色需为 #RRGGBB 或 #RGB 格式')
  savingTheme.value = true
  try {
    const d = await api.saveTheme({ ...themeInput.value, accent, panelColor })
    currentTheme.value = pickTheme(d)
    themeInput.value = { ...currentTheme.value }
    applyTheme(currentTheme.value)
    toast.success('外观已更新')
  } catch (err) {
    toast.error(err.message)
  } finally {
    savingTheme.value = false
  }
}

async function load() {
  loading.value = true
  try {
    const s = await api.getSettings()
    currentBg.value = s.homeBg || ''
    heroNicknameInput.value = s.heroNickname || ''
    heroDescInput.value = s.heroDesc || ''
    heroRolesInput.value = s.heroRoles || ''
    loginBgCurrent.value = s.loginBg || ''
    currentNotice.value = s.notice || ''
    noticeInput.value = currentNotice.value
    currentPageSize.value = Number(s.pageSize) || 20
    pageSizeInput.value = currentPageSize.value
    currentTheme.value = pickTheme(s)
    themeInput.value = { ...currentTheme.value }
    momoCurrent.value = s.momoTalkEnabled !== false
    momoOn.value = momoCurrent.value
    fontCurrent.value = s.siteFont || 'system'
    fontInput.value = fontCurrent.value
    fxCurrent.value = pickClickFx(s.clickFx)
    fxInput.value = { ...fxCurrent.value }
  } catch (e) {
    toast.error(e.message)
  } finally {
    loading.value = false
  }
}

onMounted(load)

async function saveNotice() {
  if (noticeLen.value > NOTICE_MAX) {
    return toast.error(`公告最多 ${NOTICE_MAX} 字，当前 ${noticeLen.value} 字`)
  }
  savingNotice.value = true
  try {
    const d = await api.saveNotice(noticeInput.value)
    currentNotice.value = d.notice
    noticeInput.value = d.notice
    toast.success(d.notice ? '公告已更新' : '已清空公告')
  } catch (err) {
    toast.error(err.message)
  } finally {
    savingNotice.value = false
  }
}

async function savePageSize() {
  const n = Number(pageSizeInput.value)
  if (!Number.isInteger(n) || n < PAGE_SIZE_MIN || n > PAGE_SIZE_MAX) {
    return toast.error(`每页条数需在 ${PAGE_SIZE_MIN}~${PAGE_SIZE_MAX} 之间`)
  }
  savingPageSize.value = true
  try {
    const d = await api.savePageSize(n)
    currentPageSize.value = d.pageSize
    pageSizeInput.value = d.pageSize
    toast.success(`已保存：每页 ${d.pageSize} 篇`)
  } catch (err) {
    toast.error(err.message)
  } finally {
    savingPageSize.value = false
  }
}
</script>

<template>
  <div class="pm-page">
    <!-- 极简顶部标题栏 + 分组切换 -->
    <header class="pm-bar">
      <div class="pm-bar-title">
        <h1>{{ currentSection.label }}</h1>
        <p>{{ currentSection.desc }}</p>
      </div>
      <div class="pm-bar-right">
        <div class="pm-tabs" role="tablist" aria-label="页面管理分类">
          <button
            v-for="s in SECTIONS"
            :key="s.id"
            type="button"
            role="tab"
            :aria-selected="activeSec === s.id"
            :class="{ on: activeSec === s.id }"
            @click="switchSec(s.id)"
          >
            {{ s.label }}
          </button>
        </div>
        <router-link class="pm-preview-link" to="/" target="_blank">查看首页 ↗</router-link>
      </div>
    </header>

    <div v-if="loading" class="pm-state">加载中…</div>

    <template v-else>
      <!-- ================= ① 背景图 ================= -->
      <div v-if="activeSec === 'bg'" class="adm-grid cols-2">
        <AdminBgCard
          title="首页背景图"
          desc="首页首屏背景大图，建议 1920×1080 宽图。"
          :current="currentBg"
          :save-fn="api.saveHomeBg"
          empty-text="未设置（默认背景）"
          @saved="onHomeBgSaved"
        />
        <AdminBgCard
          title="登录页背景图"
          desc="登录页左半屏背景，建议竖版或 1:1 图片。"
          :current="loginBgCurrent"
          :save-fn="saveLoginBg"
          empty-text="未设置（主题色渐变）"
          @saved="onLoginBgSaved"
        />
      </div>

      <!-- ================= ② 首页内容 ================= -->
      <div v-else-if="activeSec === 'content'" class="adm-grid cols-2">
        <div class="adm-card">
          <div class="adm-card-head">
            <div class="adm-card-title">
              <h3><span class="card-bar"></span>首屏文案</h3>
              <p>首屏头像直接采用站长头像；昵称优先取自站长设置，留空使用内置文案。</p>
            </div>
          </div>
          <div class="adm-card-body">
            <div class="adm-form-grid">
              <label class="m-field wide">
                <span>昵称（<code>|</code> 前为主题色）</span>
                <input v-model="heroNicknameInput" type="text" :maxlength="NICKNAME_MAX" placeholder="凛冬|RinEyce" />
              </label>
              <label class="m-field">
                <span>打字动画（一行一条，≤ {{ ROLE_LINES_MAX }} 行）</span>
                <textarea
                  v-model="heroRolesInput"
                  rows="5"
                  placeholder="Rust Developer&#10;Go Developer&#10;C++ Developer"
                ></textarea>
              </label>
              <label class="m-field">
                <span>介绍（<code>**文字**</code> 高亮）</span>
                <textarea
                  v-model="heroDescInput"
                  rows="5"
                  :maxlength="DESC_MAX"
                  placeholder="热爱底层、性能与优雅的代码。"
                ></textarea>
              </label>
            </div>
          </div>
          <div class="adm-card-foot">
            <span class="adm-hint">支持 Markdown 加粗高亮语法</span>
            <div class="btns">
              <button class="btn-sm" :disabled="savingHero" @click="saveHero">
                {{ savingHero ? '保存中…' : '保存文案' }}
              </button>
            </div>
          </div>
        </div>

        <div class="adm-stack">
          <div class="adm-card">
            <div class="adm-card-head">
              <div class="adm-card-title">
                <h3><span class="card-bar"></span>首页公告</h3>
                <p>显示在首页公告区，纯文本，留空保存即清除。</p>
              </div>
              <span class="count-pill">{{ noticeLen }} / {{ NOTICE_MAX }}</span>
            </div>
            <div class="adm-card-body">
              <label class="m-field">
                <textarea
                  v-model="noticeInput"
                  rows="4"
                  :maxlength="NOTICE_MAX"
                  placeholder="输入站点公告…"
                ></textarea>
              </label>
            </div>
            <div class="adm-card-foot">
              <span class="adm-hint">
                <i class="adm-dot" :class="{ on: !!currentNotice }"></i>{{ currentNotice ? '已发布' : '暂无公告' }}
              </span>
              <div class="btns">
                <button class="btn-sm ghost" :disabled="!noticeInput" @click="noticeInput = ''">清空</button>
                <button
                  class="btn-sm"
                  :disabled="savingNotice || noticeInput === currentNotice"
                  @click="saveNotice"
                >
                  {{ savingNotice ? '保存中…' : '保存公告' }}
                </button>
              </div>
            </div>
          </div>

          <div class="adm-card">
            <div class="adm-card-head">
              <div class="adm-card-title">
                <h3><span class="card-bar"></span>列表分页</h3>
                <p>首页与博客列表每页文章数（{{ PAGE_SIZE_MIN }}~{{ PAGE_SIZE_MAX }}）。</p>
              </div>
            </div>
            <div class="adm-card-body">
              <div class="page-size-row">
                <input
                  v-model.number="pageSizeInput"
                  class="adm-input"
                  type="number"
                  :min="PAGE_SIZE_MIN"
                  :max="PAGE_SIZE_MAX"
                  step="1"
                />
                <span class="unit">篇 / 页</span>
                <div class="preset-pills">
                  <button
                    v-for="n in PAGE_SIZE_PRESETS"
                    :key="n"
                    type="button"
                    class="preset-pill"
                    :class="{ on: Number(pageSizeInput) === n }"
                    @click="pageSizeInput = n"
                  >{{ n }}</button>
                </div>
              </div>
            </div>
            <div class="adm-card-foot">
              <span class="adm-hint">当前：每页 {{ currentPageSize }} 篇</span>
              <div class="btns">
                <button
                  class="btn-sm"
                  :disabled="savingPageSize || Number(pageSizeInput) === currentPageSize"
                  @click="savePageSize"
                >
                  {{ savingPageSize ? '保存中…' : '保存分页' }}
                </button>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- ================= ③ 外观定制（合并为单张卡片：上方主题色，下方透明度与模糊，底部操作按钮） ================= -->
      <div v-else-if="activeSec === 'look'" class="adm-card look-unified">
        <!-- 上半区：主题色 -->
        <div class="look-accent-band">
          <div class="adm-card-title look-title-row">
            <h3><span class="card-bar"></span>主题色</h3>
            <p>作用于全站按钮、链接、标签与侧边栏，拖动或点击即时预览。</p>
          </div>

          <div class="look-accent-bar">
            <div class="adm-color-row look-color-compact">
              <input type="color" v-model="themeInput.accent" @input="previewTheme" />
              <input type="text" class="look-hex-input" v-model="themeInput.accent" placeholder="#00AAEE" @input="previewTheme" />
              <div class="swatch-row" aria-label="预设主题色">
                <button
                  v-for="p in ACCENT_PRESETS"
                  :key="p.hex"
                  type="button"
                  class="swatch-dot"
                  :class="{ on: (themeInput.accent || '').toUpperCase() === p.hex }"
                  :style="{ '--sw': p.hex }"
                  :title="`${p.name} ${p.hex}`"
                  @click="pickAccentPreset(p.hex)"
                ></button>
              </div>
            </div>

            <div class="accent-preview">
              <span class="sw sw-fill">按钮</span>
              <span class="sw sw-soft">#标签</span>
              <span class="sw sw-ink">链接</span>
            </div>
          </div>
        </div>

        <!-- 下半区：各模块透明度与模糊 -->
        <div class="look-modules-band">
          <div class="adm-card-title look-sub-head">
            <h3><span class="card-bar"></span>透明度与模糊</h3>
            <p>每个模块独立调节，未保存离开自动还原。</p>
          </div>

          <div class="theme-tiles">
            <div v-for="m in themeModules" :key="m.key" class="theme-tile">
              <div class="theme-tile-head">
                <b>{{ m.label }}</b>
                <small>{{ m.desc }}</small>
              </div>
              <div v-if="m.color" class="adm-color-row mini">
                <input type="color" v-model="themeInput.panelColor" @input="previewTheme" />
                <input type="text" v-model="themeInput.panelColor" placeholder="#FFFFFF" @input="previewTheme" />
              </div>
              <label class="tile-field">
                <span>浓度 <em>{{ themeInput[m.alpha] }}%</em></span>
                <input class="adm-range" type="range" min="0" max="100" step="1" v-model.number="themeInput[m.alpha]" @input="previewTheme" />
              </label>
              <label class="tile-field">
                <span>模糊 <em>{{ themeInput[m.blur] }}px</em></span>
                <input class="adm-range" type="range" min="0" max="50" step="1" v-model.number="themeInput[m.blur]" @input="previewTheme" />
              </label>
            </div>
          </div>
        </div>

        <!-- 底部操作栏：恢复默认 + 保存外观 -->
        <div class="adm-card-foot">
          <span class="adm-hint">已保存主题色：{{ currentTheme.accent }} · 与透明度一起保存</span>
          <div class="btns">
            <button class="btn-sm ghost" @click="resetTheme">恢复默认</button>
            <button class="btn-sm" :disabled="savingTheme" @click="saveTheme">
              {{ savingTheme ? '保存中…' : '保存外观' }}
            </button>
          </div>
        </div>
      </div>

      <!-- ================= ④ 特效与功能 ================= -->
      <div v-else class="adm-grid cols-2">
        <div class="adm-card span-all">
          <div class="adm-card-head">
            <div class="adm-card-title">
              <h3><span class="card-bar"></span>点击特效</h3>
              <p>点击波纹与拖尾（<code>ba-click-fx</code>），关闭时不加载特效脚本，保存后前台刷新生效。</p>
            </div>
          </div>
          <div class="adm-card-body">
            <div class="fx-layout">
              <div class="fx-col">
                <span class="adm-label">基础开关</span>
                <label class="adm-switch">
                  <span class="adm-switch-text">
                    <b>启用点击特效</b>
                    <small>{{ fxInput.enabled ? '全站开启' : '不加载特效脚本' }}</small>
                  </span>
                  <input type="checkbox" v-model="fxInput.enabled" />
                </label>
                <template v-if="fxInput.enabled">
                  <label class="adm-switch">
                    <span class="adm-switch-text"><b>点击波纹与碎片</b><small>点按位置触发波纹</small></span>
                    <input type="checkbox" v-model="fxInput.clickEnabled" />
                  </label>
                  <label class="adm-switch">
                    <span class="adm-switch-text"><b>鼠标拖尾</b><small>光标移动留下轨迹</small></span>
                    <input type="checkbox" v-model="fxInput.trailEnabled" />
                  </label>
                </template>
              </div>

              <div v-if="fxInput.enabled" class="fx-col">
                <span class="adm-label">拖尾触发方式</span>
                <div class="adm-choices">
                  <label class="adm-choice" :class="{ on: fxInput.trailAlways }">
                    <input type="radio" :value="true" v-model="fxInput.trailAlways" />
                    <span class="adm-choice-body"><b>移动即拖尾</b><small>光标划过即触发</small></span>
                  </label>
                  <label class="adm-choice" :class="{ on: !fxInput.trailAlways }">
                    <input type="radio" :value="false" v-model="fxInput.trailAlways" />
                    <span class="adm-choice-body"><b>按住才拖尾</b><small>按住左键拖动触发</small></span>
                  </label>
                </div>

                <span class="adm-label" style="margin-top: 14px">特效颜色</span>
                <div class="adm-color-row">
                  <input
                    type="color"
                    :value="fxInput.color || currentTheme.accent"
                    @input="fxInput.color = $event.target.value"
                  />
                  <input type="text" maxlength="7" placeholder="留空跟随主题色" v-model="fxInput.color" />
                  <button class="btn-sm ghost" @click="fxInput.color = ''">跟随主题</button>
                </div>
              </div>

              <div v-if="fxInput.enabled" class="fx-col">
                <span class="adm-label">渲染后端</span>
                <div class="adm-choices row">
                  <label
                    v-for="b in FX_BACKENDS"
                    :key="b.value"
                    class="adm-choice"
                    :class="{ on: fxInput.backend === b.value }"
                    :title="b.desc"
                  >
                    <input type="radio" :value="b.value" v-model="fxInput.backend" />
                    <span class="adm-choice-body"><b>{{ b.label }}</b></span>
                  </label>
                </div>

                <label class="tile-field" style="margin-top: 14px">
                  <span>尺寸倍率 <em>{{ Number(fxInput.scale).toFixed(1) }}×</em></span>
                  <input class="adm-range" type="range" min="0.2" max="2" step="0.1" v-model.number="fxInput.scale" />
                </label>
                <label class="tile-field">
                  <span>不透明度 <em>{{ Math.round(fxInput.opacity * 100) }}%</em></span>
                  <input class="adm-range" type="range" min="0.05" max="1" step="0.05" v-model.number="fxInput.opacity" />
                </label>
                <label class="tile-field">
                  <span>清晰度上限 DPR <em>{{ Number(fxInput.maxDpr).toFixed(1) }}×</em></span>
                  <input class="adm-range" type="range" min="1" max="2" step="0.5" v-model.number="fxInput.maxDpr" />
                </label>
              </div>
            </div>
          </div>
          <div class="adm-card-foot">
            <span class="adm-hint">
              <i class="adm-dot" :class="{ on: fxCurrent.enabled }"></i>{{ fxCurrent.enabled ? '当前已启用' : '当前已关闭' }}
            </span>
            <div class="btns">
              <button class="btn-sm" :disabled="savingFx" @click="saveClickFx">
                {{ savingFx ? '保存中…' : '保存特效' }}
              </button>
            </div>
          </div>
        </div>

        <div class="adm-card">
          <div class="adm-card-head">
            <div class="adm-card-title">
              <h3><span class="card-bar"></span>全站字体</h3>
              <p>作用于全站正文与交互元素，保存后立即生效。</p>
            </div>
          </div>
          <div class="adm-card-body">
            <div class="adm-choices">
              <label v-for="f in FONT_OPTIONS" :key="f.value" class="adm-choice" :class="{ on: fontInput === f.value }">
                <input type="radio" :value="f.value" v-model="fontInput" />
                <span class="adm-choice-body"><b>{{ f.label }}</b><small>{{ f.desc }}</small></span>
              </label>
            </div>
          </div>
          <div class="adm-card-foot">
            <span class="adm-hint">
              当前：{{ (FONT_OPTIONS.find((f) => f.value === fontCurrent) || {}).label || fontCurrent }}
            </span>
            <div class="btns">
              <button class="btn-sm" :disabled="savingFont || fontInput === fontCurrent" @click="saveFont">
                {{ savingFont ? '保存中…' : '保存字体' }}
              </button>
            </div>
          </div>
        </div>

        <div class="adm-card">
          <div class="adm-card-head">
            <div class="adm-card-title">
              <h3><span class="card-bar"></span>Momo Talk 私信</h3>
              <p>关闭后隐藏前台所有私信入口，数据保留，重新开启即可恢复。</p>
            </div>
          </div>
          <div class="adm-card-body">
            <label class="adm-switch">
              <span class="adm-switch-text">
                <b>启用 Momo Talk</b>
                <small>{{ momoOn ? '前台显示私信入口' : '前台隐藏所有入口' }}</small>
              </span>
              <input type="checkbox" v-model="momoOn" />
            </label>
          </div>
          <div class="adm-card-foot">
            <span class="adm-hint">
              <i class="adm-dot" :class="{ on: momoCurrent }"></i>{{ momoCurrent ? '当前已启用' : '当前已关闭' }}
            </span>
            <div class="btns">
              <button class="btn-sm" :disabled="savingMomo || momoOn === momoCurrent" @click="saveMomoTalk">
                {{ savingMomo ? '保存中…' : '保存设置' }}
              </button>
            </div>
          </div>
        </div>
      </div>
    </template>
  </div>
</template>

<style scoped>
.pm-page {
  max-width: 1440px;
  margin: 0 auto;
  display: flex;
  flex-direction: column;
  gap: 18px;
}

/* 极简顶栏 */
.pm-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 14px;
  flex-wrap: wrap;
  padding: 18px 22px;
  background: var(--adm-card);
  border: 1px solid var(--adm-border);
  border-radius: 14px;
}
.pm-bar-title h1 {
  font-size: 1.18rem;
  font-weight: 700;
  color: var(--adm-text);
  margin-bottom: 3px;
}
.pm-bar-title p {
  font-size: 12.5px;
  color: var(--adm-muted);
}
.pm-bar-right {
  display: flex;
  align-items: center;
  gap: 10px;
  flex-wrap: wrap;
}

/* 椭圆胶囊分组切换条 */
.pm-tabs {
  display: inline-flex;
  padding: 3px;
  gap: 2px;
  border: 1px solid var(--adm-border);
  border-radius: 999px;
  background: var(--adm-bg);
}
.pm-tabs button {
  border: none;
  background: transparent;
  color: var(--adm-muted);
  font: inherit;
  font-size: 12.5px;
  padding: 6px 14px;
  border-radius: 999px;
  cursor: pointer;
  transition: background 0.16s ease, color 0.16s ease;
}
.pm-tabs button:hover { color: var(--adm-text); }
.pm-tabs button.on {
  color: var(--adm-blue);
  background: var(--adm-card);
  font-weight: 600;
}

.pm-preview-link {
  font-size: 12.5px;
  font-weight: 500;
  color: var(--adm-muted);
  text-decoration: none;
  padding: 6px 14px;
  border-radius: 999px;
  border: 1px solid var(--adm-border);
  background: var(--adm-card);
  transition: color 0.15s ease, border-color 0.15s ease, background 0.15s ease;
}
.pm-preview-link:hover {
  color: var(--adm-blue);
  border-color: var(--adm-blue);
  background: var(--adm-blue-soft);
  text-decoration: none;
}

.pm-state {
  text-align: center;
  color: var(--adm-muted);
  padding: 64px 0;
  font-size: 13.5px;
}

/* 卡片美化：统一标题竖条 + 椭圆式按钮（border-radius: 999px）+ 清爽无荧光 */
.pm-page :deep(.adm-card) {
  padding: 22px 24px;
  border-radius: 14px;
}
.pm-page :deep(.adm-card-head) {
  align-items: center;
  justify-content: space-between;
  margin-bottom: 16px;
}
.pm-page :deep(.adm-card-title h3) {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 15px;
  color: var(--adm-text);
}
.card-bar {
  width: 3px;
  height: 14px;
  border-radius: 999px;
  background: var(--adm-blue);
  flex-shrink: 0;
}
.pm-page :deep(.adm-card-foot) {
  border-top: 1px solid var(--adm-border);
  margin-top: 20px;
  padding-top: 14px;
}

/* 卡片内按钮全部改为椭圆式按钮 */
.pm-page :deep(.adm-card .btn-sm) {
  border-radius: 999px;
  padding: 7px 18px;
  font-size: 13px;
  font-weight: 600;
  box-shadow: none;
  transition: background 0.16s ease, border-color 0.16s ease, color 0.16s ease, opacity 0.16s ease;
}
.pm-page :deep(.adm-card .btn-sm.ghost) {
  background: var(--adm-card);
  border: 1px solid var(--adm-border);
  color: var(--adm-text);
}
.pm-page :deep(.adm-card .btn-sm.ghost:hover:not(:disabled)) {
  border-color: var(--adm-blue);
  color: var(--adm-blue);
  background: var(--adm-blue-soft);
}
.pm-page :deep(.adm-card .adm-switch) {
  background: var(--adm-bg);
  border: 1px solid var(--adm-border);
  border-radius: 11px;
}
.pm-page :deep(.adm-card .adm-choice) {
  background: var(--adm-bg);
  border-color: var(--adm-border);
}
.pm-page :deep(.adm-card .adm-choice.on) {
  background: var(--adm-blue-soft);
  border-color: color-mix(in srgb, var(--adm-blue) 45%, transparent);
}
.pm-page :deep(.m-field input),
.pm-page :deep(.m-field textarea) {
  background: var(--adm-bg);
  border-color: var(--adm-border);
  font-size: 13.5px;
}
.pm-page :deep(.m-field input:focus),
.pm-page :deep(.m-field textarea:focus) {
  background: var(--adm-card);
  border-color: var(--adm-blue);
}

/* 首页内容：公告计数与分页快捷预设 */
.count-pill {
  font-family: var(--font-mono);
  font-size: 11.5px;
  color: var(--adm-muted);
  background: var(--adm-bg);
  border: 1px solid var(--adm-border);
  padding: 3px 10px;
  border-radius: 999px;
  white-space: nowrap;
}
.page-size-row {
  display: flex;
  align-items: center;
  gap: 10px;
  flex-wrap: wrap;
}
.page-size-row .adm-input {
  max-width: 112px;
  font-family: var(--font-mono);
  background: var(--adm-bg);
  border-color: var(--adm-border);
}
.page-size-row .adm-input:focus {
  background: var(--adm-card);
  border-color: var(--adm-blue);
}
.page-size-row .unit { font-size: 13px; color: var(--adm-muted); }
.preset-pills {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  margin-left: auto;
}
.preset-pill {
  border: 1px solid var(--adm-border);
  background: var(--adm-bg);
  color: var(--adm-muted);
  font-family: var(--font-mono);
  font-size: 12px;
  font-weight: 600;
  padding: 5px 12px;
  border-radius: 999px;
  cursor: pointer;
  transition: all 0.15s ease;
}
.preset-pill:hover { color: var(--adm-blue); border-color: var(--adm-blue); }
.preset-pill.on {
  background: var(--adm-blue-soft);
  border-color: var(--adm-blue);
  color: var(--adm-blue);
}

/* 外观定制合并单卡片：上方主题色，下方 4 列透明度/模糊，底部按钮 */
.look-unified {
  display: flex;
  flex-direction: column;
  gap: 20px;
}
.look-accent-band {
  display: flex;
  flex-direction: column;
  gap: 14px;
}
.look-title-row p,
.look-sub-head p {
  margin-top: 2px;
}
.look-accent-bar {
  display: flex;
  align-items: center;
  gap: 16px;
  flex-wrap: wrap;
}
.look-color-compact {
  flex: 0 1 auto;
  width: fit-content;
  max-width: 100%;
  flex-wrap: wrap;
}
.look-color-compact .look-hex-input {
  flex: 0 0 116px;
  width: 116px;
  text-align: center;
}
.look-modules-band {
  padding-top: 20px;
  border-top: 1px solid var(--adm-border);
  display: flex;
  flex-direction: column;
  gap: 14px;
}

/* 主题色快捷预设点 */
.swatch-row {
  display: inline-flex;
  align-items: center;
  gap: 7px;
  padding: 0 4px;
  flex-shrink: 0;
}
.swatch-dot {
  width: 22px;
  height: 22px;
  border-radius: 50%;
  border: 2px solid transparent;
  background: var(--sw);
  cursor: pointer;
  padding: 0;
  transition: transform 0.15s ease, border-color 0.15s ease;
}
.swatch-dot:hover { transform: scale(1.1); }
.swatch-dot.on {
  border-color: var(--adm-text);
  transform: scale(1.08);
}

.accent-preview { display: inline-flex; flex-wrap: wrap; align-items: center; gap: 8px; flex-shrink: 0; }
.sw {
  font-size: 12px;
  font-weight: 600;
  padding: 5px 13px;
  border-radius: 999px;
}
.sw-fill { background: var(--accent-fill); color: var(--on-accent); }
.sw-soft { background: var(--adm-blue-soft); color: var(--adm-blue); }
.sw-ink { color: var(--adm-blue); text-decoration: underline; text-underline-offset: 3px; padding: 5px 4px; }

.theme-tiles {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 14px;
}
.theme-tile {
  display: flex;
  flex-direction: column;
  gap: 10px;
  padding: 14px 16px;
  border-radius: 12px;
  background: var(--adm-bg);
  border: 1px solid var(--adm-border);
}
.theme-tile-head { display: flex; flex-direction: column; gap: 2px; }
.theme-tile-head b { font-size: 13.5px; color: var(--adm-text); }
.theme-tile-head small { font-size: 11.5px; color: var(--adm-muted); }
.adm-color-row.mini { padding: 4px 6px; border-radius: 11px; gap: 8px; }
.adm-color-row.mini input[type="color"] { width: 28px; height: 28px; border-radius: 8px; }
.adm-color-row.mini input[type="text"] { padding: 5px 10px; font-size: 12px; }

.tile-field { display: flex; flex-direction: column; gap: 5px; }
.tile-field + .tile-field { margin-top: 6px; }
.tile-field > span {
  display: flex;
  justify-content: space-between;
  font-size: 12px;
  color: var(--adm-muted);
}
.tile-field em {
  font-style: normal;
  font-family: var(--font-mono);
  font-weight: 600;
  color: var(--adm-blue);
}

.fx-layout {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 20px;
}
.fx-col { display: flex; flex-direction: column; min-width: 0; }
.fx-col .adm-switch + .adm-switch { margin-top: 8px; }
.fx-col .adm-choices.row { grid-template-columns: repeat(3, minmax(0, 1fr)); }

@media (max-width: 1180px) {
  .theme-tiles { grid-template-columns: repeat(2, minmax(0, 1fr)); }
}
@media (max-width: 1080px) {
  .fx-layout { grid-template-columns: minmax(0, 1fr) minmax(0, 1fr); }
}
@media (max-width: 860px) {
  .look-side-acts { align-items: flex-start; }
  .theme-tiles { grid-template-columns: minmax(0, 1fr); }
  .fx-layout { grid-template-columns: minmax(0, 1fr); }
}
</style>
