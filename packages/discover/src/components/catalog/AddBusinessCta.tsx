import { Link } from 'react-router-dom'
import { cn } from '@gaido/ui-primitives/cn'

export default function AddBusinessCta() {
  return (
    <section className="flex flex-col items-start gap-5 rounded-[28px] bg-ink p-6 md:flex-row md:items-center md:justify-between md:p-9">
      <div>
        <h2 className="section-title-sm text-white">Тут можете бути ви</h2>
        <p className="mt-2 max-w-xl text-base text-white/80">
          Розкажіть про свою справу українцям, які живуть поруч: додайте опис, фото й контакти.
        </p>
      </div>
      <Link
        to="/account/provider"
        className={cn(
          'btn-secondary min-h-12 px-5 max-sm:w-full',
          'focus-visible:outline-solid focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-white',
        )}
      >
        Додати себе в каталог
      </Link>
    </section>
  )
}
