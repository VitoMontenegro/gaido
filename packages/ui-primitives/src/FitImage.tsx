import { useCallback, useState, type ImgHTMLAttributes } from 'react'
import { cn } from './cn'

type Props = Omit<ImgHTMLAttributes<HTMLImageElement>, 'src'> & { src: string }

/**
 * Фото для горизонтальної рамки. Горизонтальне заповнює рамку, вертикальне видно
 * повністю, а порожні боки закриває розмита копія цього ж фото.
 * Батьківський елемент має бути relative + overflow-hidden і мати власний розмір.
 */
export default function FitImage({ src, alt = '', className, onLoad, ...rest }: Props) {
  const [portraitSrc, setPortraitSrc] = useState('')
  const portrait = portraitSrc === src

  const measure = useCallback(
    (img: HTMLImageElement | null) => {
      if (!img?.complete || !img.naturalWidth) return
      setPortraitSrc(img.naturalWidth < img.naturalHeight * 0.95 ? src : '')
    },
    [src],
  )

  return (
    <>
      {portrait && (
        <img src={src} alt="" aria-hidden className="absolute inset-0 h-full w-full scale-110 object-cover opacity-70 blur-xl" />
      )}
      <img
        {...rest}
        // Фото з кешу або SSR може завантажитися до гідрації, тоді onLoad не спрацює.
        ref={measure}
        src={src}
        alt={alt}
        className={cn('absolute inset-0 h-full w-full', className, portrait ? 'object-contain' : 'object-cover')}
        onLoad={(e) => {
          measure(e.currentTarget)
          onLoad?.(e)
        }}
      />
    </>
  )
}
