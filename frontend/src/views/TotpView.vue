<script setup>
import { t } from '../i18n'
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { api } from '../api'
import { useAuthStore } from '../stores/auth'

const router = useRouter()
const auth = useAuthStore()

const code = ref('')
const error = ref(null)
const submitting = ref(false)

async function submit() {
  error.value = null
  submitting.value = true
  try {
    await api.verifyTotp({ totp_code: code.value })
    await auth.fetchMe()
    router.push('/admin')
  } catch (err) {
    error.value = err.message
  } finally {
    submitting.value = false
  }
}
</script>

<template>
  <div class="totp-page">
    <div class="box">
      <div class="logo">Tik<span>Links</span></div>
      <div class="tagline">{{ t('totp.tagline') }}</div>
      <div class="card">
        <div class="card-title">{{ t('totp.title') }}</div>
        <div v-if="error" class="error">{{ error }}</div>
        <form @submit.prevent="submit">
          <div class="form-group">
            <label>{{ t('totp.label') }}</label>
            <input
              v-model="code"
              type="text"
              inputmode="numeric"
              pattern="[0-9]{6}"
              maxlength="6"
              required
              autocomplete="one-time-code"
              autofocus
            />
          </div>
          <button type="submit" class="btn" :disabled="submitting">
            <i class="fa-solid fa-shield-halved"></i>
            {{ submitting ? t('totp.verifying') : t('totp.verify') }}
          </button>
        </form>
      </div>
    </div>
  </div>
</template>

<style scoped>
.totp-page {
  min-height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 20px;
  background-image:
    radial-gradient(ellipse at 30% 30%, rgba(0, 255, 255, 0.06), transparent 60%),
    radial-gradient(ellipse at 70% 70%, rgba(255, 0, 255, 0.06), transparent 60%);
}

.box {
  width: 100%;
  max-width: 400px;
}

.logo {
  font-size: 2rem;
  color: var(--neon);
  text-shadow: 0 0 20px var(--neon);
  text-align: center;
  margin-bottom: 8px;
  font-weight: 800;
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
  font-weight: 800;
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
  font-size: 1.1rem;
  text-align: center;
  letter-spacing: 4px;
  outline: none;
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
}

.btn:disabled {
  opacity: 0.6;
  cursor: wait;
}
</style>
