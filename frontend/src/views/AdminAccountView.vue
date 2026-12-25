<script setup>
// ============================================================
// AdminAccountView.vue —— 后台「设置」（极简无卡片布局）
//
// 布局：
//   - 左侧留白 + 纯文字菜单（个人资料 / 账号安全）
//   - 中心内容区大致居中并略微偏右，取消卡片容器，自上而下简洁排布
//   - 个人资料页头像与昵称置顶，以下各项依次纵向排列
// ============================================================
import { computed, onMounted, ref } from 'vue'
import { api } from '../api'
import { splitName } from '../utils/splitName'
import { useAuth } from '../composables/useAuth'
import { useToast } from '../composables/useToast'

const { user, avatarUrl, avatarLetter, setUser } = useAuth()
const { toast } = useToast()

const activeTab = ref('profile') // 'profile' | 'security'

const username = ref('')
const nickname = ref('')
const nickParts = computed(() => (nickname.value.trim() ? splitName(nickname.value.trim()) : { pre: '', main: '' }))
const email = ref('')
const profile = ref({ birthday: '', gender: '', github: '', contact: '', bio: '', zodiac: '', age: 0 })

const savingProfile = ref(false)
const savingUser = ref(false)
const savingEmail = ref(false)

const oldPwd = ref('')
const newPwd = ref('')
const newPwd2 = ref('')
const savingPwd = ref(false)
const pwdError = ref('')

onMounted(() => {
  const u = user.value || {}
  username.value = u.username || ''
  nickname.value = u.nickname || ''
  email.value = u.email === 'admin@localhost' ? '' : (u.email || '')
  profile.value = {
    birthday: u.birthday || '',
    gender: u.gender || '',
    github: u.github || '',
    contact: u.contact || '',
    bio: u.bio || '',
    zodiac: u.zodiac || '',
    age: u.age || 0
  }
})

// 个人资料统一保存（昵称 + 生日/性别/GitHub/联系方式/简介）
async function saveProfileAll() {
  const nick = nickname.value.trim()
  if (!nick) return toast.error('昵称不能为空')
  if (nick.length > 30) return toast.error('昵称最长 30 个字符')

  savingProfile.value = true
  try {
    const u = await api.updateProfile({
      nickname: nick,
      birthday: profile.value.birthday,
      gender: profile.value.gender,
      github: profile.value.github,
      contact: profile.value.contact,
      bio: profile.value.bio
    })
    profile.value.zodiac = u.zodiac || ''
    profile.value.age = u.age || 0
    setUser({
      nickname: u.nickname,
      birthday: u.birthday,
      gender: u.gender,
      github: u.github,
      contact: u.contact,
      bio: u.bio,
      zodiac: u.zodiac,
      age: u.age
    })
    toast.success('个人资料已保存')
  } catch (e) {
    toast.error(e.message)
  } finally {
    savingProfile.value = false
  }
}

async function saveUsername() {
  const v = username.value.trim()
  if (!/^[A-Za-z0-9_-]{3,32}$/.test(v)) return toast.error('登录名需 3–32 位，只能包含字母、数字、下划线或短横线')
  if (v === (user.value?.username || '')) return toast.info('登录名没有变化')
  savingUser.value = true
  try {
    const u = await api.updateProfile({ username: v })
    setUser({ username: u.username })
    toast.success('登录名已保存，下次用新名字登录')
  } catch (e) {
    toast.error(e.message)
  } finally {
    savingUser.value = false
  }
}

async function saveEmail() {
  const v = email.value.trim()
  if (!/.+@.+\..+/.test(v)) return toast.error('邮箱格式不正确')
  savingEmail.value = true
  try {
    const u = await api.updateProfile({ email: v })
    setUser({ email: u.email })
    toast.success('邮箱已保存')
  } catch (e) {
    toast.error(e.message)
  } finally {
    savingEmail.value = false
  }
}

async function savePwd() {
  pwdError.value = ''
  if (!oldPwd.value) return (pwdError.value = '请输入原密码')
  if (newPwd.value.length < 6) return (pwdError.value = '新密码至少 6 位')
  if (newPwd.value !== newPwd2.value) return (pwdError.value = '两次输入的新密码不一致')
  savingPwd.value = true
  try {
    await api.changePassword(oldPwd.value, newPwd.value)
    oldPwd.value = newPwd.value = newPwd2.value = ''
    toast.success('密码已更新')
  } catch (e) {
    pwdError.value = e.message
  } finally {
    savingPwd.value = false
  }
}
</script>

<template>
  <div class="acc-shell">
    <!-- 左侧留白 + 纯文字菜单 -->
    <aside class="acc-nav" aria-label="设置分类">
      <button
        type="button"
        class="acc-nav-item"
        :class="{ on: activeTab === 'profile' }"
        @click="activeTab = 'profile'"
      >
        个人资料
      </button>
      <button
        type="button"
        class="acc-nav-item"
        :class="{ on: activeTab === 'security' }"
        @click="activeTab = 'security'"
      >
        账号安全
      </button>
    </aside>

    <!-- 中心偏右主体内容区（无卡片边框，简洁自上而下排版） -->
    <div class="acc-main">
      <!-- ==================== 个人资料 ==================== -->
      <section v-if="activeTab === 'profile'" class="acc-section">
        <!-- 置顶：头像 + 昵称 -->
        <div class="acc-top-profile">
          <span class="avatar acc-avatar" style="--avatar-size: 72px">
            <img v-if="avatarUrl" :src="avatarUrl" alt="站长头像" />
            <span v-else class="acc-avatar-letter">{{ avatarLetter }}</span>
          </span>
          <div class="acc-top-info">
            <div class="acc-top-name">
              <span class="accent">{{ nickParts.pre }}</span>{{ nickParts.main || (nickParts.pre ? '' : '未设置') }}
              <i class="badge-admin">站长</i>
            </div>
            <p class="acc-top-hint">头像可在前台「用户设置」中裁剪更换，首页首屏与资料卡同步使用此头像。</p>
          </div>
        </div>

        <form class="acc-form" @submit.prevent="saveProfileAll">
          <label class="acc-field">
            <span>昵称<em>使用 | 分隔主题色与正文，如 凛冬|RinEyce</em></span>
            <input v-model="nickname" type="text" maxlength="30" placeholder="凛冬|RinEyce" />
          </label>

          <label class="acc-field">
            <span>
              出生日期
              <em v-if="profile.zodiac">{{ profile.zodiac }} · {{ profile.age }} 岁</em>
            </span>
            <input v-model="profile.birthday" type="date" />
          </label>

          <label class="acc-field">
            <span>性别</span>
            <input v-model="profile.gender" type="text" maxlength="8" placeholder="男 / 女 / 保密" />
          </label>

          <label class="acc-field">
            <span>GitHub 主页</span>
            <input v-model="profile.github" type="text" placeholder="https://github.com/xxx" />
          </label>

          <label class="acc-field">
            <span>联系方式</span>
            <input v-model="profile.contact" type="text" placeholder="QQ / 微信 / Telegram…" />
          </label>

          <label class="acc-field">
            <span>个人简介</span>
            <textarea v-model="profile.bio" rows="3" maxlength="200" placeholder="一句话介绍自己（同步至首页资料卡）"></textarea>
          </label>

          <div class="acc-actions">
            <button type="submit" class="acc-pill-btn" :disabled="savingProfile">
              {{ savingProfile ? '保存中…' : '保存个人资料' }}
            </button>
          </div>
        </form>
      </section>

      <!-- ==================== 账号安全 ==================== -->
      <section v-else class="acc-section">
        <div class="acc-sec-head">
          <h2>账号安全</h2>
          <p>登录凭据仅自己可见，各项独立保存。</p>
        </div>

        <div class="acc-block">
          <label class="acc-field">
            <span>登录名<em>3–32 位字母、数字、下划线或短横线</em></span>
            <input v-model="username" class="mono" type="text" maxlength="32" placeholder="admin" />
          </label>
          <div class="acc-actions">
            <button type="button" class="acc-pill-btn" :disabled="savingUser" @click="saveUsername">
              {{ savingUser ? '保存中…' : '保存登录名' }}
            </button>
          </div>
        </div>

        <div class="acc-block">
          <label class="acc-field">
            <span>绑定邮箱<em>可用于前台与后台登录</em></span>
            <input v-model="email" type="email" placeholder="you@example.com" />
          </label>
          <div class="acc-actions">
            <button type="button" class="acc-pill-btn" :disabled="savingEmail" @click="saveEmail">
              {{ savingEmail ? '保存中…' : '保存邮箱' }}
            </button>
          </div>
        </div>

        <form class="acc-block" @submit.prevent="savePwd">
          <div class="acc-pwd-title">修改密码</div>
          <label class="acc-field">
            <span>当前密码</span>
            <input v-model="oldPwd" type="password" autocomplete="current-password" placeholder="输入当前密码" />
          </label>
          <label class="acc-field">
            <span>新密码<em>至少 6 位</em></span>
            <input v-model="newPwd" type="password" autocomplete="new-password" placeholder="设置新密码" />
          </label>
          <label class="acc-field">
            <span>确认新密码</span>
            <input v-model="newPwd2" type="password" autocomplete="new-password" placeholder="再次输入新密码" />
          </label>
          <p v-if="pwdError" class="acc-err">{{ pwdError }}</p>
          <div class="acc-actions">
            <button type="submit" class="acc-pill-btn" :disabled="savingPwd">
              {{ savingPwd ? '更新中…' : '更新密码' }}
            </button>
          </div>
        </form>
      </section>
    </div>
  </div>
</template>

<style scoped>
/* 无卡片极简布局：左侧纯文字放大菜单（悬停变椭圆蓝）+ 内容区适当左移 */
.acc-shell {
  display: grid;
  grid-template-columns: 0.35fr 176px minmax(0, 560px) 1fr;
  align-items: start;
  gap: 0 46px;
  padding: 24px 0 48px;
}

.acc-nav {
  grid-column: 2;
  position: sticky;
  top: 112px;
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 16px;
  padding-top: 6px;
}
.acc-nav-item {
  border: none;
  background: transparent;
  padding: 9px 22px;
  border-radius: 999px;
  font: inherit;
  font-size: 16px;
  font-weight: 500;
  color: var(--adm-muted);
  cursor: pointer;
  text-align: left;
  transition: background 0.16s ease, color 0.16s ease;
}
.acc-nav-item.on {
  color: var(--adm-blue);
  font-weight: 700;
}
.acc-nav-item:hover {
  background: var(--adm-blue);
  color: #fff;
}

.acc-main {
  grid-column: 3;
  min-width: 0;
}
.acc-section {
  display: flex;
  flex-direction: column;
  gap: 24px;
}

/* 个人资料置顶头像与昵称 */
.acc-top-profile {
  display: flex;
  align-items: center;
  gap: 18px;
  padding-bottom: 22px;
  border-bottom: 1px solid var(--adm-border);
}
.acc-avatar {
  flex-shrink: 0;
  border: 2px solid var(--adm-card);
}
.acc-avatar-letter {
  width: 100%;
  height: 100%;
  display: grid;
  place-items: center;
  background: var(--adm-blue-soft);
  color: var(--adm-blue);
  font-weight: 700;
  font-size: 22px;
}
.acc-top-info {
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 5px;
}
.acc-top-name {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 20px;
  font-weight: 700;
  color: var(--adm-text);
  line-height: 1.3;
}
.acc-top-hint {
  font-size: 12.5px;
  color: var(--adm-muted);
  line-height: 1.55;
}

/* 账号安全顶标 */
.acc-sec-head {
  padding-bottom: 16px;
  border-bottom: 1px solid var(--adm-border);
}
.acc-sec-head h2 {
  font-size: 18px;
  font-weight: 700;
  color: var(--adm-text);
  margin-bottom: 4px;
}
.acc-sec-head p {
  font-size: 12.5px;
  color: var(--adm-muted);
}

/* 自上而下纵向表单 */
.acc-form,
.acc-block {
  display: flex;
  flex-direction: column;
  gap: 16px;
}
.acc-block {
  padding-bottom: 24px;
  border-bottom: 1px solid var(--adm-border);
}
.acc-block:last-child {
  border-bottom: none;
  padding-bottom: 0;
}
.acc-pwd-title {
  font-size: 14.5px;
  font-weight: 700;
  color: var(--adm-text);
}

.acc-field {
  display: flex;
  flex-direction: column;
  gap: 6px;
}
.acc-field > span {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: 10px;
  font-size: 13px;
  font-weight: 600;
  color: var(--adm-text);
}
.acc-field > span em {
  font-style: normal;
  font-weight: 400;
  font-size: 11.5px;
  color: var(--adm-muted);
}
.acc-field input,
.acc-field textarea {
  width: 100%;
  min-width: 0;
  padding: 10px 14px;
  border: 1px solid var(--adm-border);
  border-radius: 10px;
  background: var(--adm-card);
  color: var(--adm-text);
  font: inherit;
  font-size: 13.5px;
  outline: none;
  transition: border-color 0.16s ease;
}
.acc-field input:focus,
.acc-field textarea:focus {
  border-color: var(--adm-blue);
}
.acc-field textarea {
  resize: vertical;
  min-height: 82px;
}
.mono { font-family: var(--font-mono); }
.acc-err { color: var(--adm-red); font-size: 12.5px; margin: 0; }

.acc-actions {
  display: flex;
  justify-content: flex-start;
  padding-top: 2px;
}
.acc-pill-btn {
  border: none;
  border-radius: 999px;
  background: var(--adm-blue);
  color: #fff;
  font: inherit;
  font-size: 13px;
  font-weight: 600;
  padding: 8px 22px;
  cursor: pointer;
  transition: opacity 0.15s ease;
}
.acc-pill-btn:hover:not(:disabled) { opacity: 0.9; }
.acc-pill-btn:disabled { opacity: 0.5; cursor: not-allowed; }

@media (max-width: 960px) {
  .acc-shell {
    grid-template-columns: 120px minmax(0, 1fr);
    gap: 24px;
    padding: 16px 8px 36px;
  }
  .acc-nav { grid-column: 1; }
  .acc-main { grid-column: 2; }
}
@media (max-width: 640px) {
  .acc-shell {
    grid-template-columns: 1fr;
    gap: 18px;
    padding: 8px 0 32px;
  }
  .acc-nav {
    grid-column: 1;
    position: static;
    flex-direction: row;
    gap: 20px;
    padding-bottom: 10px;
    border-bottom: 1px solid var(--adm-border);
  }
  .acc-main { grid-column: 1; }
}
</style>
