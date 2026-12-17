// Orihub adaptation of vue3-vant-mobile stores/modules/user
import { defineStore } from 'pinia'
import { computed, ref } from 'vue'
import { base, key, get, post, role } from './request'
export const kinds: any = { food: '外卖', parcel: '快递', waste: '垃圾' }
export const codes: any = {
  ...kinds,
  room: '房间',
  safe: '安全点',
  charge: '充电点',
  hub: '枢纽',
}
export const money = (n: number) => '¥' + (n / 100).toFixed(2)
export const clock = (n: number, date = false) =>
  n
    ? new Date(n * 1000).toLocaleString('zh-CN', {
        timeZone: 'Asia/Shanghai',
        hour12: false,
        month: date ? '2-digit' : undefined,
        day: date ? '2-digit' : undefined,
        hour: '2-digit',
        minute: '2-digit',
        second: '2-digit',
      })
    : '待定'
export const address = (n: any) =>
  n
    ? [n.Building, n.Floor && n.Building ? n.Floor + '层' : '', n.Name]
        .filter(Boolean)
        .join(' ')
    : '—'
export function deliveryPosition(o: any) {
  if (o.Phase === '楼内配送') return '楼内配送中'
  if (!o.Run && ['到达待取', '等待投放'].includes(o.Status)) return o.Address
  return o.Node ? address(o.Node) : o.Address
}
export const finished = (o: any) =>
  ['已完成', '已退回', '已取消'].includes(o.Status)
export const tone = (s: string) =>
  s === '已取消'
    ? 'cancelled'
    : /完成|结算$|正常|空闲|关闭|已收集/.test(s) && !s.startsWith('待')
      ? 'green'
      : /退回|异常|故障|暂停|取消|延误/.test(s)
        ? 'red'
        : /待|预约|停靠|充电/.test(s)
          ? 'orange'
          : 'blue'
export const useUserStore = defineStore('user', () => {
  const data = ref<any>(null),
    region = ref(''),
    time = ref(''),
    live = ref(false),
    error = ref(''),
    busy = ref(false)
  const addressesOpen = ref(false)
  const selectedAddress = computed(() =>
    data.value?.Addresses?.find((a) => a.Selected),
  )
  const userInfo = computed(() => data.value?.User)
  const current = computed(
    () =>
      data.value?.Regions.find((v) => v.ID === region.value) ||
      data.value?.Regions[0],
  )
  const all = computed<any[]>(
    () => data.value?.Orders.map((v) => ({ ...v.Order, ...v })) || [],
  )
  const node = (id: string) => data.value.Nodes.find((n) => n.ID === id)
  const area = (id: string) => data.value.Regions.find((r) => r.ID === id)
  let active = true
  function setInfo(d: any) {
    data.value = d
    time.value = clock(Date.now() / 1000)
    error.value = ''
    if (role === 'app') region.value = d.User.RegionID
    if (!region.value && (role !== 'admin' || d.User.AuthorityId !== 1))
      region.value =
        d.Regions.find((r) => r.ID === d.User.RegionID)?.ID ||
        d.Regions[0]?.ID ||
        ''
  }
  async function info() {
    setInfo(await get(base + '/snapshot'))
  }
  async function refresh() {
    if (!localStorage.getItem(key) || !active) return
    try {
      await info()
    } catch (e: any) {
      error.value = e.message
    }
  }
  async function listen() {
    while (active && localStorage.getItem(key)) {
      try {
        await refresh()
        const res = await fetch('/api/realtime/stream', {
          headers: { 'x-token': localStorage.getItem(key) || '' },
        })
        if (!res.ok) throw Error()
        const reader = res
          .body!.pipeThrough(new TextDecoderStream())
          .getReader()
        let s = ''
        while (active) {
          const { done, value } = await reader.read()
          if (done) break
          s += value
          let i
          while ((i = s.indexOf('\n\n')) >= 0) {
            const line = s
              .substring(0, i)
              .split('\n')
              .find((l) => l.startsWith('data:'))
            if (line) {
              setInfo(JSON.parse(line.slice(5)))
              live.value = true
            }
            s = s.slice(i + 2)
          }
        }
      } catch {
        live.value = false
      }
      live.value = false
      await new Promise((resolve) => setTimeout(resolve, 3500))
    }
  }
  const login = async (form: any) => {
    const result = await post('auth/login', { ...form, Kind: role })
    localStorage.setItem(key, result.Token)
    await info()
    void listen()
  }
  const logout = async () => {
    active = false
    try {
      await post('auth/logout')
    } finally {
      localStorage.removeItem(key)
      location.replace(import.meta.env.BASE_URL)
    }
  }
  async function run(fn: () => Promise<any>, notice: (s: string) => void) {
    if (busy.value) return
    busy.value = true
    try {
      const result = await fn()
      await refresh()
      return result ?? true
    } catch (e: any) {
      if (e?.message) notice(e.message)
      return false
    } finally {
      busy.value = false
    }
  }
  if (localStorage.getItem(key)) void listen()
  return {
    data,
    region,
    time,
    live,
    error,
    busy,
    userInfo,
    addressesOpen,
    selectedAddress,
    all,
    node,
    area,
    current,
    login,
    logout,
    refresh,
    run,
  }
})
