// Gambar QR stasiun monitoring: stiker PNG (QR + kode + keterangan), SVG, dan cetak banyak sekaligus.
import QRCode from 'qrcode'

const GREEN = '#062616'
const FONT = "'Plus Jakarta Sans Variable', 'Plus Jakarta Sans', system-ui, sans-serif"

function roundRect(ctx, x, y, w, h, r) {
  ctx.beginPath()
  ctx.moveTo(x + r, y)
  ctx.arcTo(x + w, y, x + w, y + h, r)
  ctx.arcTo(x + w, y + h, x, y + h, r)
  ctx.arcTo(x, y + h, x, y, r)
  ctx.arcTo(x, y, x + w, y, r)
  ctx.closePath()
}

function fit(ctx, text, max) {
  if (ctx.measureText(text).width <= max) return text
  let t = text
  while (t.length > 1 && ctx.measureText(t + '…').width > max) t = t.slice(0, -1)
  return t + '…'
}

/** Membuat stiker: judul, QR, kode stasiun besar, dan keterangan (jenis alat, area, lokasi). */
export async function stickerCanvas({ value, code, lines = [] }) {
  await document.fonts?.ready
  const W = 600, pad = 40, qrSize = W - pad * 2
  const H = 80 + qrSize + 86 + lines.length * 34 + 34
  const c = document.createElement('canvas')
  c.width = W; c.height = H
  const ctx = c.getContext('2d')
  ctx.fillStyle = '#fff'; ctx.fillRect(0, 0, W, H)
  ctx.strokeStyle = '#cfd8d2'; ctx.lineWidth = 3
  roundRect(ctx, 6, 6, W - 12, H - 12, 28); ctx.stroke()

  ctx.fillStyle = GREEN; ctx.textAlign = 'center'; ctx.textBaseline = 'middle'
  ctx.font = `800 26px ${FONT}`
  ctx.fillText('PROPESTINDO · STASIUN MONITORING', W / 2, 52)

  const qr = document.createElement('canvas')
  await QRCode.toCanvas(qr, value, { width: qrSize, margin: 1, errorCorrectionLevel: 'M', color: { dark: GREEN, light: '#ffffff' } })
  ctx.drawImage(qr, pad, 80, qrSize, qrSize)

  let y = 80 + qrSize + 48
  ctx.font = `800 52px ${FONT}`
  ctx.fillText(fit(ctx, code || value, W - pad * 2), W / 2, y)
  y += 52
  ctx.font = `600 24px ${FONT}`; ctx.fillStyle = '#3c5245'
  for (const l of lines) { ctx.fillText(fit(ctx, l, W - pad * 2), W / 2, y); y += 34 }
  return c
}

export const safeName = (s) => String(s || 'qr').replace(/[^\w.-]+/g, '_')

export function download(href, filename) {
  const a = document.createElement('a')
  a.href = href; a.download = filename
  document.body.appendChild(a); a.click(); a.remove()
}

export async function downloadPNG(item) {
  const c = await stickerCanvas(item)
  download(c.toDataURL('image/png'), `QR-${safeName(item.code)}.png`)
}

export async function downloadSVG(item) {
  const svg = await QRCode.toString(item.value, { type: 'svg', margin: 1, errorCorrectionLevel: 'M' })
  const url = URL.createObjectURL(new Blob([svg], { type: 'image/svg+xml' }))
  download(url, `QR-${safeName(item.code)}.svg`)
  setTimeout(() => URL.revokeObjectURL(url), 2000)
}

/** Mencetak stiker (satu atau banyak) lewat iframe tersembunyi, 3 kolom per halaman A4. */
export async function printStickers(items, title = 'Stiker QR') {
  const imgs = []
  for (const it of items) imgs.push((await stickerCanvas(it)).toDataURL('image/png'))
  const f = document.createElement('iframe')
  f.style.cssText = 'position:fixed;right:0;bottom:0;width:0;height:0;border:0'
  document.body.appendChild(f)
  const d = f.contentDocument
  d.open()
  d.write(`<!doctype html><html><head><title>${title.replace(/</g, '')}</title><style>
    @page { size: A4; margin: 10mm }
    body { margin: 0; font-family: sans-serif }
    .grid { display: grid; grid-template-columns: repeat(3, 1fr); gap: 6mm }
    img { width: 100%; break-inside: avoid; page-break-inside: avoid }
  </style></head><body><div class="grid">${imgs.map((s) => `<img src="${s}">`).join('')}</div></body></html>`)
  d.close()
  await new Promise((r) => setTimeout(r, 300))
  f.contentWindow.focus()
  f.contentWindow.print()
  setTimeout(() => f.remove(), 60000)
}
