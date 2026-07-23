/**
 * Convert any browser-decodable image into a reasonably sized JPEG.
 * Longest side <= maxSide, quality ~0.82. Safe to upload from phones.
 */
export async function prepareImageForUpload(file, { maxSide = 512, quality = 0.82 } = {}) {
  if (!file || !file.type.startsWith('image/')) {
    throw new Error('Please choose an image file (JPEG, PNG, WebP, GIF, etc.)')
  }

  const bitmap = await loadImageBitmap(file)
  try {
    const { width, height } = bitmap
    let tw = width
    let th = height
    if (width >= height && width > maxSide) {
      tw = maxSide
      th = Math.max(1, Math.round((height * maxSide) / width))
    } else if (height > width && height > maxSide) {
      th = maxSide
      tw = Math.max(1, Math.round((width * maxSide) / height))
    }

    const canvas = document.createElement('canvas')
    canvas.width = tw
    canvas.height = th
    const ctx = canvas.getContext('2d', { alpha: false })
    ctx.fillStyle = '#ffffff'
    ctx.fillRect(0, 0, tw, th)
    ctx.drawImage(bitmap, 0, 0, tw, th)

    const blob = await canvasToJpegBlob(canvas, quality)
    const converted = new File([blob], suggestJpegName(file.name), {
      type: 'image/jpeg',
      lastModified: Date.now(),
    })

    return {
      file: converted,
      originalBytes: file.size,
      convertedBytes: converted.size,
      width: tw,
      height: th,
    }
  } finally {
    if (typeof bitmap.close === 'function') bitmap.close()
  }
}

function suggestJpegName(name) {
  const base = (name || 'profile').replace(/\.[^.]+$/, '')
  return `${base || 'profile'}.jpg`
}

async function loadImageBitmap(file) {
  if (typeof createImageBitmap === 'function') {
    try {
      return await createImageBitmap(file)
    } catch {
      // fall through to HTMLImageElement
    }
  }
  const url = URL.createObjectURL(file)
  try {
    const img = await new Promise((resolve, reject) => {
      const el = new Image()
      el.onload = () => resolve(el)
      el.onerror = () => reject(new Error('Could not read that image. Try JPEG or PNG.'))
      el.src = url
    })
    return img
  } finally {
    URL.revokeObjectURL(url)
  }
}

function canvasToJpegBlob(canvas, quality) {
  return new Promise((resolve, reject) => {
    canvas.toBlob(
      (blob) => {
        if (!blob) reject(new Error('Could not convert image to JPEG'))
        else resolve(blob)
      },
      'image/jpeg',
      quality,
    )
  })
}

export function formatBytes(n) {
  if (n < 1024) return `${n} B`
  if (n < 1024 * 1024) return `${(n / 1024).toFixed(1)} KB`
  return `${(n / (1024 * 1024)).toFixed(2)} MB`
}
