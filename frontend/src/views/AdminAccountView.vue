<script setup>
// ============================================================
// AdminAccountView.vue —— 后台「设置」：站长名称 / 邮箱 / 密码
//
// 三块互不影响，各自独立保存：
//   · 名称、邮箱 → PUT /api/user/profile（前端同步更新 useAuth 里的 user）
//   · 密码       → PUT /api/user/password（要验证原密码）
// ============================================================
import { computed, onMounted, ref } from 'vue'
import { api } from '../api'
import { splitName } from '../utils/splitName'
import { useAuth } from '../composables/useAuth'
import { useToast } from '../composables/useToast'

const { user, displayName, avatarUrl, avatarLetter, setUser } = useAuth()
const { toast } = useToast()

const username = ref('')   // 登录名（站长名称）
const nickname = ref('')   // 对外昵称
// 昵称实时预览：| 前半段走主题色
const nickParts = computed(() => (nickname.value.trim() ? splitName(nickname.value.trim()) : { pre: '', main: '' }))
const email = ref('')
// 站长资料（星座 / 年龄由后端按出生日期算出来）
const profile = ref({ birthday: '', gender: '', github: '', contact: '', bio: '', zodiac: '', age: 0 })
const savingProfile = ref(false)
const savingUser = ref(false)
const savingName = ref(false)
const savingEmail = ref(false)

const oldPwd = ref('')
const newPwd = ref('')
const newPwd2 = ref('')
const savingPwd = ref(false)
const pwdError = ref('')

onMounted(() => {
  username.value = user.value?.username || ''
  nickname.value = user.value?.nickname || ''
  const u = user.value || {}
  profile.value = {
    birthday: u.birthday || '',
    gender: u.gender || '',
    github: u.github || '',
    contact: u.contact || '',
    bio: u.bio || '',
    zodiac: u.zodiac || '',
    age: u.age || 0
  }
  email.value = user.value?.email === 'admin@localhost' ? '' : user.value?.email || ''
})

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

async function saveName() {
  const v = nickname.value.trim()
  if (!v) return toast.error('名称不能为空')
  if (v === (user.value?.nickname || '')) return toast.info('名称没有变化')
  savingName.value = true
  try {
    const u = await api.updateProfile({ nickname: v })
    setUser({ nickname: u.nickname })
    toast.success('名称已保存')
  } catch (e) {
    toast.error(e.message)
  } finally {
    savingName.value = false
  }
}

async function saveProfile() {
  savingProfile.value = true
  try {
    const u = await api.updateProfile({
      birthday: profile.value.birthday,
      gender: profile.value.gender,
      github: profile.value.github,
      contact: profile.value.contact,
      bio: profile.value.bio
    })
    // 用后端算好的星座 / 年龄回填
    profile.value.zodiac = u.zodiac || ''
    profile.value.age = u.age || 0
    setUser({ birthday: u.birthday, gender: u.gender, github: u.github, contact: u.contact, bio: u.bio, zodiac: u.zodiac, age: u.age })
    toast.success('资料已保存')
  } catch (e) {
    toast.error(e.message)
  } finally {
    savingProfile.value = false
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
  <div class="adm-page">
    <header class="adm-hero">
      <div class="adm-hero-text">
        <span class="adm-kicker">Account</span>
        <h1><span class="title-bar"></span>设置</h1>
        <p>站长的对外资料与账号安全。每张卡片独立保存，互不影响。</p>
      </div>
      <div class="adm-hero-actions">
        <div class="me-chip">
          <span class="avatar" style="--avatar-size: 40px">
            <img v-if="avatarUrl" :src="avatarUrl" alt="" />
            <span v-else class="acc-avatar-letter">{{ avatarLetter }}</span>
          </span>
          <span class="me-text">
            <b>{{ displayName }}<i class="badge-admin">站长</i></b>
            <small>{{ user?.email }}</small>
          </span>
        </div>
      </div>
    </header>

    <!-- ================= ① 对外资料 ================= -->
    <section class="adm-section">
      <div class="adm-section-head">
        <h2><span class="title-bar"></span>对外资料</h2>
        <span class="en">Profile</span>
        <span class="sub">显示在首页首屏、资料卡、导航栏和评论区</span>
      </div>
      <div class="adm-grid cols-3">
        <!-- 昵称 -->
        <div class="adm-card">
          <div class="adm-card-head">
            <span class="adm-ico" aria-hidden="true">🌸</span>
            <div class="adm-card-title">
              <h3>昵称</h3>
              <p>用 <code>|</code> 分隔主题色 / 正文两部分，如 <code>凛冬|RinEyce</code></p>
            </div>
          </div>
          <div class="adm-card-body">
            <div class="nick-preview">
              <span class="avatar" style="--avatar-size: 56px">
                <img v-if="avatarUrl" :src="avatarUrl" alt="" />
                <span v-else class="acc-avatar-letter">{{ avatarLetter }}</span>
              </span>
              <span class="nick-preview-name">
                <span class="accent">{{ nickParts.pre }}</span>{{ nickParts.main || (nickParts.pre ? '' : '未设置') }}
              </span>
            </div>
            <input v-model="nickname" class="adm-input" type="text" maxlength="30" placeholder="昵称" />
          </div>
          <div class="adm-card-foot">
            <span class="adm-hint">头像在前台右上角「个人资料」里更换</span>
            <div class="btns">
              <button class="btn-sm" :disabled="savingName" @click="saveName">
                {{ savingName ? '保存中…' : '保存' }}
              </button>
            </div>
          </div>
        </div>

        <!-- 站长资料 -->
        <div class="adm-card span-2">
          <div class="adm-card-head">
            <span class="adm-ico" aria-hidden="true">🪪</span>
            <div class="adm-card-title">
              <h3>站长资料</h3>
              <p>同步到首页左侧资料卡；星座和年龄由出生日期自动得出。</p>
            </div>
          </div>
          <div class="adm-card-body">
            <div class="profile-grid">
              <label class="f">
                <span>出生日期</span>
                <input v-model="profile.birthday" class="adm-input" type="date" />
              </label>
              <label class="f">
                <span>星座（自动）</span>
                <input :value="profile.zodiac || '—'" class="adm-input" type="text" readonly />
              </label>
              <label class="f">
                <span>年龄（自动）</span>
                <input :value="profile.age ? profile.age + ' 岁' : '—'" class="adm-input" type="text" readonly />
              </label>
              <label class="f">
                <span>性别</span>
                <input v-model="profile.gender" class="adm-input" type="text" maxlength="8" placeholder="男 / 女 / 保密" />
              </label>
              <label class="f">
                <span>GitHub 主页</span>
                <input v-model="profile.github" class="adm-input" type="text" placeholder="https://github.com/xxx" />
              </label>
              <label class="f">
                <span>联系方式</span>
                <input v-model="profile.contact" class="adm-input" type="text" placeholder="QQ / 微信 / Telegram…" />
              </label>
              <label class="f wide">
                <span>资料卡简介</span>
                <input v-model="profile.bio" class="adm-input" type="text" maxlength="200" placeholder="一句话介绍自己" />
              </label>
            </div>
          </div>
          <div class="adm-card-foot">
            <span class="adm-hint">保存后首页资料卡立即更新</span>
            <div class="btns">
              <button class="btn-sm" :disabled="savingProfile" @click="saveProfile">
                {{ savingProfile ? '保存中…' : '保存资料' }}
              </button>
            </div>
          </div>
        </div>
      </div>
    </section>

    <!-- ================= ② 账号安全 ================= -->
    <section class="adm-section">
      <div class="adm-section-head">
        <h2><span class="title-bar"></span>账号安全</h2>
        <span class="en">Security</span>
        <span class="sub">登录凭据，只有你自己能看到</span>
      </div>
      <div class="adm-grid cols-3">
        <!-- 登录名 -->
        <div class="adm-card">
          <div class="adm-card-head">
            <span class="adm-ico" aria-hidden="true">👤</span>
            <div class="adm-card-title">
              <h3>登录名</h3>
              <p>只用于登录、不对外显示；3–32 位字母 / 数字 / <code>_</code> / <code>-</code></p>
            </div>
          </div>
          <div class="adm-card-body">
            <input v-model="username" class="adm-input mono" type="text" maxlength="32" placeholder="admin" />
          </div>
          <div class="adm-card-foot">
            <span class="adm-hint">改后下次用新名字登录</span>
            <div class="btns">
              <button class="btn-sm" :disabled="savingUser" @click="saveUsername">
                {{ savingUser ? '保存中…' : '保存' }}
              </button>
            </div>
          </div>
        </div>

        <!-- 邮箱 -->
        <div class="adm-card">
          <div class="adm-card-head">
            <span class="adm-ico" aria-hidden="true">✉️</span>
            <div class="adm-card-title">
              <h3>邮箱</h3>
              <p>同样可用于登录（首页 / 后台都可以填邮箱）。</p>
            </div>
          </div>
          <div class="adm-card-body">
            <input v-model="email" class="adm-input" type="email" placeholder="you@example.com" />
          </div>
          <div class="adm-card-foot">
            <span class="adm-hint">需为有效邮箱格式</span>
            <div class="btns">
              <button class="btn-sm" :disabled="savingEmail" @click="saveEmail">
                {{ savingEmail ? '保存中…' : '保存' }}
              </button>
            </div>
          </div>
        </div>

        <!-- 密码 -->
        <div class="adm-card">
          <div class="adm-card-head">
            <span class="adm-ico" aria-hidden="true">🔑</span>
            <div class="adm-card-title">
              <h3>登录密码</h3>
              <p>至少 6 位，改完立即生效。</p>
            </div>
          </div>
          <div class="adm-card-body pwd-col">
            <input v-model="oldPwd" class="adm-input" type="password" autocomplete="current-password" placeholder="当前密码" />
            <input v-model="newPwd" class="adm-input" type="password" autocomplete="new-password" placeholder="新密码" />
            <input v-model="newPwd2" class="adm-input" type="password" autocomplete="new-password" placeholder="再输入一次新密码" />
            <p v-if="pwdError" class="err">{{ pwdError }}</p>
          </div>
          <div class="adm-card-foot">
            <span class="adm-hint">请妥善保管</span>
            <div class="btns">
              <button class="btn-sm" :disabled="savingPwd" @click="savePwd">
                {{ savingPwd ? '更新中…' : '更新密码' }}
              </button>
            </div>
          </div>
        </div>
      </div>
    </section>
  </div>
</template>

<style scoped>
/* 页头右侧：当前站长小名片 */
.me-chip {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 8px 16px 8px 8px;
  border-radius: 999px;
  background: color-mix(in srgb, var(--card) 80%, transparent);
  border: 1px solid color-mix(in srgb, var(--accent) 22%, var(--glass-border));
}
.me-chip .avatar { border: 1px solid var(--border); }
.me-text { display: flex; flex-direction: column; min-width: 0; line-height: 1.35; }
.me-text b { font-size: 14px; }
.me-text small { font-size: 11.5px; color: var(--text-dim); font-family: var(--font-mono); }

.acc-avatar-letter {
  width: 100%;
  height: 100%;
  display: grid;
  place-items: center;
  background: var(--accent-soft);
  color: var(--accent);
  font-weight: 700;
  font-size: 18px;
}

/* 昵称预览：头像 + 实时渲染的双色昵称 */
.nick-preview {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 12px 14px;
  margin-bottom: 12px;
  border-radius: 12px;
  background: color-mix(in srgb, var(--accent) 6%, transparent);
  border: 1px solid color-mix(in srgb, var(--accent) 14%, transparent);
}
.nick-preview .avatar { border: 1px solid var(--border); }
.nick-preview-name {
  font-size: 17px;
  font-weight: 700;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

/* 站长资料：三列表单，简介占满一行 */
.profile-grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 12px 14px;
}
.f { display: flex; flex-direction: column; gap: 5px; min-width: 0; }
.f.wide { grid-column: 1 / -1; }
.f > span { font-size: 12.5px; color: var(--text-dim); }

.mono { font-family: var(--font-mono); }
.pwd-col { display: flex; flex-direction: column; gap: 10px; }
.err { color: #e5484d; font-size: 12.5px; margin: 0; }

@media (max-width: 640px) {
  .profile-grid { grid-template-columns: minmax(0, 1fr) minmax(0, 1fr); }
}
</style>
