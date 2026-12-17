<script setup lang="ts">
// Login forms adapted from Gin-Vue-Admin and vue3-vant-mobile
import { ref, reactive } from 'vue'
import { role } from '../packages/request'
import { useUserStore } from '../packages/store'
import Brand from '../packages/Brand.vue'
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
      <el-form :model="postData" size="large" @submit.prevent="login">
        <el-form-item prop="Username"
          ><el-input v-model="postData.Username" placeholder="请输入用户名"
        /></el-form-item>
        <el-form-item prop="Password"
          ><el-input
            v-model="postData.Password"
            type="password"
            show-password
            placeholder="请输入密码"
        /></el-form-item>
        <el-button
          style="width: 100%"
          type="primary"
          native-type="submit"
          :loading="loading"
          >登录</el-button
        ></el-form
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
  min-height: 100dvh;
  display: grid;
  place-items: center;
  background: linear-gradient(162deg, #e3ecff, transparent 50%), #f6f8fc;
  padding: 24px;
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
