import { callGo } from '../bridge/wails'

export async function downloadBarChart(opts: {
  title: string
  bars: { label: string; count: number }[]
  filename: string
  color?: string
  dark?: boolean
}): Promise<string> {
  const rowH = 28
  const width = 960
  const height = Math.max(160, opts.bars.length * rowH + 72)
  const canvas = document.createElement('canvas')
  const scale = 2
  canvas.width = width * scale
  canvas.height = height * scale
  const ctx = canvas.getContext('2d')
  if (!ctx) return ''
  ctx.scale(scale, scale)
  const bg = opts.dark ? '#1f2937' : '#ffffff'
  const ink = opts.dark ? '#e5e7eb' : '#1f2937'
  ctx.fillStyle = bg
  ctx.fillRect(0, 0, width, height)
  ctx.fillStyle = ink
  ctx.font = '600 16px sans-serif'
  ctx.textAlign = 'center'
  ctx.fillText(opts.title, width / 2, 28)
  const max = Math.max(1, ...opts.bars.map((bar) => bar.count))
  const labelW = 160
  const barLeft = labelW + 16
  const barMax = width - barLeft - 72
  ctx.font = '13px sans-serif'
  opts.bars.forEach((bar, i) => {
    const y = 52 + i * rowH
    ctx.fillStyle = ink
    ctx.textAlign = 'right'
    ctx.fillText(bar.label, labelW, y + 16)
    const w = Math.max(2, (bar.count / max) * barMax)
    ctx.fillStyle = opts.color || '#10b981'
    ctx.beginPath()
    if (typeof ctx.roundRect === 'function') ctx.roundRect(barLeft, y + 4, w, 16, [0, 4, 4, 0])
    else ctx.rect(barLeft, y + 4, w, 16)
    ctx.fill()
    ctx.fillStyle = ink
    ctx.textAlign = 'left'
    ctx.fillText(String(bar.count), barLeft + w + 8, y + 16)
  })
  const name = opts.filename.endsWith('.png') ? opts.filename : `${opts.filename}.png`
  return (await callGo<string>('SavePNG', name, canvas.toDataURL('image/png'))) || ''
}
