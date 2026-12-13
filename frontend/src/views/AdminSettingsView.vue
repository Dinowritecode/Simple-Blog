<script setup>
// 后台：页面管理 —— 首页/文章页背景图 + 首页公告 + 列表分页 + 字体 + 点击特效 + 外观定制
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { api } from '../api'
import { useToast } from '../composables/useToast'
import {
  applyTheme, applyFont, pickTheme, DEFAULT_THEME, DEFAULT_CLICK_FX, pickClickFx,
  useSite
} from '../composables/useSite'
import AdminBgCard from '../components/admin/AdminBgCard.vue'
import AdminSubnav from '../components/admin/AdminSubnav.vue'

// 按功能平铺的四个分区（顺序 = 页面上的顺序）
const SECTIONS = [
  { id: 'sec-bg', label: '背景图', icon: '🖼️' },
  { id: 'sec-content', label: '首页内容', icon: '✍️' },
  { id: 'sec-look', label: '外观定制', icon: '🎨' },
  { id: 'sec-fx', label: '特效与功能', icon: '✨' }
]

const { toast } = useToast()
// 直接改 useSite 里的值：保存后切到前台立刻生效，不用刷新
const { homeBg, heroNickname, heroDesc, heroRoles, heroAvatar, loginBg } = useSite()

// ---------- 背景图（首页 / 文章页各一张，交给 AdminBgCard 渲染） ----------
const currentBg = ref('') // 首页已保存的地址

function onHomeBgSaved(v) {
  currentBg.value = v
  homeBg.value = v
}
const loading = ref(true)

// ---------- 首页文案（昵称 / 打字动画 / 介绍 / 首屏头像） ----------
// 与后端 settings_content.go 的上限保持一致
const NICKNAME_MAX = 40
const DESC_MAX = 300
const ROLE_MAX = 40
const ROLE_LINES_MAX = 10

const heroNicknameInput = ref('')
const heroDescInput = ref('')
const heroRolesInput = ref('')
const heroAvatarInput = ref('')
const savingHero = ref(false)
const uploadingHeroAvatar = ref(false)
const heroAvatarFile = ref(null)

async function pickHeroAvatar() {
  heroAvatarFile.value && heroAvatarFile.value.click()
}
async function onHeroAvatarFile(e) {
  const f = e.target.files && e.target.files[0]
  e.target.value = ''
  if (!f) return
  if (!/^image\//.test(f.type)) return toast.error('请选择图片文件')
  uploadingHeroAvatar.value = true
  try {
    const d = await api.uploadImage(f)
    heroAvatarInput.value = d.url
    toast.success('头像已上传，记得点「保存文案」')
  } catch (err) {
    toast.error(err.message)
  } finally {
    uploadingHeroAvatar.value = false
  }
}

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
      roles: heroRolesInput.value,
      avatar: heroAvatarInput.value.trim()
    })
    heroNickname.value = d.nickname
    heroDesc.value = d.desc
    heroRoles.value = d.roles
    heroAvatar.value = d.avatar
    heroNicknameInput.value = d.nickname
    heroDescInput.value = d.desc
    heroRolesInput.value = d.roles
    heroAvatarInput.value = d.avatar
    toast.success('首页文案已更新，去首页看看吧')
  } catch (err) {
    toast.error(err.message)
  } finally {
    savingHero.value = false
  }
}

// ---------- 登录页背景图（与首页背景完全独立） ----------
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
const NOTICE_MAX = 300 // 与后端 noticeMaxRunes 保持一致
const currentNotice = ref('')
const noticeInput = ref('')
const savingNotice = ref(false)
const noticeLen = computed(() => noticeInput.value.length)

// ---------- 列表分页 ----------
const PAGE_SIZE_MIN = 1
const PAGE_SIZE_MAX = 50 // 与后端 maxPageSize 保持一致
const currentPageSize = ref(20)
const pageSizeInput = ref(20)
const savingPageSize = ref(false)

// ---------- 外观定制（主题色 + 各模块独立的浓度/模糊） ----------
const themeInput = ref({ ...DEFAULT_THEME })
const currentTheme = ref({ ...DEFAULT_THEME })
const savingTheme = ref(false)

// ---------- 功能开关：Momo Talk ----------
const momoOn = ref(true)      // 输入框当前值
const momoCurrent = ref(true) // 已保存的值
const savingMomo = ref(false)

async function saveMomoTalk() {
  savingMomo.value = true
  try {
    const d = await api.saveMomoTalk(momoOn.value)
    momoCurrent.value = !!d.momoTalkEnabled
    momoOn.value = momoCurrent.value
    toast.success(momoCurrent.value ? 'Momo Talk 已启用' : 'Momo Talk 已关闭（前端不再显示入口）')
  } catch (e) {
    toast.error(e.message)
  } finally {
    savingMomo.value = false
  }
}

// ---------- 全站字体 ----------
// value 与后端 settings.go 里的常量、以及 useSite.js 的字体栈一一对应
const FONT_OPTIONS = [
  { value: 'system', label: '系统默认', desc: '苹方 / 微软雅黑 / Segoe UI，跟随访问设备，加载最快' },
  { value: 'rouhei', label: '思源柔黑（Gen Jyuu Gothic）', desc: '站点自带字体，圆润柔和；文件较大，首次访问需下载' },
  { value: 'round', label: '圆体', desc: '使用系统里的圆体字体栈（macOS / iOS 效果最好）' }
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
    applyFont(fontCurrent.value) // 立刻在本页生效，不用刷新
    toast.success('全站字体已切换')
  } catch (e) {
    toast.error(e.message)
  } finally {
    savingFont.value = false
  }
}

// ---------- 点击特效（ba-click-fx） ----------
// 一份参数对象整体保存；字段名与后端 ClickFXSettings / 库的选项名一一对应
const fxInput = ref({ ...DEFAULT_CLICK_FX })
const fxCurrent = ref({ ...DEFAULT_CLICK_FX })
const savingFx = ref(false)

// 渲染后端选项：auto 让库自己挑（WebGPU → WebGL2 → Canvas2D 逐级回退）
const FX_BACKENDS = [
  { value: 'auto', label: '自动', desc: '优先 WebGPU / WebGL2，不支持时回退 Canvas2D' },
  { value: 'webgl2', label: 'WebGL2', desc: '完整特效（含辉光）；老设备可能不支持' },
  { value: 'canvas2d', label: 'Canvas2D', desc: '兼容性最好、最省电，但没有辉光等 GPU 效果' }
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

// 四个可独立调节的模块：透明度 + 模糊；毛玻璃区域额外可改底色
const themeModules = [
  { key: 'card', label: '通用卡片', desc: '技能 / 项目 / 名片 / 公告 / 统计', alpha: 'cardAlpha', blur: 'cardBlur' },
  { key: 'post', label: '文章卡片', desc: '首页与列表页的文章块', alpha: 'postAlpha', blur: 'postBlur' },
  { key: 'panel', label: '毛玻璃区域', desc: '首页下半部分 / 页脚 / 文章面板', alpha: 'panelAlpha', blur: 'panelBlur', color: true },
  { key: 'nav', label: '导航栏', desc: '滚动后变色的状态', alpha: 'navAlpha', blur: 'navBlur' }
]

const HEX = /^#([0-9a-fA-F]{3}|[0-9a-fA-F]{6})$/

// 拖动滑块/取色时先本地预览（只改 CSS 变量，不落库）
function previewTheme() {
  applyTheme({
    ...themeInput.value,
    accent: (themeInput.value.accent || '').trim() || DEFAULT_THEME.accent,
    panelColor: (themeInput.value.panelColor || '').trim() || DEFAULT_THEME.panelColor
  })
}

// 没保存就离开这个页面时，把预览还原成已保存的值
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
    // 首页文案
    heroNicknameInput.value = s.heroNickname || ''
    heroDescInput.value = s.heroDesc || ''
    heroRolesInput.value = s.heroRoles || ''
    heroAvatarInput.value = s.heroAvatar || ''
    loginBgCurrent.value = s.loginBg || ''
    currentNotice.value = s.notice || ''
    noticeInput.value = currentNotice.value
    currentPageSize.value = Number(s.pageSize) || 20
    pageSizeInput.value = currentPageSize.value
    currentTheme.value = pickTheme(s)
    themeInput.value = { ...currentTheme.value }
    // 功能开关（后端没返回该字段时按「启用」处理）
    momoCurrent.value = s.momoTalkEnabled !== false
    momoOn.value = momoCurrent.value
    // 全站字体
    fontCurrent.value = s.siteFont || 'system'
    fontInput.value = fontCurrent.value
    // 点击特效
    fxCurrent.value = pickClickFx(s.clickFx)
    fxInput.value = { ...fxCurrent.value }
  } catch (e) {
    toast.error(e.message)
  } finally {
    loading.value = false
  }
}

onMounted(load)

// ---------- 保存公告 ----------
async function saveNotice() {
  if (noticeLen.value > NOTICE_MAX) {
    return toast.error(`公告最多 ${NOTICE_MAX} 字，当前 ${noticeLen.value} 字`)
  }
  savingNotice.value = true
  try {
    const d = await api.saveNotice(noticeInput.value)
    currentNotice.value = d.notice
    noticeInput.value = d.notice
    toast.success(d.notice ? '公告已更新，去首页看看吧' : '已清空公告')
  } catch (err) {
    toast.error(err.message)
  } finally {
    savingNotice.value = false
  }
}

// ---------- 保存每页条数 ----------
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
  <div class="adm-page">
    <!-- 页头 -->
    <header class="adm-hero">
      <div class="adm-hero-text">
        <span class="adm-kicker">Page Studio</span>
        <h1><span class="title-bar"></span>页面管理</h1>
        <p>背景图、首页文案、外观和特效都在这里。每张卡片独立保存，改完点卡片右下角的按钮即可。</p>
      </div>
      <div class="adm-hero-actions">
        <router-link class="btn btn-ghost" to="/" target="_blank">🌐 查看首页效果</router-link>
      </div>
    </header>

    <div v-if="loading" class="adm-state">加载中…</div>

    <template v-else>
      <AdminSubnav :sections="SECTIONS" />

      <!-- ================= ① 背景图 ================= -->
      <section id="sec-bg" class="adm-section">
        <div class="adm-section-head">
          <h2><span class="title-bar"></span>背景图</h2>
          <span class="en">Backgrounds</span>
          <span class="sub">粘贴图片地址，或上传本地图片（≤10MB，可裁剪）</span>
        </div>
        <div class="adm-grid cols-2">
          <AdminBgCard
            icon="🏠"
            title="首页背景图"
            desc="首页最顶部的首屏大图，建议 1920×1080 左右的宽图。"
            :current="currentBg"
            :save-fn="api.saveHomeBg"
            empty-text="未设置（使用默认网格背景）"
            @saved="onHomeBgSaved"
          />
          <AdminBgCard
            icon="🔐"
            title="登录页背景图"
            desc="登录页左半屏，与首页背景互不影响；建议竖版或接近 1:1 的图。"
            :current="loginBgCurrent"
            :save-fn="saveLoginBg"
            empty-text="未设置（使用主题色渐变）"
            @saved="onLoginBgSaved"
          />
        </div>
      </section>

      <!-- ================= ② 首页内容 ================= -->
      <section id="sec-content" class="adm-section">
        <div class="adm-section-head">
          <h2><span class="title-bar"></span>首页内容</h2>
          <span class="en">Content</span>
          <span class="sub">首屏文案、公告与列表分页</span>
        </div>
        <div class="adm-grid cols-2">
          <!-- 首页文案 -->
          <div class="adm-card">
            <div class="adm-card-head">
              <span class="adm-ico" aria-hidden="true">✍️</span>
              <div class="adm-card-title">
                <h3>首屏文案</h3>
                <p>头像、昵称、打字动画和介绍。昵称 / 头像优先使用「设置」里的站长信息，这里作备用；留空用内置文案。</p>
              </div>
            </div>
            <div class="adm-card-body">
              <div class="adm-form-grid">
                <label class="m-field">
                  <span>昵称（<code>|</code> 前为主题色）</span>
                  <input v-model="heroNicknameInput" type="text" :maxlength="NICKNAME_MAX" placeholder="凛冬|RinEyce" />
                </label>
                <label class="m-field">
                  <span>首屏头像 URL</span>
                  <input v-model="heroAvatarInput" type="text" placeholder="/uploads/xxx.jpg 或 https://…" />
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
                    placeholder="热爱底层、性能与优雅的代码。用 Rust 写**安全**。"
                  ></textarea>
                </label>
              </div>
            </div>
            <div class="adm-card-foot">
              <input ref="heroAvatarFile" type="file" accept="image/*" hidden @change="onHeroAvatarFile" />
              <div class="btns" style="margin-left: 0">
                <button class="btn-sm ghost" :disabled="uploadingHeroAvatar" @click="pickHeroAvatar">
                  {{ uploadingHeroAvatar ? '上传中…' : '📁 上传头像' }}
                </button>
                <button class="btn-sm ghost" :disabled="!heroAvatarInput" @click="heroAvatarInput = ''">清除头像</button>
              </div>
              <div class="btns">
                <button class="btn-sm" :disabled="savingHero" @click="saveHero">
                  {{ savingHero ? '保存中…' : '保存文案' }}
                </button>
              </div>
            </div>
          </div>

          <!-- 右列：公告 + 分页 -->
          <div class="adm-stack">
            <div class="adm-card">
              <div class="adm-card-head">
                <span class="adm-ico" aria-hidden="true">📢</span>
                <div class="adm-card-title">
                  <h3>首页公告</h3>
                  <p>显示在首页右侧公告卡，仅纯文本，留空保存即清除。</p>
                </div>
              </div>
              <div class="adm-card-body">
                <label class="m-field">
                  <span>公告内容（{{ noticeLen }} / {{ NOTICE_MAX }}）</span>
                  <textarea
                    v-model="noticeInput"
                    rows="4"
                    :maxlength="NOTICE_MAX"
                    placeholder="例如：本站已迁移到新域名，欢迎收藏～"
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
                <span class="adm-ico" aria-hidden="true">📄</span>
                <div class="adm-card-title">
                  <h3>列表分页</h3>
                  <p>首页博客区与列表页每页显示的文章数（{{ PAGE_SIZE_MIN }}~{{ PAGE_SIZE_MAX }}）。</p>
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
                    {{ savingPageSize ? '保存中…' : '保存' }}
                  </button>
                </div>
              </div>
            </div>
          </div>
        </div>
      </section>

      <!-- ================= ③ 外观定制 ================= -->
      <section id="sec-look" class="adm-section">
        <div class="adm-section-head">
          <h2><span class="title-bar"></span>外观定制</h2>
          <span class="en">Appearance</span>
          <span class="sub">拖动即时预览，满意后再保存（不保存离开会自动还原）</span>
        </div>
        <div class="adm-grid cols-3">
          <!-- 主题色 + 字体 -->
          <div class="adm-card">
            <div class="adm-card-head">
              <span class="adm-ico" aria-hidden="true">💠</span>
              <div class="adm-card-title">
                <h3>主题色</h3>
                <p>作用于全站：按钮、链接、标签、波浪线、侧边栏。</p>
              </div>
            </div>
            <div class="adm-card-body">
              <div class="adm-color-row">
                <input type="color" v-model="themeInput.accent" @input="previewTheme" />
                <input type="text" v-model="themeInput.accent" placeholder="#00AAEE" @input="previewTheme" />
              </div>
              <div class="accent-preview">
                <span class="sw sw-fill">按钮</span>
                <span class="sw sw-soft">#标签</span>
                <span class="sw sw-ink">链接文字</span>
              </div>
            </div>
            <div class="adm-card-foot">
              <span class="adm-hint">已保存：{{ currentTheme.accent }}</span>
            </div>
          </div>

          <!-- 四个模块的透明度 / 模糊 -->
          <div class="adm-card span-2">
            <div class="adm-card-head">
              <span class="adm-ico" aria-hidden="true">🫧</span>
              <div class="adm-card-title">
                <h3>透明度与模糊</h3>
                <p>每个模块独立调节：浓度越小越透明，模糊 0 = 不模糊。</p>
              </div>
            </div>
            <div class="adm-card-body">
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
            <div class="adm-card-foot">
              <span class="adm-hint">主题色与透明度一起保存</span>
              <div class="btns">
                <button class="btn-sm ghost" @click="resetTheme">恢复默认</button>
                <button class="btn-sm" :disabled="savingTheme" @click="saveTheme">
                  {{ savingTheme ? '保存中…' : '保存外观' }}
                </button>
              </div>
            </div>
          </div>
        </div>
      </section>

      <!-- ================= ④ 特效与功能 ================= -->
      <section id="sec-fx" class="adm-section">
        <div class="adm-section-head">
          <h2><span class="title-bar"></span>特效与功能</h2>
          <span class="en">Effects &amp; Features</span>
          <span class="sub">点击特效、全站字体与功能开关</span>
        </div>
        <div class="adm-grid cols-2">
          <!-- 点击特效：参数多，占满整行 -->
          <div class="adm-card span-all">
            <div class="adm-card-head">
              <span class="adm-ico" aria-hidden="true">✨</span>
              <div class="adm-card-title">
                <h3>点击特效</h3>
                <p>蔚蓝档案风格的点击波纹与拖尾（<code>ba-click-fx</code>）。关闭时访客不会下载特效代码（约 600 KB）；保存后访客刷新生效。</p>
              </div>
            </div>
            <div class="adm-card-body">
              <div class="fx-layout">
                <!-- 左：开关 -->
                <div class="fx-col">
                  <label class="adm-switch">
                    <span class="adm-switch-text">
                      <b>启用点击特效</b>
                      <small>{{ fxInput.enabled ? '全站开启' : '不加载任何特效代码' }}</small>
                    </span>
                    <input type="checkbox" v-model="fxInput.enabled" />
                  </label>
                  <template v-if="fxInput.enabled">
                    <label class="adm-switch">
                      <span class="adm-switch-text"><b>点击波纹与碎片</b><small>点按位置爆出波纹</small></span>
                      <input type="checkbox" v-model="fxInput.clickEnabled" />
                    </label>
                    <label class="adm-switch">
                      <span class="adm-switch-text"><b>鼠标拖尾</b><small>光标移动留下轨迹</small></span>
                      <input type="checkbox" v-model="fxInput.trailEnabled" />
                    </label>
                  </template>
                </div>

                <!-- 中：触发方式 + 颜色 -->
                <div v-if="fxInput.enabled" class="fx-col">
                  <span class="adm-label">拖尾触发方式</span>
                  <div class="adm-choices">
                    <label class="adm-choice" :class="{ on: fxInput.trailAlways }">
                      <input type="radio" :value="true" v-model="fxInput.trailAlways" />
                      <span class="adm-choice-body"><b>移动即拖尾</b><small>光标划过就留下拖尾</small></span>
                    </label>
                    <label class="adm-choice" :class="{ on: !fxInput.trailAlways }">
                      <input type="radio" :value="false" v-model="fxInput.trailAlways" />
                      <span class="adm-choice-body"><b>按住才拖尾</b><small>按住左键拖动时出现</small></span>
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

                <!-- 右：渲染后端 + 参数滑块 -->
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

          <!-- 全站字体 -->
          <div class="adm-card">
            <div class="adm-card-head">
              <span class="adm-ico" aria-hidden="true">🔤</span>
              <div class="adm-card-title">
                <h3>全站字体</h3>
                <p>作用于正文、导航、评论与 Momo Talk；保存后立即生效。</p>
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
                  {{ savingFont ? '保存中…' : '保存' }}
                </button>
              </div>
            </div>
          </div>

          <!-- Momo Talk -->
          <div class="adm-card">
            <div class="adm-card-head">
              <span class="adm-ico" aria-hidden="true">💬</span>
              <div class="adm-card-title">
                <h3>Momo Talk 私信</h3>
                <p>关闭后前端所有私信入口（导航按钮、评论「私信」、聊天小窗）都会隐藏；接口与历史记录保留，重新启用即可恢复。</p>
              </div>
            </div>
            <div class="adm-card-body">
              <label class="adm-switch">
                <span class="adm-switch-text">
                  <b>启用 Momo Talk</b>
                  <small>{{ momoOn ? '前端显示私信入口' : '前端不显示任何入口' }}</small>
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
                  {{ savingMomo ? '保存中…' : '保存' }}
                </button>
              </div>
            </div>
          </div>
        </div>
      </section>
    </template>
  </div>
</template>

<style scoped>
/* 分页数字输入 */
.page-size-row { display: flex; align-items: center; gap: 10px; }
.page-size-row .adm-input { max-width: 140px; font-family: var(--font-mono); }
.page-size-row .unit { font-size: 13px; color: var(--text-dim); }

/* 主题色预览：实底 / 淡底 / 文字三档一眼看清 */
.accent-preview { display: flex; flex-wrap: wrap; gap: 8px; margin-top: 14px; }
.sw {
  font-size: 12.5px;
  font-weight: 600;
  padding: 6px 12px;
  border-radius: 8px;
}
.sw-fill { background: var(--accent-fill); color: var(--on-accent); }
.sw-soft { background: var(--accent-soft); color: var(--accent-ink); border: 1px solid color-mix(in srgb, var(--accent) 20%, transparent); }
.sw-ink { color: var(--accent-ink); text-decoration: underline; text-underline-offset: 3px; }

/* 透明度与模糊：四个模块平铺成小方块 */
.theme-tiles {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(180px, 1fr));
  gap: 12px;
}
.theme-tile {
  display: flex;
  flex-direction: column;
  gap: 10px;
  padding: 12px 14px;
  border-radius: 12px;
  background: color-mix(in srgb, var(--accent) 5%, transparent);
  border: 1px solid color-mix(in srgb, var(--accent) 12%, transparent);
}
.theme-tile-head { display: flex; flex-direction: column; gap: 1px; }
.theme-tile-head b { font-size: 13.5px; }
.theme-tile-head small { font-size: 11.5px; color: var(--text-dim); }
.adm-color-row.mini input[type="color"] { width: 36px; height: 32px; }
.adm-color-row.mini input[type="text"] { padding: 6px 10px; font-size: 12.5px; }

.tile-field { display: flex; flex-direction: column; gap: 4px; }
.tile-field + .tile-field { margin-top: 8px; }
.tile-field > span { font-size: 12.5px; color: var(--text-dim); }
.tile-field em {
  font-style: normal;
  font-family: var(--font-mono);
  color: var(--accent-ink);
  margin-left: 4px;
}

/* 点击特效：三列平铺（开关 / 方式与颜色 / 后端与参数） */
.fx-layout {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 22px;
}
.fx-col { display: flex; flex-direction: column; min-width: 0; }
.fx-col .adm-switch + .adm-switch { margin-top: 8px; }
.fx-col .adm-choices.row { grid-template-columns: repeat(3, minmax(0, 1fr)); }

@media (max-width: 1080px) {
  .fx-layout { grid-template-columns: minmax(0, 1fr) minmax(0, 1fr); }
}
@media (max-width: 860px) {
  .fx-layout { grid-template-columns: minmax(0, 1fr); }
}
</style>
