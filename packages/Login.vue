<script setup lang="ts">
// Login forms adapted from Gin-Vue-Admin and vue3-vant-mobile
import { ref, reactive } from 'vue'
import { role } from './request'
import { useUserStore } from './store'
import Brand from './Brand.vue'
const userStore = useUserStore(),
  loading = ref(false),
  error = ref('')
const title =
  role === 'admin'
    ? '运营管理中心'
    : role === 'app'
      ? '校园配送服务'
      : '快递员工作台'
const postData = reactive({
  Username: role === 'admin' ? 'admin' : role === 'app' ? 'student' : 'courier',
  Password: '',
})
async function login() {
  if (loading.value) return
  try {
    loading.value = true
    await userStore.login(postData)
  } catch (e: any) {
    error.value = e.message
  } finally {
    loading.value = false
  }
}
</script>
<template>
  <main class="login" :class="{ desktop: role === 'admin' }">
    <section>
      <Brand />
      <h1>{{ title }}</h1>
      <p class="muted">智慧校园机器人调度平台</p>
      <van-form @submit="login"
        ><van-cell-group inset>
          <van-field
            v-model="postData.Username"
            placeholder="请输入用户名"
            label="账号"
            :rules="[{ required: true }]"
          />
          <van-field
            v-model="postData.Password"
            type="password"
            label="密码"
            placeholder="请输入密码"
            :rules="[{ required: true }]"
          /> </van-cell-group
        ><van-button
          :loading="loading"
          type="primary"
          native-type="submit"
          round
          block
          >登录</van-button
        ></van-form
      >
      <p v-if="error || userStore.error" style="color: #c63737">
        {{ error || userStore.error }}
      </p>
      <small>模拟环境 · 请使用分配的账号和密码</small>
      <a href="/" class="link">切换入口</a>
    </section>
  </main>
</template>
<style scoped>
.login {
  min-height: 100vh;
  min-height: 100dvh;
  grid-template-columns: minmax(0, 1fr);
  display: grid;
  place-items: center;
  background: linear-gradient(162deg, #e3ecff, transparent 50%), #f6f8fc;
  padding: 24px;
}
.login:not(.desktop) {
  padding: max(var(--page-pad), env(safe-area-inset-top, 0px)) var(--page-pad)
    max(var(--page-pad), env(safe-area-inset-bottom, 0px));
  --brand-width: clamp(116px, 35vw, 152px);
}
.login:not(.desktop) section {
  padding: var(--stack-gap) 0;
  width: min(92%, 360px);
}
.login:not(.desktop) h1 {
  font-size: clamp(19px, 5.4vw, 23px);
  margin: clamp(15px, 3.5vh, 30px) 0 5px;
}
.login:not(.desktop) form {
  margin: clamp(14px, 2.6vh, 24px) 0;
}
.login:not(.desktop) .van-cell {
  padding: var(--card-pad);
}
.desktop {
  background: linear-gradient(118deg, #0e1c37 0 48%, #eef3fc 48%);
}
.login section {
  width: min(100%, 390px);
  padding: 28px 0;
}
.desktop section {
  padding: 38px 36px;
  background: #fff;
  box-shadow: 0 18px 65px #14274922;
  border-radius: 20px;
}
.login h1 {
  font-size: 24px;
  margin: 36px 0 6px;
}
.login form {
  margin: 26px 0;
}
.login small,
.login a {
  display: block;
  margin-top: 14px;
  font-size: 13px;
}
.login .van-cell-group {
  margin: 0 0 24px;
}
.login .van-cell {
  padding: 16px;
}
</style>
