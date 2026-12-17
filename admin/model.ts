import {
  LayoutDashboard,
  Route,
  ClipboardList,
  Bot,
  MapPinned,
  CalendarDays,
  Users,
  TriangleAlert,
  Wallet,
  ScrollText,
} from 'lucide-vue-next'
import { reactive } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { post } from '../packages/request'
import { useUserStore } from '../packages/store'
export const menus = [
  ['overview', '运营总览', LayoutDashboard],
  ['dispatch', '集中调度', Route],
  ['orders', '订单中心', ClipboardList],
  ['devices', '设备与柜体', Bot],
  ['incidents', '异常中心', TriangleAlert],
  ['regions', '区域管理', MapPinned],
  ['schedules', '班次管理', CalendarDays],
  ['staff', '人员管理', Users],
  ['finance', '结算中心', Wallet],
  ['logs', '操作日志', ScrollText],
].map(([name, title, icon]) => ({
  name: String(name),
  meta: { title: String(title), icon },
}))
export const ui = reactive<any>({ id: '', form: '', row: {}, robot: '' })
export const edit = (form: string, row: any = {}) => {
  ui.row = { ...row }
  ui.form = form
}
export const detail = (o: any) => (ui.id = o.ID)
export const warn = (s: string) => ElMessage.error(s)
export async function apply(path: string, x: any = {}, question = '') {
  const s = useUserStore()
  return s.run(async () => {
    if (question)
      await ElMessageBox.confirm(question, '确认操作', {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning',
      })
    const res = await post(path.includes('/') ? path : 'admin/' + path, {
      RegionID: s.current?.ID,
      ...x,
    })
    if (res?.Warning) ElMessage.warning(res.Warning)
    else ElMessage.success('操作成功')
    return res
  }, warn)
}
