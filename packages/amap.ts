import { get } from './request'

let loading: Promise<any> | undefined
export function loadMap() {
  if (!loading)
    loading = init().catch((err) => {
      loading = undefined
      throw err
    })
  return loading
}

async function init() {
  const config = await get('auth/map-config')
  if (!config.Enabled) throw new Error('尚未配置高德地图，请联系管理员')
  const w = window as any
  w._AMapSecurityConfig = { serviceHost: location.origin + '/_AMapService' }
  return new Promise((resolve, reject) => {
    const script = document.createElement('script')
    const timer = window.setTimeout(fail, 18000)
    function cleanup() {
      clearTimeout(timer)
      delete w.oriMapReady
      script.remove()
    }
    function fail() {
      cleanup()
      reject(new Error('高德地图加载失败，请检查网络或域名授权'))
    }
    w.oriMapReady = () => {
      cleanup()
      resolve(w.AMap)
    }
    script.async = true
    script.onerror = fail
    script.src =
      'https://webapi.amap.com/maps?' +
      new URLSearchParams({
        v: '2.0',
        key: config.WebKey,
        plugin: 'AMap.PlaceSearch',
        callback: 'oriMapReady',
      })
    document.head.appendChild(script)
  })
}
