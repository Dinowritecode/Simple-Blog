<script setup>
// ============================================================
// UserSettingsView.vue —— 用户设置（/settings）
//
// 极简平铺分区，无阴影/荧光效果：
//   ① 头像与个人资料（头像上传裁剪 / 封面上传 / 昵称 / 邮箱 / 简介 / 生日 / 性别 / GitHub / 联系方式）
//   ② 修改密码（校验原密码）
//   ③ 注销账户（验证当前密码 + 二次确认，永久清除账户与关联数据）
// ============================================================
import { computed, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { api } from '../api'
import { useAuth } from '../composables/useAuth'
import { useToast } from '../composables/useToast'

const router = useRouter()
const { user, displayName, avatarUrl, avatarLetter, isAdmin, setUser, logout } = useAuth()
const { toast } = useToast()

// ---------- 基本资料 ----------
const form = ref({
  nickname: '',
  email: '',
  bio: '',
  birthday: '',
  gender: '',
  github: '',
  contact: '',
  zodiac: '',
  age: 0
})
const savingProfile = ref(false)

function fillFromUser(u) {
  if (!u) return
  form.value = {
    nickname: u.nickname || '',
    email: u.email === 'admin@localhost' ? '' : (u.email || ''),
    bio: u.bio || '',
    birthday: u.birthday || '',
    gender: u.gender || '',
    github: u.github || '',
    contact: u.contact || '',
    zodiac: u.zodiac || '',
    age: u.age || 0
  }
}

onMounted(async () => {
  fillFromUser(user.value)
  try {
    const me = await api.getMe()
    setUser(me)
    fillFromUser(me)
  } catch { /* 沿用本地缓存 */ }
})

async function saveProfile() {
  const nick = form.value.nickname.trim()
  if (!nick) return toast.error('昵称不能为空')
  if (nick.length > 30) return toast.error('昵称最长 30 个字符')

  const payload = {
    nickname: nick,
    bio: form.value.bio.trim(),
    birthday: form.value.birthday.trim(),
    gender: form.value.gender.trim(),
    github: form.value.github.trim(),
    contact: form.value.contact.trim()
  }
  const emailVal = form.value.email.trim()
  if (emailVal && emailVal !== (user.value?.email || '')) {
    if (!/.+@.+\..+/.test(emailVal)) return toast.error('邮箱格式不正确')
    payload.email = emailVal
  }

  savingProfile.value = true
  try {
    const u = await api.updateProfile(payload)
    setUser(u)
    fillFromUser(u)
    toast.success('个人资料已保存')
  } catch (e) {
    toast.error(e.message || '保存失败')
  } finally {
    savingProfile.value = false
  }
}

// ---------- 头像上传与裁剪（≤5MB，纯 Canvas 正方形裁剪） ----------
const stageSize = 220
const outSize = 256
const maxAvatarSize = 5 * 1024 * 1024
const allowTypes = ['image/jpeg', 'image/png', 'image/webp', 'image/gif']

const avatarInput = ref(null)
const rawImg = ref(null)
const srcUrl = ref('')
const zoom = ref(1)
const ox = ref(0)
const oy = ref(0)
const dragging = ref(false)
const dragFrom = ref({ x: 0, y: 0, ox: 0, oy: 0 })
const uploadingAvatar = ref(false)

const baseScale = computed(() => {
  if (!rawImg.value) return 1
  const { naturalWidth: w, naturalHeight: h } = rawImg.value
  return Math.max(stageSize / w, stageSize / h)
})
const displayW = computed(() => (rawImg.value ? rawImg.value.naturalWidth * baseScale.value * zoom.value : 0))
const displayH = computed(() => (rawImg.value ? rawImg.value.naturalHeight * baseScale.value * zoom.value : 0))

function clampOffset() {
  ox.value = Math.min(0, Math.max(ox.value, stageSize - displayW.value))
  oy.value = Math.min(0, Math.max(oy.value, stageSize - displayH.value))
}

function chooseAvatar(e) {
  const f = e.target.files && e.target.files[0]
  e.target.value = ''
  if (!f) return
  if (f.size > maxAvatarSize) return toast.error('头像不能超过 5MB')
  if (!allowTypes.includes(f.type)) return toast.error('仅支持 jpg / png / webp / gif 图片')
  if (srcUrl.value) URL.revokeObjectURL(srcUrl.value)
  const img = new Image()
  img.onload = () => {
    rawImg.value = img
    zoom.value = 1
    ox.value = (stageSize - displayW.value) / 2
    oy.value = (stageSize - displayH.value) / 2
    clampOffset()
  }
  srcUrl.value = URL.createObjectURL(f)
  img.src = srcUrl.value
}

function onDown(ev) {
  if (!rawImg.value) return
  dragging.value = true
  dragFrom.value = { x: ev.clientX, y: ev.clientY, ox: ox.value, oy: oy.value }
}
function onMove(ev) {
  if (!dragging.value) return
  ox.value = dragFrom.value.ox + (ev.clientX - dragFrom.value.x)
  oy.value = dragFrom.value.oy + (ev.clientY - dragFrom.value.y)
  clampOffset()
}
function onUp() { dragging.value = false }

function cancelCrop() {
  rawImg.value = null
  if (srcUrl.value) URL.revokeObjectURL(srcUrl.value)
  srcUrl.value = ''
}

async function uploadAvatar() {
  const img = rawImg.value
  if (!img) return
  const s = baseScale.value * zoom.value
  const sx = -ox.value / s
  const sy = -oy.value / s
  const sw = stageSize / s
  uploadingAvatar.value = true
  try {
    const canvas = document.createElement('canvas')
    canvas.width = outSize
    canvas.height = outSize
    const ctx = canvas.getContext('2d')
    ctx.imageSmoothingQuality = 'high'
    ctx.drawImage(img, sx, sy, sw, sw, 0, 0, outSize, outSize)
    const blob = await new Promise((res) => canvas.toBlob(res, 'image/jpeg', 0.92))
    if (!blob) throw new Error('图片处理失败')
    if (blob.size > maxAvatarSize) throw new Error('处理后的头像超过 5MB，请换一张图')
    const file = new File([blob], 'avatar.jpg', { type: 'image/jpeg' })
    const data = await api.uploadAvatar(file)
    setUser({ avatar: data.avatar })
    toast.success('头像已更新')
    cancelCrop()
  } catch (e) {
    toast.error(e.message || '上传失败')
  } finally {
    uploadingAvatar.value = false
  }
}

// ---------- 主页封面 ----------
const coverInput = ref(null)
const uploadingCover = ref(false)

async function onCoverFile(e) {
  const file = (e.target.files || [])[0]
  e.target.value = ''
  if (!file) return
  if (!file.type.startsWith('image/')) return toast.error('只能选择图片')
  uploadingCover.value = true
  try {
    const up = await api.uploadMomentImage(file)
    await api.updateProfile({ cover: up.url })
    setUser({ cover: up.url })
    toast.success('个人主页封面已更新')
  } catch (err) {
    toast.error(err.message || '上传失败')
  } finally {
    uploadingCover.value = false
  }
}

// ---------- 修改密码 ----------
const oldPassword = ref('')
const newPassword = ref('')
const confirmPassword = ref('')
const savingPwd = ref(false)
const pwdError = ref('')

async function savePassword() {
  pwdError.value = ''
  if (!oldPassword.value) return (pwdError.value = '请输入当前密码')
  if (newPassword.value.length < 6) return (pwdError.value = '新密码至少需要 6 位')
  if (newPassword.value !== confirmPassword.value) return (pwdError.value = '两次输入的新密码不一致')

  savingPwd.value = true
  try {
    await api.changePassword(oldPassword.value, newPassword.value)
    oldPassword.value = ''
    newPassword.value = ''
    confirmPassword.value = ''
    toast.success('密码修改成功')
  } catch (e) {
    pwdError.value = e.message || '修改失败'
  } finally {
    savingPwd.value = false
  }
}

// ---------- 注销账户 ----------
const deleteOpen = ref(false)
const deletePassword = ref('')
const deleteConfirmText = ref('')
const deleting = ref(false)
const deleteError = ref('')

async function confirmDeleteAccount() {
  deleteError.value = ''
  if (!deletePassword.value) return (deleteError.value = '请输入当前密码')
  if (deleteConfirmText.value.trim() !== '注销账户') {
    return (deleteError.value = '请输入「注销账户」以确认此操作')
  }
  deleting.value = true
  try {
    await api.deleteAccount(deletePassword.value)
    logout()
    toast.info('账户已注销')
    router.replace('/')
  } catch (e) {
    deleteError.value = e.message || '注销失败'
  } finally {
    deleting.value = false
  }
}

// ---------- 等级与经验 ----------
const userLevel = computed(() => Math.max(1, Number(user.value?.level || 1)))
const userPoints = computed(() => Math.max(0, Number(user.value?.points || 0)))
const toNextLevel = computed(() => (userLevel.value >= 10 ? 0 : Math.max(0, userLevel.value * 50 - userPoints.value)))
</script>

<template>
  <section class="section us-page">
    <div class="us-wrap">
      <!-- 顶部栏 -->
      <header class="us-head">
        <div>
          <h2 class="section-title"><span class="title-bar"></span> 用户设置 <span class="us-sub">Settings</span></h2>
          <p class="us-desc">管理你的头像、个人资料、登录密码与账户安全。</p>
        </div>
        <div class="us-head-right">
          <router-link v-if="user?.id" :to="`/u/${user.id}`" class="us-link-btn">查看我的主页 →</router-link>
        </div>
      </header>

      <div class="us-grid">
        <!-- 左侧：头像、账户概览与封面 -->
        <aside class="us-side">
          <div class="us-card">
            <div class="us-card-head">
              <h3>头像与形象</h3>
            </div>

            <div class="us-avatar-area">
              <span class="avatar us-avatar-lg" style="--avatar-size: 84px">
                <img v-if="avatarUrl" :src="avatarUrl" alt="头像" />
                <span v-else class="avatar-letter">{{ avatarLetter }}</span>
              </span>
              <div class="us-identity">
                <div class="us-name">{{ displayName }}<i v-if="isAdmin" class="badge-admin">站长</i></div>
                <div class="us-meta-row">ID：{{ user?.userId || '——' }}</div>
                <div class="us-meta-row">
                  Lv.{{ userLevel }} · {{ userPoints }} EXP{{ userLevel >= 10 ? '（已满级）' : ` · 距下级还差 ${toNextLevel}` }}
                </div>
              </div>
            </div>

            <!-- 裁剪预览区 -->
            <div v-if="rawImg" class="crop-box">
              <div class="crop-stage" @mousedown="onDown" @mousemove="onMove" @mouseup="onUp" @mouseleave="onUp">
                <img
                  :src="srcUrl"
                  :style="{ width: displayW + 'px', height: displayH + 'px', transform: `translate(${ox}px, ${oy}px)` }"
                  draggable="false"
                  alt="裁剪预览"
                />
                <div class="crop-frame"></div>
              </div>
              <label class="crop-zoom">
                <span>缩放</span>
                <input v-model.number="zoom" type="range" min="1" max="4" step="0.01" @input="clampOffset" />
              </label>
              <div class="us-btn-row">
                <button type="button" class="us-btn ghost" :disabled="uploadingAvatar" @click="cancelCrop">取消</button>
                <button type="button" class="us-btn primary" :disabled="uploadingAvatar" @click="uploadAvatar">
                  {{ uploadingAvatar ? '上传中…' : '保存头像' }}
                </button>
              </div>
            </div>

            <div v-else class="us-avatar-acts">
              <button type="button" class="us-btn ghost" @click="avatarInput?.click()">更换头像</button>
              <button type="button" class="us-btn ghost" :disabled="uploadingCover" @click="coverInput?.click()">
                {{ uploadingCover ? '上传中…' : '更换主页封面' }}
              </button>
              <p class="us-tip">头像支持 jpg / png / webp / gif，不超过 5MB。</p>
            </div>

            <input ref="avatarInput" type="file" accept="image/*" hidden @change="chooseAvatar" />
            <input ref="coverInput" type="file" accept="image/*" hidden @change="onCoverFile" />
          </div>
        </aside>

        <!-- 右侧：个人资料 / 修改密码 / 注销账户 -->
        <div class="us-main">
          <!-- ① 基本资料 -->
          <div class="us-card">
            <div class="us-card-head">
              <h3>基本资料</h3>
              <span class="us-card-sub">展示在个人主页与评论区</span>
            </div>

            <form class="us-form" @submit.prevent="saveProfile">
              <div class="us-row-2">
                <label class="us-field">
                  <span>昵称</span>
                  <input v-model="form.nickname" type="text" maxlength="30" placeholder="展示昵称" />
                </label>
                <label class="us-field">
                  <span>邮箱</span>
                  <input v-model="form.email" type="email" maxlength="120" placeholder="用于登录与通知" />
                </label>
              </div>

              <div class="us-row-2">
                <label class="us-field">
                  <span>出生日期<em v-if="form.zodiac" class="us-derived">{{ form.zodiac }} · {{ form.age }} 岁</em></span>
                  <input v-model="form.birthday" type="date" />
                </label>
                <label class="us-field">
                  <span>性别</span>
                  <input v-model="form.gender" type="text" maxlength="8" placeholder="如：男 / 女 / 保密" />
                </label>
              </div>

              <div class="us-row-2">
                <label class="us-field">
                  <span>GitHub</span>
                  <input v-model="form.github" type="text" maxlength="190" placeholder="https://github.com/..." />
                </label>
                <label class="us-field">
                  <span>联系方式</span>
                  <input v-model="form.contact" type="text" maxlength="190" placeholder="QQ / 微信 / Telegram 等" />
                </label>
              </div>

              <label class="us-field">
                <span>个人简介</span>
                <textarea v-model="form.bio" rows="3" maxlength="200" placeholder="简单介绍一下自己（最多 200 字）"></textarea>
              </label>

              <div class="us-card-foot">
                <button type="submit" class="us-btn primary" :disabled="savingProfile">
                  {{ savingProfile ? '保存中…' : '保存资料' }}
                </button>
              </div>
            </form>
          </div>

          <!-- ② 修改密码 -->
          <div class="us-card">
            <div class="us-card-head">
              <h3>修改密码</h3>
              <span class="us-card-sub">需验证当前密码，新密码至少 6 位</span>
            </div>

            <form class="us-form" @submit.prevent="savePassword">
              <label class="us-field">
                <span>当前密码</span>
                <input v-model="oldPassword" type="password" autocomplete="current-password" placeholder="输入原密码" />
              </label>
              <div class="us-row-2">
                <label class="us-field">
                  <span>新密码</span>
                  <input v-model="newPassword" type="password" autocomplete="new-password" placeholder="至少 6 位" />
                </label>
                <label class="us-field">
                  <span>确认新密码</span>
                  <input v-model="confirmPassword" type="password" autocomplete="new-password" placeholder="再次输入新密码" />
                </label>
              </div>

              <p v-if="pwdError" class="us-error">{{ pwdError }}</p>

              <div class="us-card-foot">
                <button type="submit" class="us-btn primary" :disabled="savingPwd">
                  {{ savingPwd ? '提交中…' : '更新密码' }}
                </button>
              </div>
            </form>
          </div>

          <!-- ③ 注销账户 -->
          <div class="us-card us-danger-card">
            <div class="us-card-head">
              <h3>注销账户</h3>
              <span class="us-card-sub">永久操作，无法撤销</span>
            </div>

            <p class="us-danger-desc">
              注销后，你的账号、头像、个人说说、评论、好友关系及签到记录将被永久删除且无法恢复。
            </p>

            <div v-if="isAdmin" class="us-tip">
              站长主账号受保护，若站点仅剩唯一管理员则无法直接注销。
            </div>

            <template v-if="!deleteOpen">
              <div class="us-card-foot">
                <button type="button" class="us-btn danger-ghost" @click="deleteOpen = true; deleteError = ''">
                  注销我的账户
                </button>
              </div>
            </template>

            <form v-else class="us-form us-delete-box" @submit.prevent="confirmDeleteAccount">
              <div class="us-row-2">
                <label class="us-field">
                  <span>当前密码</span>
                  <input v-model="deletePassword" type="password" autocomplete="current-password" placeholder="输入当前密码验证身份" />
                </label>
                <label class="us-field">
                  <span>确认口令</span>
                  <input v-model="deleteConfirmText" type="text" placeholder="请输入「注销账户」" />
                </label>
              </div>
              <p v-if="deleteError" class="us-error">{{ deleteError }}</p>
              <div class="us-card-foot">
                <button
                  type="button"
                  class="us-btn ghost"
                  :disabled="deleting"
                  @click="deleteOpen = false; deletePassword = ''; deleteConfirmText = ''; deleteError = ''"
                >
                  取消
                </button>
                <button type="submit" class="us-btn danger" :disabled="deleting">
                  {{ deleting ? '注销中…' : '确认永久注销' }}
                </button>
              </div>
            </form>
          </div>
        </div>
      </div>
    </div>
  </section>
</template>

<style scoped>
/* 极简无阴影、无荧光效果设计 */
.us-page {
  min-height: 78vh;
}
.us-wrap {
  max-width: 1020px;
  margin: 0 auto;
}

.us-head {
  display: flex;
  align-items: flex-end;
  justify-content: space-between;
  gap: 16px;
  flex-wrap: wrap;
  padding-bottom: 20px;
  margin-bottom: 26px;
  border-bottom: 1px solid var(--border);
}
.us-head .section-title { margin-bottom: 6px; }
.us-sub {
  font-size: 0.55em;
  letter-spacing: 1.2px;
  color: var(--accent-ink);
  margin-left: 6px;
}
.us-desc {
  color: var(--text-dim);
  font-size: 13.5px;
}
.us-link-btn {
  display: inline-flex;
  align-items: center;
  padding: 7px 14px;
  border-radius: 999px;
  border: 1px solid var(--border);
  background: var(--card);
  color: var(--text);
  font-size: 13px;
  text-decoration: none;
  transition: border-color 0.16s ease, color 0.16s ease;
}
.us-link-btn:hover {
  border-color: var(--accent);
  color: var(--accent-ink);
  text-decoration: none;
}

.us-grid {
  display: grid;
  grid-template-columns: 300px minmax(0, 1fr);
  gap: 20px;
  align-items: start;
}
.us-main {
  display: flex;
  flex-direction: column;
  gap: 18px;
}

.us-card {
  background: var(--card);
  border: 1px solid var(--border);
  border-radius: 14px;
  padding: 20px;
  box-shadow: none;
}
.us-card-head {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: 10px;
  flex-wrap: wrap;
  padding-bottom: 12px;
  margin-bottom: 16px;
  border-bottom: 1px solid var(--border);
}
.us-card-head h3 {
  font-size: 15px;
  font-weight: 700;
  color: var(--text);
}
.us-card-sub {
  font-size: 12px;
  color: var(--text-dim);
}

/* 左侧头像区 */
.us-avatar-area {
  display: flex;
  flex-direction: column;
  align-items: center;
  text-align: center;
  gap: 12px;
  margin-bottom: 16px;
}
.us-avatar-lg {
  border: 2px solid var(--border);
}
.us-identity {
  display: flex;
  flex-direction: column;
  gap: 4px;
  min-width: 0;
  width: 100%;
}
.us-name {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
  font-size: 16px;
  font-weight: 700;
  color: var(--text);
}
.us-meta-row {
  font-family: var(--font-mono);
  font-size: 12px;
  color: var(--text-dim);
}
.us-avatar-acts {
  display: flex;
  flex-direction: column;
  gap: 8px;
}
.us-tip {
  font-size: 12px;
  color: var(--text-dim);
  line-height: 1.6;
}

/* 头像裁剪 */
.crop-box {
  display: flex;
  flex-direction: column;
  gap: 12px;
}
.crop-stage {
  position: relative;
  width: 220px;
  height: 220px;
  margin: 0 auto;
  overflow: hidden;
  border-radius: 12px;
  background: var(--bg-alt);
  border: 1px solid var(--border);
  cursor: grab;
  touch-action: none;
}
.crop-stage:active { cursor: grabbing; }
.crop-stage img {
  position: absolute;
  left: 0;
  top: 0;
  max-width: none;
  user-select: none;
  pointer-events: none;
}
.crop-frame {
  position: absolute;
  inset: 0;
  border: 2px solid rgba(255, 255, 255, 0.85);
  border-radius: 12px;
  pointer-events: none;
}
.crop-zoom {
  display: flex;
  align-items: center;
  gap: 10px;
  font-size: 12.5px;
  color: var(--text-dim);
}
.crop-zoom input[type='range'] {
  flex: 1;
  accent-color: var(--accent);
}
.us-btn-row {
  display: flex;
  justify-content: flex-end;
  gap: 8px;
}

/* 表单 */
.us-form {
  display: flex;
  flex-direction: column;
  gap: 14px;
}
.us-row-2 {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 14px;
}
.us-field {
  display: flex;
  flex-direction: column;
  gap: 6px;
}
.us-field > span {
  display: flex;
  align-items: center;
  justify-content: space-between;
  font-size: 12.5px;
  font-weight: 600;
  color: var(--text-dim);
}
.us-derived {
  font-style: normal;
  font-weight: 500;
  color: var(--accent-ink);
  font-size: 11.5px;
}
.us-field input,
.us-field textarea {
  width: 100%;
  border: 1px solid var(--border);
  border-radius: 10px;
  padding: 9px 12px;
  font: inherit;
  font-size: 13.5px;
  color: var(--text);
  background: var(--bg);
  outline: none;
  box-shadow: none;
  transition: border-color 0.16s ease, background 0.16s ease;
}
.us-field input:focus,
.us-field textarea:focus {
  border-color: var(--accent);
  background: var(--card);
  box-shadow: none;
}
.us-field textarea {
  resize: vertical;
  min-height: 76px;
}

.us-card-foot {
  display: flex;
  justify-content: flex-end;
  gap: 10px;
  padding-top: 4px;
}

/* 扁平极简按钮（无荧光/无阴影） */
.us-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  padding: 8px 16px;
  border-radius: 9px;
  border: 1px solid var(--border);
  background: var(--card);
  color: var(--text);
  font: inherit;
  font-size: 13px;
  font-weight: 600;
  cursor: pointer;
  box-shadow: none;
  transition: background 0.15s ease, border-color 0.15s ease, color 0.15s ease;
}
.us-btn:disabled {
  opacity: 0.55;
  cursor: not-allowed;
}
.us-btn.primary {
  background: var(--accent);
  border-color: var(--accent);
  color: #fff;
}
.us-btn.primary:hover:not(:disabled) {
  filter: brightness(0.94);
}
.us-btn.ghost:hover:not(:disabled) {
  border-color: var(--accent);
  color: var(--accent-ink);
  background: var(--accent-soft);
}
.us-btn.danger-ghost {
  border-color: color-mix(in srgb, #e5484d 40%, var(--border));
  color: #e5484d;
}
.us-btn.danger-ghost:hover:not(:disabled) {
  background: rgba(229, 72, 77, 0.08);
  border-color: #e5484d;
}
.us-btn.danger {
  background: #e5484d;
  border-color: #e5484d;
  color: #fff;
}
.us-btn.danger:hover:not(:disabled) {
  filter: brightness(0.92);
}

.us-error {
  color: #e5484d;
  font-size: 13px;
}

/* 危险操作区 */
.us-danger-card {
  border-color: color-mix(in srgb, #e5484d 30%, var(--border));
}
.us-danger-desc {
  font-size: 13px;
  color: var(--text-dim);
  line-height: 1.7;
  margin-bottom: 12px;
}
.us-delete-box {
  margin-top: 12px;
  padding-top: 14px;
  border-top: 1px solid var(--border);
}

@media (max-width: 820px) {
  .us-grid {
    grid-template-columns: 1fr;
  }
}
@media (max-width: 640px) {
  .us-page { padding: 20px 14px 40px; }
  .us-row-2 { grid-template-columns: 1fr; }
  .us-card { padding: 16px; }
}
</style>
