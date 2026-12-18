<script setup lang="ts">
import { reactive, ref, computed, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { showConfirmDialog, showFailToast } from 'vant'
import { post } from '../packages/request'
import { clock, money, useUserStore } from '../packages/store'
const s = useUserStore(),
  route = useRoute(),
  router = useRouter()
const parcel = route.path === '/parcel',
  r = computed(() => s.current)
const nodes = computed(() =>
  s.data.Nodes.filter((n) => n.RegionID === s.region),
)
const f = reactive({
  Kind: parcel ? 'parcel' : 'waste',
  Point: nodes.value.find((n) => n.Kind === 'parcel')?.ID || '',
  Size: parcel ? '小' : '其他垃圾',
  Code: '',
  Count: 1,
  Note: '',
  Run: String(route.query.run || ''),
})
const consent = ref(false),
  mode = ref(f.Run ? '预约班次' : '即时呼叫')
watch(
  () => s.region,
  () => {
    f.Point = nodes.value.find((n) => n.Kind === 'parcel')?.ID || ''
    f.Run = ''
  },
)
const dest = computed(() => s.selectedAddress)
const label = computed(() =>
  dest.value
    ? [
        s.area(dest.value.RegionID)?.Name,
        dest.value.Building,
        dest.value.Floor && dest.value.Floor + '层',
        dest.value.Room,
      ]
        .filter(Boolean)
        .join(' · ')
    : '请选择常用地址',
)
const runs = computed(() =>
  s.data.Schedules.filter(
    (v) =>
      v.RegionID === s.region &&
      v.Enabled &&
      v.Status === '开放预约' &&
      v.Start > s.current.Now &&
      v.Used < v.Capacity,
  ),
)
async function submit() {
  const selected = dest.value
  if (!selected) {
    s.addressesOpen = true
    return
  }
  if (!selected.Available)
    return showFailToast('机器人暂未部署该区域，敬请期待')
  if (!selected.Destination)
    return showFailToast('该楼栋暂未开通配送，请更换楼栋')
  if (parcel && !consent.value) return showFailToast('请先同意取件授权')
  if (
    !parcel &&
    mode.value === '预约班次' &&
    !runs.value.find((v) => v.ID === f.Run)
  )
    return showFailToast('请选择可用班次')
  const res = await s.run(async () => {
    await showConfirmDialog({
      title: '确认提交服务订单？',
      message: label.value + ' · ' + f.Count + ' 件',
    })
    return post('customer/orders', {
      ...f,
      RegionID: selected.RegionID,
      AddressID: selected.ID,
      Destination: selected.Destination,
      Run: mode.value === '即时呼叫' ? '' : f.Run,
    })
  }, showFailToast)
  if (res) router.replace('/orders/' + res.ID)
}
</script>
<template>
  <van-form v-if="r" @submit="submit">
    <van-cell-group inset>
      <van-cell
        is-link
        icon="location-o"
        :title="label"
        :label="
          !dest
            ? '添加或选择地址'
            : !dest.Available
              ? '机器人暂未部署该区域，敬请期待'
              : !dest.Destination
                ? '该楼栋暂未开通配送，请更换楼栋'
                : parcel
                  ? '送达地址'
                  : '收运地址'
        "
        @click="s.addressesOpen = true"
      />
    </van-cell-group>
    <van-cell-group inset>
      <template v-if="parcel">
        <van-cell title="服务点"
          ><select v-model="f.Point" aria-label="服务点">
            <option
              v-for="n in nodes.filter((n) => n.Kind === 'parcel')"
              :key="n.ID"
              :value="n.ID"
            >
              {{ n.Name }}
            </option>
          </select></van-cell
        >
        <van-field
          v-model.trim="f.Code"
          required
          label="取件信息"
          maxlength="40"
          placeholder="请输入虚构取件码"
          :rules="[{ required: true, message: '请填写取件信息' }]"
        />
      </template>
      <template v-else>
        <van-cell
          ><van-radio-group v-model="mode" direction="horizontal"
            ><van-radio name="即时呼叫">即时呼叫</van-radio
            ><van-radio name="预约班次">预约班次</van-radio></van-radio-group
          ></van-cell
        >
        <van-cell v-if="mode === '预约班次'" title="选择班次"
          ><select v-model="f.Run" aria-label="选择班次">
            <option value="">请选择</option>
            <option v-for="v in runs" :key="v.ID" :value="v.ID">
              {{ clock(v.Start, true).slice(0, -3) }} · 余
              {{ v.Capacity - v.Used }}
            </option>
          </select></van-cell
        >
      </template>
      <van-cell :title="parcel ? '包裹大小' : '垃圾类型'"
        ><select v-model="f.Size" aria-label="类型">
          <option
            v-for="t in parcel
              ? ['小', '中', '大']
              : ['其他垃圾', '可回收物', '厨余垃圾']"
            :key="t"
          >
            {{ t }}
          </option>
        </select></van-cell
      >
      <van-cell title="数量"
        ><van-stepper v-model="f.Count" :max="8"
      /></van-cell>
      <van-field
        v-model="f.Note"
        label="备注"
        maxlength="100"
        placeholder="选填，请勿填写隐私信息"
      />
    </van-cell-group>
    <van-checkbox v-if="parcel" v-model="consent" class="sub"
      >授权接单快递员使用取件信息</van-checkbox
    >
    <p v-else class="sub">
      请提前打包。即时呼叫按运力排队，暂时无法派车时可取消并改约班次。
    </p>
    <div class="block card">
      <div class="bar">
        <span>服务费 · 仅模拟</span
        ><b>{{ money(parcel ? r.ParcelPrice : r.WastePrice) }}</b>
      </div>
    </div>
    <van-button block type="primary" native-type="submit" :loading="s.busy"
      >确认下单</van-button
    >
  </van-form>
</template>
