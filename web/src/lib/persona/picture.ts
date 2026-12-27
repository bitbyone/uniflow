const side = 512

// square makes a face of a picture the person picked: its middle, nearer
// the top when it is tall, as that is where a head is.
export async function square(file: File): Promise<Blob> {
  const img = await createImageBitmap(file).catch(() => {
    throw new Error(`${file.name} is not a picture this browser can read; try a PNG or a JPEG`)
  })
  const cut = Math.min(img.width, img.height)
  const canvas = document.createElement('canvas')
  canvas.width = canvas.height = side
  const c = canvas.getContext('2d')!
  c.imageSmoothingQuality = 'high'
  c.drawImage(img, (img.width - cut) / 2, (img.height - cut) / 4, cut, cut, 0, 0, side, side)
  img.close()
  return new Promise((done, fail) => canvas.toBlob((b) => (b ? done(b) : fail(new Error('The picture could not be made'))), 'image/png'))
}
