<script setup>
import { t } from '../i18n'
import { onMounted, ref } from 'vue'
import { api } from '../api'
import AltchaBox from '../components/AltchaBox.vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '../stores/auth'

const router = useRouter()
const auth = useAuthStore()

const username = ref('')
const displayName = ref('')
const password = ref('')
const submitting = ref(false)
const captcha = ref(false)
const proof = ref('')
// Une preuve ne sert qu'une fois : recréer la case après un échec.
const attempt = ref(0)

onMounted(async () => {
  try {
    captcha.value = (await api.captcha()).required === true
  } catch (err) {
    auth.error = err.message
  }
})

async function submit() {
  submitting.value = true
  const ok = await auth.register(username.value, password.value, displayName.value, proof.value)
  submitting.value = false
  if (ok) {
    router.push('/admin')
  } else {
    proof.value = ''
    attempt.value++
  }
}
</script>

<template>
  <div class="auth-page">
    <div class="box">
      <div class="logo">Tik<span>Links</span></div>
      <div class="tagline">{{ t('auth.tagline') }}</div>
      <div class="card">
        <div class="card-title">{{ t('auth.registerTitle') }}</div>
        <div v-if="auth.error" class="error">{{ auth.error }}</div>
        <form @submit.prevent="submit">
          <div class="form-group">
            <label>{{ t('auth.username') }}</label>
            <input v-model="username" type="text" :placeholder="t('auth.usernamePlaceholder')" required autocomplete="username" />
          </div>
          <div class="form-group">
            <label>{{ t('auth.displayName') }}</label>
            <input v-model="displayName" type="text" :placeholder="t('auth.displayNamePlaceholder')" />
          </div>
          <div class="form-group">
            <label>{{ t('auth.password') }}</label>
            <input
              v-model="password"
              type="password"
              placeholder="••••••••"
              required
              minlength="8"
              autocomplete="new-password"
            />
          </div>
          <AltchaBox v-if="captcha" :key="attempt" @proof="proof = $event" />
          <button type="submit" class="btn" :disabled="submitting || (captcha && !proof)">
            <i class="fa-solid fa-user-plus"></i>
            {{ submitting ? t('auth.creating') : t('home.create') }}
          </button>
        </form>
        <div class="switch">
          {{ t('auth.haveAccount') }} <router-link to="/login">{{ t('auth.login') }}</router-link>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.auth-page {
  min-height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
  background-image:
    radial-gradient(ellipse at 30% 30%, rgba(0, 255, 255, 0.06), transparent 60%),
    radial-gradient(ellipse at 70% 70%, rgba(255, 0, 255, 0.06), transparent 60%);
}

.box {
  width: 100%;
  max-width: 400px;
  padding: 20px;
}

.logo {
  font-size: 2rem;
  color: var(--neon);
  text-shadow: 0 0 20px var(--neon), 0 0 40px rgba(0, 255, 255, 0.3);
  text-align: center;
  margin-bottom: 8px;
}

.logo span {
  color: var(--magenta);
}

.tagline {
  text-align: center;
  color: #7080a0;
  font-size: 0.78rem;
  margin-bottom: 32px;
  letter-spacing: 1px;
}

.card {
  background: rgba(255, 255, 255, 0.04);
  border: 1px solid rgba(0, 255, 255, 0.2);
  border-radius: 14px;
  padding: 28px;
}

.card-title {
  font-size: 0.9rem;
  color: var(--neon);
  margin-bottom: 20px;
  text-align: center;
  letter-spacing: 2px;
}

.form-group {
  margin-bottom: 16px;
}

label {
  display: block;
  font-size: 0.75rem;
  color: #7080a0;
  margin-bottom: 6px;
}

input {
  width: 100%;
  padding: 11px 14px;
  background: rgba(255, 255, 255, 0.04);
  border: 1px solid rgba(0, 255, 255, 0.2);
  border-radius: 8px;
  color: #e0e8ff;
  font-size: 0.9rem;
  outline: none;
  transition: all 0.2s;
}

input:focus {
  border-color: var(--neon);
  box-shadow: 0 0 0 2px rgba(0, 255, 255, 0.1);
}

.btn {
  width: 100%;
  padding: 12px;
  border: none;
  border-radius: 8px;
  background: linear-gradient(90deg, var(--neon), var(--magenta));
  color: #000;
  font-size: 0.95rem;
  font-weight: 700;
  cursor: pointer;
  transition: all 0.25s;
  margin-top: 6px;
}

.btn:disabled {
  opacity: 0.6;
  cursor: wait;
}

.btn:hover:not(:disabled) {
  filter: brightness(1.1);
  transform: translateY(-1px);
  box-shadow: 0 4px 20px rgba(0, 255, 255, 0.3);
}

.switch {
  text-align: center;
  margin-top: 16px;
  font-size: 0.8rem;
  color: #7080a0;
}

.switch a {
  color: var(--neon);
  text-decoration: none;
}
</style>
