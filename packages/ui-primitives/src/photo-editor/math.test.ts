import { describe, expect, it } from 'vitest'
import {
  DEFAULT_COLOR_ADJUSTMENTS,
  EMPTY_DRAW_STATE,
  FULL_CROP_RECT,
  MIN_CROP_SIZE,
  buildCanvasFilter,
  cropViewportToFull,
  fitCropToAspect,
  flipDrawLayerX,
  flipPointX,
  flipRectX,
  fullToCropViewport,
  getOrientedDimensions,
  getWarmthOverlay,
  hasAnyChanges,
  resizeCropRect,
  rotateAngleCCW,
  rotateDrawLayerCCW,
  rotatePointCCW,
  rotateRectCCW,
} from './math'
import type { EditorState, NormalizedRect } from './types'

function expectClose(actual: number, expected: number, eps = 1e-4) {
  expect(Math.abs(actual - expected)).toBeLessThanOrEqual(eps)
}

describe('photo-editor math', () => {
  it('computes oriented dimensions for all rotations', () => {
    expect(getOrientedDimensions(1600, 900, 0)).toEqual({ width: 1600, height: 900 })
    expect(getOrientedDimensions(1600, 900, 90)).toEqual({ width: 900, height: 1600 })
    expect(getOrientedDimensions(1600, 900, 180)).toEqual({ width: 1600, height: 900 })
    expect(getOrientedDimensions(1600, 900, 270)).toEqual({ width: 900, height: 1600 })
    expect(rotateAngleCCW(0)).toBe(270)
    expect(rotateAngleCCW(270)).toBe(180)
    expect(rotateAngleCCW(180)).toBe(90)
    expect(rotateAngleCCW(90)).toBe(0)
  })

  it('rotates points and rects 4x CCW back to identity', () => {
    const start = { x: 0.2, y: 0.35 }
    let p = start
    for (let i = 0; i < 4; i += 1) p = rotatePointCCW(p)
    expectClose(p.x, start.x)
    expectClose(p.y, start.y)

    const rect: NormalizedRect = { x: 0.1, y: 0.2, w: 0.3, h: 0.4 }
    let r = rect
    for (let i = 0; i < 4; i += 1) r = rotateRectCCW(r)
    expectClose(r.x, rect.x)
    expectClose(r.y, rect.y)
    expectClose(r.w, rect.w)
    expectClose(r.h, rect.h)
  })

  it('flips points and rects horizontally twice back to identity', () => {
    const p = { x: 0.23, y: 0.77 }
    const fp = flipPointX(flipPointX(p))
    expectClose(fp.x, p.x)
    expectClose(fp.y, p.y)

    const r: NormalizedRect = { x: 0.15, y: 0.25, w: 0.4, h: 0.5 }
    const flipped = flipRectX(flipRectX(r))
    expectClose(flipped.x, r.x)
    expectClose(flipped.y, r.y)
    expectClose(flipped.w, r.w)
    expectClose(flipped.h, r.h)
  })

  it('transforms draw layers cleanly on CCW rotation and flipX', () => {
    const layer = {
      strokes: [{ id: 's1', tool: 'pen' as const, color: '#fff', size: 0.01, points: [{ x: 0.2, y: 0.3 }] }],
      stickers: [{ id: 'st1', emoji: '🔥', x: 0.25, y: 0.4, scale: 1, rotation: 0.3 }],
      texts: [{ id: 't1', text: 'Привіт', x: 0.6, y: 0.7, color: '#fff', bgStyle: 'filled' as const, fontSize: 0.06, scale: 1, rotation: 0.5 }],
    }

    const rotated = rotateDrawLayerCCW(layer)
    expectClose(rotated.strokes[0].points[0].x, 0.3)
    expectClose(rotated.strokes[0].points[0].y, 0.8)
    expectClose(rotated.stickers[0].rotation, 0.3 - Math.PI / 2)
    expectClose(rotated.texts[0].rotation, 0.5 - Math.PI / 2)

    const flipped = flipDrawLayerX(layer)
    expectClose(flipped.strokes[0].points[0].x, 0.8)
    expectClose(flipped.strokes[0].points[0].y, 0.3)
    expectClose(flipped.stickers[0].rotation, -0.3)
    expectClose(flipped.texts[0].rotation, -0.5)
  })

  it('maps crop viewport coordinates to full image and back', () => {
    const crop: NormalizedRect = { x: 0.2, y: 0.1, w: 0.5, h: 0.6 }
    const viewportPoint = { x: 0.4, y: 0.75 }
    const full = cropViewportToFull(viewportPoint, crop)
    expectClose(full.x, 0.4)
    expectClose(full.y, 0.55)
    const back = fullToCropViewport(full, crop)
    expectClose(back.x, viewportPoint.x)
    expectClose(back.y, viewportPoint.y)
  })

  it('fits crop rect accurately to target aspect ratios', () => {
    const sqOnLandscape = fitCropToAspect(FULL_CROP_RECT, 1, 1600, 800)
    expectClose(sqOnLandscape.w, 0.5)
    expectClose(sqOnLandscape.h, 1)
    expectClose(sqOnLandscape.x, 0.25)
    expectClose(sqOnLandscape.y, 0)

    const wideOnPortrait = fitCropToAspect(FULL_CROP_RECT, 16 / 9, 900, 1600)
    expectClose(wideOnPortrait.w, 1)
    expectClose((wideOnPortrait.w * 900) / (wideOnPortrait.h * 1600), 16 / 9)

    const twoThree = fitCropToAspect(FULL_CROP_RECT, 2 / 3, 1200, 1200)
    expectClose((twoThree.w * 1200) / (twoThree.h * 1200), 2 / 3)
  })

  it('resizes and moves crop rect with clamping and minimum size', () => {
    const start: NormalizedRect = { x: 0.2, y: 0.2, w: 0.5, h: 0.5 }
    const moved = resizeCropRect(start, 'move', 0.9, -0.5, null, 1000, 1000)
    expectClose(moved.x, 0.5)
    expectClose(moved.y, 0)

    const shrunk = resizeCropRect(start, 'se', -0.9, -0.9, null, 1000, 1000)
    expect(shrunk.w).toBeGreaterThanOrEqual(MIN_CROP_SIZE)
    expect(shrunk.h).toBeGreaterThanOrEqual(MIN_CROP_SIZE)

    const aspectResized = resizeCropRect(
      { x: 0.25, y: 0.25, w: 0.5, h: 0.5 },
      'nw',
      0.1,
      0.1,
      1,
      1000,
      1000,
    )
    expectClose(aspectResized.w, aspectResized.h)
    expect(aspectResized.x).toBeGreaterThanOrEqual(0)
    expect(aspectResized.y).toBeGreaterThanOrEqual(0)
  })

  it('handles side handles in locked aspect mode', () => {
    const start: NormalizedRect = { x: 0.2, y: 0.2, w: 0.6, h: 0.6 }
    const res = resizeCropRect(start, 'e', -0.2, 0, 1, 1000, 1000)
    expectClose(res.w, res.h)
    expectClose(res.x, 0.2)
    expect(res.y).toBeGreaterThanOrEqual(0)
    expect(res.y + res.h).toBeLessThanOrEqual(1)

    const resTop = resizeCropRect(start, 'n', 0, 0.2, 1, 1000, 1000)
    expectClose(resTop.w, resTop.h)
    expectClose(resTop.y + resTop.h, 0.8)
  })

  it('builds CSS/Canvas filter and warmth overlay strings', () => {
    expect(buildCanvasFilter(DEFAULT_COLOR_ADJUSTMENTS)).toBe('none')
    const enhanced = buildCanvasFilter({
      autoEnhance: true,
      brightness: 10,
      contrast: 20,
      saturation: -10,
      warmth: 0,
    })
    expect(enhanced).toContain('brightness(')
    expect(enhanced).toContain('contrast(')
    expect(enhanced).toContain('saturate(')

    expect(getWarmthOverlay(0)).toBeNull()
    expect(getWarmthOverlay(50)?.color).toBe('#ff9e3d')
    expect(getWarmthOverlay(-50)?.color).toBe('#3d8cff')
  })

  it('detects whether editor state has any changes', () => {
    const base: EditorState = {
      rotation: 0,
      flipX: false,
      crop: FULL_CROP_RECT,
      aspectId: 'original',
      colors: DEFAULT_COLOR_ADJUSTMENTS,
      draw: EMPTY_DRAW_STATE,
    }
    expect(hasAnyChanges(base)).toBe(false)
    expect(hasAnyChanges({ ...base, flipX: true })).toBe(true)
    expect(hasAnyChanges({ ...base, rotation: 270 })).toBe(true)
    expect(hasAnyChanges({ ...base, colors: { ...DEFAULT_COLOR_ADJUSTMENTS, warmth: 5 } })).toBe(true)
    expect(
      hasAnyChanges({
        ...base,
        draw: {
          ...EMPTY_DRAW_STATE,
          stickers: [{ id: '1', emoji: '😀', x: 0.5, y: 0.5, scale: 1, rotation: 0 }],
        },
      }),
    ).toBe(true)
  })
})
