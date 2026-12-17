<script setup lang="ts">
import { computed, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  Bell,
  ChevronDown,
  MapPin,
  PanelLeft,
  LogOut,
  Radio,
  KeyRound,
  UserPen,
  Plus,
} from 'lucide-vue-next'
import Avatar from '../packages/Avatar.vue'
import Brand from '../packages/Brand.vue'
import Login from './Login.vue'
import { useUserStore } from '../packages/store'
import { menus, ui, edit } from './model'
import MenuItem from './src/menuItem.vue'
import BottomInfo from './src/bottomInfo/bottomInfo.vue'
import MapEditor from './MapEditor.vue'
import Forms from './Forms.vue'
import Details from './Details.vue'
const s = useUserStore(),
  route = useRoute(),
  router = useRouter(),
  mini = ref(false)
const alerts = computed(
  () =>
    s.data?.Incidents.filter(
      (i) => i.Status !== '已关闭' && (!s.region || i.RegionID === s.region),
    ).length,
)
</script>
<template>
  <template v-if="s.data">
    <div class="shell" :class="{ mini }">
      <aside>
        <div class="sidebar-logo">
          <Brand class="brand-inverse" :class="{ 'brand-compact': mini }" />
        </div>
        <el-menu
          :default-active="String(route.name)"
          :collapse="mini"
          :collapse-transition="false"
          @select="(n) => router.push('/' + n)"
        >
          <template v-for="(m, i) in menus" :key="m.name"
            ><div v-if="!mini && [0, 5, 8].includes(i)" class="group">
              {{ i === 0 ? '运营工作台' : i === 5 ? '服务配置' : '财务与审计' }}
            </div>
            <MenuItem :router-info="m"
          /></template>
        </el-menu>
        <div class="env"><Radio :size="18" /><span>模拟环境</span></div>
      </aside>
      <div class="body">
        <header class="bar">
          <div class="flex">
            <button aria-label="收起侧栏" @click="mini = !mini">
              <PanelLeft :size="19" /></button
            ><span class="divider"></span><span>智慧校园机器人调度平台</span>
          </div>
          <div class="flex tools">
            <el-select
              v-model="s.region"
              placeholder="全部区域"
              :empty-values="[null, undefined]"
              style="width: 150px"
              @change="
                () => {
                  ui.id = ''
                  ui.robot = ''
                }
              "
              ><template #prefix><MapPin :size="16" /></template
              ><el-option
                v-if="s.userInfo.AuthorityId === 1"
                value=""
                label="全部区域" /><el-option
                v-for="r in s.data.Regions"
                :key="r.ID"
                :label="r.Name"
                :value="r.ID"
            /></el-select>
            <button
              class="bell"
              aria-label="查看异常"
              @click="router.push('/incidents')"
            >
              <Bell :size="19" /><i v-if="alerts" />
            </button>
            <span class="divider"></span>
            <Avatar small /><el-dropdown
              ><button class="flex account">
                {{ s.userInfo.NickName }}<ChevronDown :size="14" />
              </button>
              <template #dropdown
                ><el-dropdown-menu
                  ><el-dropdown-item
                    @click="edit('nickname', { Name: s.userInfo.NickName })"
                    ><UserPen :size="15" />修改姓名</el-dropdown-item
                  >
                  <el-dropdown-item @click="edit('password')"
                    ><KeyRound :size="15" /> 修改密码</el-dropdown-item
                  ><el-dropdown-item @click="s.logout"
                    ><LogOut :size="15" /> 退出登录</el-dropdown-item
                  ></el-dropdown-menu
                ></template
              ></el-dropdown
            >
          </div>
        </header>
        <main>
          <div class="bar title">
            <div class="flex">
              <h1>{{ route.meta.title }}</h1>
              <span class="live"
                ><i
                  class="dot"
                  :style="{ color: s.live ? '#0eba87' : '#f39935' }"
                />{{ s.live ? '实时更新' : '轮询同步' }} {{ s.time }}</span
              >
            </div>
            <el-button
              v-if="
                ['overview', 'orders', 'dispatch'].includes(String(route.name))
              "
              type="primary"
              @click="edit('food')"
              ><Plus :size="16" /> 模拟外卖订单</el-button
            >
          </div>
          <el-alert v-if="s.error" type="error" :title="s.error" />
          <router-view :key="String(route.name) + s.region" />
        </main>
        <footer><BottomInfo /></footer>
      </div>
    </div>
    <MapEditor
      v-if="ui.mapRegion"
      :region="ui.mapRegion"
      @close="ui.mapRegion = null"
    />
    <Details v-if="ui.id" :key="ui.id" /><Forms
      v-if="ui.form"
      :key="ui.form"
    /> </template
  ><template v-else
    ><Login />
    <footer style="position: fixed; bottom: 12px; width: 100%">
      <BottomInfo /></footer
  ></template>
</template>
