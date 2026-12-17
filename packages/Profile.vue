<script setup lang="ts">
import GeoMap from './GeoMap.vue'
import Avatar from './Avatar.vue'
import { ref, computed } from 'vue'
import { useUserStore, address } from './store'
import { role, post } from './request'
import { showConfirmDialog, showFailToast, showSuccessToast } from 'vant'
const s = useUserStore(),
  region = ref(s.region),
  dest = ref(s.userInfo.Address),
  password = ref(''),
  mapOpen = ref(false),
  popup = ref(false)
function selectRegion(id: string) {
  if (role !== 'app') return
  if (region.value !== id) {
    region.value = id
    dest.value = nodes.value[0]?.ID
  }
  mapOpen.value = false
}
const nodes = computed(() =>
  s.data.Nodes.filter((n) => n.RegionID === region.value && n.Kind === 'room'),
)
async function save() {
  const ok = await s.run(
    () =>
      post('auth/address', { RegionID: region.value, Destination: dest.value }),
    showFailToast,
  )
  if (ok) {
    s.region = region.value
    showSuccessToast('地址已保存')
  }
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
  <div class="block card">
    <div class="flex" style="gap: 16px">
      <Avatar />
      <div>
        <h2>{{ s.userInfo.NickName }}</h2>
        <p>
          {{ s.userInfo.Username }} ·
          {{ role === 'app' ? '客户' : '认证快递员' }} · {{ s.current?.Name }}
        </p>
      </div>
    </div>
  </div>
  <van-cell-group v-if="s.data.Regions.some((r) => r.MapPath?.length)" inset>
    <van-cell
      icon="location-o"
      :title="role === 'app' ? '地图选区' : '查看配送区域'"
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
    <div style="padding: 20px 48px 20px 18px; font-weight: 600">
      {{ role === 'app' ? '点击已标注的区域选择常用地址' : s.current?.Name }}
    </div>
    <GeoMap
      v-if="mapOpen"
      style="height: 60vh"
      :regions="s.data.Regions"
      :selected="region"
      @select="selectRegion"
    />
  </van-popup>
  <template v-if="role === 'app'">
    <h3 class="section">常用地址</h3>
    <van-cell-group inset>
      <van-cell title="区域"
        ><select
          v-model="region"
          aria-label="区域"
          @change="dest = nodes[0]?.ID"
        >
          <option v-for="r in s.data.Regions" :key="r.ID" :value="r.ID">
            {{ r.Name }}
          </option>
        </select></van-cell
      >
      <van-cell title="楼栋与房间"
        ><select v-model="dest" aria-label="楼栋与房间">
          <option v-for="n in nodes" :key="n.ID" :value="n.ID">
            {{ address(n) }}
          </option>
        </select></van-cell
      > </van-cell-group
    ><van-button type="primary" block @click="save">保存地址</van-button>
  </template>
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
