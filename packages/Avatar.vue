<script setup lang="ts">
import { ref, watch, onBeforeUnmount, computed } from 'vue'
import { presets } from '../components/ui/presets'
import { useUserStore } from './store'
import { get, post } from './request'
import { Camera } from 'lucide-vue-next'
const props = defineProps<{ small?: boolean }>()
const s = useUserStore(),
  dialog = ref<HTMLDialogElement>(),
  host = ref<HTMLElement>(),
  photo = ref(''),
  error = ref('')
const avatar = computed(() => s.data.Avatar || { Preset: 1 })
watch(
  () => avatar.value.Revision,
  async () => {
    if (!avatar.value.Preset) {
      try {
        photo.value = (await get('auth/avatar')).Photo
      } catch {
        photo.value = ''
      }
    } else photo.value = ''
  },
  { immediate: true },
)
let unmount: (() => void) | undefined
function close() {
  dialog.value?.close()
  unmount?.()
  unmount = undefined
}
onBeforeUnmount(close)
async function open() {
  error.value = ''
  dialog.value?.showModal()
  try {
    const [picker, data] = await Promise.all([
      import('../components/ui/avatar-picker'),
      get('auth/avatar'),
    ])
    if (!dialog.value?.open || !host.value) return
    unmount = picker.renderPicker(host.value, {
      name: s.userInfo.NickName,
      preset: data.Preset,
      photo: data.Photo,
      close,
      save: async (x) => {
        await post('auth/avatar', x)
        await s.refresh()
      },
    })
  } catch {
    error.value = '加载失败，点击关闭后重试'
  }
}
</script>
<template>
  <button
    type="button"
    aria-label="更换头像"
    class="face"
    :class="{ small: props.small }"
    @click="open"
  >
    <img
      :src="presets[avatar.Preset - 1] || photo || presets[0]"
      alt="个人头像"
    /><span v-if="!small"><Camera :size="13" /></span>
  </button>
  <Teleport to="body"
    ><dialog
      ref="dialog"
      class="avatar-dialog"
      aria-label="更换头像"
      @cancel.prevent="close"
      @click.self="close"
    >
      <button
        v-if="error"
        style="background: white; padding: 20px"
        @click="close"
      >
        {{ error }}
      </button>
      <div ref="host" /></dialog
  ></Teleport>
</template>
<style scoped>
.face {
  width: 60px;
  height: 60px;
  position: relative;
  flex-shrink: 0;
}
.face.small {
  width: 34px;
  height: 34px;
  margin-right: -8px;
}
.face img {
  display: block;
  width: 100%;
  height: 100%;
  border-radius: 50%;
  background: #f4f7fc;
}
.face span {
  position: absolute;
  right: -2px;
  bottom: -2px;
  display: grid;
  place-items: center;
  width: 23px;
  height: 23px;
  background: #205fff;
  color: white;
  border: 2px solid white;
  border-radius: 50%;
}
.avatar-dialog {
  padding: 0;
  background: transparent;
  border: none;
  border-radius: 22px;
  max-width: 100%;
  max-height: 92dvh;
}
.avatar-dialog::backdrop {
  background: #091a3659;
  backdrop-filter: blur(4px);
}
body:has(dialog[open]) {
  overflow: hidden;
}
</style>
