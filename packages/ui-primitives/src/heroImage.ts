import { staticAssetUrl } from '@gaido/site-urls/staticAsset'

/** Кадр банера для однієї ширини екрана. Ті самі дані йдуть у <picture> і в preload серверного HTML. */
export type HeroSource = { media: string; sizes: string; avif: string; webp: string }

/** srcset для файлів /images/home/<name>-<ширина>.<ext>. */
export function heroSrcSet(name: string, ext: 'avif' | 'webp', widths: readonly number[]) {
  return widths.map((w) => `${staticAssetUrl(`/images/home/${name}-${w}.${ext}`)} ${w}w`).join(', ')
}
