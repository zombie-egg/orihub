<script setup lang="ts">
import GeoMap from './GeoMap.vue'
import Avatar from './Avatar.vue'
import { ref } from 'vue'
import { useUserStore } from './store'
import { role, post } from './request'
import { showConfirmDialog, showFailToast, showSuccessToast } from 'vant'
const s = useUserStore(),
  nameOpen = ref(false),
  name = ref(''),
  password = ref(''),
  mapOpen = ref(false),
  popup = ref(false)
function rename() {
  name.value = s.userInfo.NickName
  nameOpen.value = true
}
async function saveName(action: string) {
  if (action !== 'confirm') return true
  if (!name.value.trim()) {
    showFailToast('请填写姓名')
    return false
  }
  const ok = await s.run(
    () => post('auth/nickname', { Name: name.value.trim() }),
    showFailToast,
  )
  if (ok) showSuccessToast('姓名已更新')
  return !!ok
}
async function change() {
  if (
    await s.run(
      () => post('auth/password', { Password: password.value }),
      showFailToast,
    )
  )
    await s.logout()
}
async function logout() {
  if (await showConfirmDialog({ title: '确认退出登录？' }).catch(() => false))
    await s.logout()
}
</script>
<template>
  <h1 class="screen-title">我的</h1>
  <div class="block card">
    <div class="flex" style="gap: 16px">
      <Avatar />
      <div class="grow">
        <button class="flex" aria-label="编辑姓名" @click="rename">
          <h2 style="overflow-wrap: anywhere; text-align: left">
            {{ s.userInfo.NickName }}
          </h2>
          <van-icon name="edit" class="link" size="17" />
        </button>
        <p>
          {{ s.userInfo.Username }} ·
          {{ role === 'app' ? '客户' : '认证快递员' }} · {{ s.current?.Name }}
        </p>
      </div>
    </div>
  </div>
  <van-cell-group inset>
    <van-cell icon="user-o" title="修改姓名" is-link @click="rename" />
    <van-cell
      v-if="role === 'app'"
      icon="location-o"
      title="常用地址"
      :value="s.data.Addresses.length + ' 个地址'"
      is-link
      @click="s.addressesOpen = true"
    />
    <van-cell
      v-else-if="s.current?.MapPath?.length"
      icon="location-o"
      title="查看配送区域"
      is-link
      @click="mapOpen = true"
    />
  </van-cell-group>
  <van-popup
    v-model:show="mapOpen"
    round
    closeable
    position="bottom"
    teleport="body"
  >
    <div style="padding: 20px; font-weight: 600">{{ s.current?.Name }}</div>
    <GeoMap
      v-if="mapOpen"
      style="height: 60vh"
      :regions="s.data.Regions"
      :selected="s.region"
    />
  </van-popup>
  <van-dialog
    v-model:show="nameOpen"
    title="修改姓名"
    show-cancel-button
    confirm-button-text="保存"
    :before-close="saveName"
  >
    <van-field
      v-model="name"
      label="姓名"
      maxlength="24"
      placeholder="请输入姓名"
      show-word-limit
    />
  </van-dialog>
  <div class="actions">
    <van-button block @click="popup = true">修改密码</van-button
    ><van-button block plain type="danger" @click="logout">退出登录</van-button>
  </div>
  <van-dialog
    v-model:show="popup"
    show-cancel-button
    title="修改密码"
    @confirm="change"
    ><van-field
      v-model="password"
      label="新密码"
      type="password"
      placeholder="10–72 字节"
  /></van-dialog>
</template>
