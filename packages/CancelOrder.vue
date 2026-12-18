<script setup lang="ts">
import { computed, ref } from 'vue'
import { showFailToast, showSuccessToast } from 'vant'
import { useUserStore } from './store'
import { post } from './request'

const props = defineProps<{ order: any }>()
const s = useUserStore()
const open = ref(false)
const selected = ref('')
const custom = ref('')
const error = ref('')
const reasons = computed(() => [
  ...(props.order.Kind === 'waste'
    ? ['机器人超时未到', '已自行处理']
    : ['等待时间太长', '已自行取件']),
  '时间有变',
  '地址填错了',
  '重复下单',
  '其他',
])
function start() {
  selected.value = custom.value = error.value = ''
  open.value = true
}
async function confirm(action: string) {
  if (action !== 'confirm') return true
  const reason =
    selected.value === '其他' ? custom.value.trim() : selected.value
  if (!reason || reason === '其他') {
    error.value = selected.value ? '请填写具体取消原因' : '请选择取消原因'
    return false
  }
  const result = await s.run(
    () =>
      post('customer/orders/' + props.order.ID + '/cancel', {
        CancelReason: reason,
      }),
    showFailToast,
  )
  if (!result) {
    await s.refresh()
    return false
  }
  showSuccessToast('订单已取消')
  return true
}
</script>

<template>
  <button type="button" class="cancel-trigger" @click="start">取消订单</button>
  <van-dialog
    v-model:show="open"
    class="cancel-dialog"
    title="确认取消订单？"
    show-cancel-button
    cancel-button-text="暂不取消"
    confirm-button-text="确认取消"
    confirm-button-color="#c43c36"
    :before-close="confirm"
  >
    <div class="cancel-body">
      <p>取消后无法恢复，请选择取消原因。</p>
      <van-radio-group v-model="selected" class="reasons" @change="error = ''">
        <van-radio
          v-for="reason in reasons"
          :key="reason"
          :name="reason"
          :aria-label="reason"
          icon-size="16px"
        >
          {{ reason }}
        </van-radio>
      </van-radio-group>
      <van-field
        v-if="selected === '其他'"
        v-model="custom"
        type="textarea"
        placeholder="请填写具体原因，请勿包含隐私信息"
        maxlength="120"
        rows="2"
        show-word-limit
        @update:model-value="error = ''"
      />
      <p v-if="error" role="alert" class="warn">{{ error }}</p>
    </div>
  </van-dialog>
</template>

<style scoped>
.cancel-trigger {
  color: var(--dim);
  min-height: 44px;
}
.cancel-body {
  padding: 10px 18px 16px;
  font-size: 14px;
  color: var(--dim);
  max-height: min(60dvh, calc(100dvh - 130px));
  overflow-y: auto;
}
.reasons {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  margin-top: 10px;
  gap: 8px;
}
.reasons .van-radio {
  padding: 6px;
  min-height: 44px;
  border: 1px solid var(--line);
  border-radius: 10px;
  font-size: 13px;
}
.reasons .van-radio[aria-checked='true'] {
  background: var(--accent-fill);
  border-color: var(--blue);
}
.reasons :deep(.van-radio__label) {
  margin-left: 5px;
}
.cancel-body .van-field {
  margin-top: 10px;
  border-radius: 10px;
  background: var(--page);
  padding: 10px;
}
.warn {
  margin-top: 8px;
}
</style>
