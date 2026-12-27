const side = 512

// Cut is the square of a picture that becomes a face, in its own pixels.
export interface Cut {
  x: number
  y: number
  side: number
}

export async function load(url: string): Promise<HTMLImageElement> {
  const img = new Image()
  img.src = url
  await img.decode().catch(() => {})
  if (!img.naturalWidth || !img.naturalHeight) throw new Error('This browser cannot read the picture; try a PNG or a JPEG')
  return img
}

// first is where a picture is cut before the person moves it: its middle,
// nearer the top when it is tall, as that is where a head is.
export function first(w: number, h: number): Cut {
  const side = Math.min(w, h)
  return { x: (w - side) / 2, y: (h - side) / 4, side }
}

// within keeps a cut inside a picture, and no smaller than smallest.
export function within(c: Cut, w: number, h: number, smallest: number): Cut {
  const side = Math.min(Math.max(c.side, smallest), w, h)
  const clamp = (v: number, most: number) => Math.min(Math.max(v, 0), most)
  return { x: clamp(c.x, w - side), y: clamp(c.y, h - side), side }
}

// zoomed takes a cut to another side, the point at (fx, fy) of it, each
// from 0 to 1, staying where it is.
export const zoomed = (c: Cut, side: number, fx = 0.5, fy = 0.5): Cut => ({ x: c.x + (c.side - side) * fx, y: c.y + (c.side - side) * fy, side })

// draw makes the face: what is kept, not the picture it is cut from.
export function draw(img: HTMLImageElement, c: Cut): Promise<Blob> {
  const canvas = document.createElement('canvas')
  canvas.width = canvas.height = side
  const to = canvas.getContext('2d')!
  to.imageSmoothingQuality = 'high'
  to.drawImage(img, c.x, c.y, c.side, c.side, 0, 0, side, side)
  return new Promise((done, fail) => canvas.toBlob((b) => (b ? done(b) : fail(new Error('The picture could not be made'))), 'image/png'))
}
