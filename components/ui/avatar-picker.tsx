'use client'
// Adapted from the supplied avatar-picker.tsx for Orihub
import { useState, useRef } from 'react'
import { createRoot } from 'react-dom/client'
import { motion, MotionConfig, useReducedMotion } from 'motion/react'
import { Card, CardContent } from '@/components/ui/card'
import { presets } from './presets'
import {
  mainAvatarVariants,
  pickerVariants,
  selectedVariants,
} from './variants'
import './avatar.css'

type Props = {
  name: string
  preset: number
  photo: string
  close: () => void
  save: (data: {
    Preset: number
    Photo: string
    Delete: boolean
  }) => Promise<void>
}
export function AvatarPicker({ name, preset, photo, save, close }: Props) {
  const [selected, setSelected] = useState(preset)
  const [rotationCount, setRotationCount] = useState(0)
  const [stored, setStored] = useState(photo)
  const [draft, setDraft] = useState('')
  const [zoom, setZoom] = useState(1)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const input = useRef<HTMLInputElement>(null)
  const original = useRef<HTMLImageElement | null>(null)
  const reduced = useReducedMotion()
  function choose(n: number) {
    setSelected(n)
    setRotationCount((v) => v + 1080)
    setError('')
  }
  function crop(scale: number) {
    const img = original.current
    if (!img) return
    const canvas = document.createElement('canvas')
    canvas.width = canvas.height = 384
    const ctx = canvas.getContext('2d')!
    ctx.fillStyle = '#fff'
    ctx.fillRect(0, 0, 384, 384)
    const side = Math.min(img.naturalWidth, img.naturalHeight) / scale
    ctx.drawImage(
      img,
      (img.naturalWidth - side) / 2,
      (img.naturalHeight - side) / 2,
      side,
      side,
      0,
      0,
      384,
      384,
    )
    setDraft(canvas.toDataURL('image/jpeg', 0.9))
    setZoom(scale)
  }
  async function pick(file?: File) {
    if (!file) return
    if (
      !['image/jpeg', 'image/png', 'image/webp'].includes(file.type) ||
      file.size > 10 * 1024 * 1024
    ) {
      setError('请选择 10 MB 以内的 JPG、PNG 或 WebP 图片')
      return
    }
    const url = URL.createObjectURL(file)
    try {
      const img = new Image()
      img.src = url
      await img.decode()
      if (img.naturalHeight * img.naturalWidth > 48000000) throw Error()
      original.current = img
      crop(1)
      choose(0)
    } catch {
      setError('无法读取图片，请换一张较小的照片')
    } finally {
      URL.revokeObjectURL(url)
    }
  }
  async function submit() {
    setBusy(true)
    try {
      await save({
        Preset: selected,
        Photo: selected === 0 ? draft : '',
        Delete: !!photo && !stored && selected !== 0,
      })
      close()
    } catch (e: any) {
      setError(e.message || '头像保存失败')
      setBusy(false)
    }
  }
  const images = presets.map((src, i) => ({
    id: i + 1,
    src,
    alt: '默认头像 ' + (i + 1),
  }))
  if (draft || stored)
    images.push({ id: 0, src: draft || stored, alt: '图库头像' })
  return (
    <MotionConfig reducedMotion="user">
      <motion.div initial="initial" animate="animate">
        <Card className="oh-picker tw:w-full tw:mx-auto">
          <CardContent>
            <motion.div
              className="cover"
              initial={{ opacity: 0 }}
              animate={{ opacity: 1 }}
            />
            <button
              type="button"
              className="close"
              aria-label="关闭头像设置"
              onClick={close}
            >
              ×
            </button>
            <div className="inner">
              <motion.div className="main-face" variants={mainAvatarVariants}>
                <motion.img
                  alt="头像预览"
                  src={selected ? presets[selected - 1] : draft || stored}
                  animate={{ rotate: reduced ? 0 : rotationCount }}
                  transition={{ duration: 0.8, ease: [0.4, 0, 0.2, 1] }}
                />
              </motion.div>
              <motion.h2 variants={pickerVariants.item}>{name}</motion.h2>
              <p>选择头像，或使用自己的照片</p>
              <motion.div
                className="choices"
                variants={pickerVariants.container}
              >
                {images.map((avatar) => (
                  <motion.button
                    key={avatar.id}
                    className="choice"
                    variants={pickerVariants.item}
                    type="button"
                    aria-label={avatar.alt}
                    aria-pressed={selected === avatar.id}
                    whileHover={{ y: -2 }}
                    whileTap={{ scale: 0.95 }}
                    onClick={() => choose(avatar.id)}
                  >
                    <img src={avatar.src} alt="" />
                    {selected === avatar.id && (
                      <motion.span
                        className="ring"
                        variants={selectedVariants}
                        layoutId="selectedIndicator"
                      />
                    )}
                  </motion.button>
                ))}
              </motion.div>
              {draft && selected === 0 && (
                <p>
                  缩放{' '}
                  <input
                    aria-label="照片缩放"
                    className="slider"
                    type="range"
                    min="1"
                    max="3"
                    step=".05"
                    value={zoom}
                    onChange={(e) => crop(Number(e.target.value))}
                  />
                </p>
              )}
              {error && (
                <p role="alert" className="err">
                  {error}
                </p>
              )}
              <input
                type="file"
                hidden
                ref={input}
                accept="image/jpeg,image/png,image/webp"
                onChange={(e) => {
                  void pick(e.target.files?.[0])
                  e.target.value = ''
                }}
              />
              <button
                type="button"
                className="pick"
                onClick={() => input.current?.click()}
              >
                从图库选择
              </button>
              <button
                type="button"
                className="save"
                disabled={busy}
                onClick={submit}
              >
                {busy ? '保存中…' : '保存头像'}
              </button>
              {(stored || draft) && (
                <button
                  type="button"
                  className="erase"
                  onClick={() => {
                    setDraft('')
                    setStored('')
                    original.current = null
                    choose(selected || 1)
                  }}
                >
                  移除图库头像
                </button>
              )}
            </div>
          </CardContent>
        </Card>
      </motion.div>
    </MotionConfig>
  )
}
export function renderPicker(el: HTMLElement, props: Props) {
  const root = createRoot(el)
  root.render(<AvatarPicker {...props} />)
  return () => root.unmount()
}
