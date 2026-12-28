import { Link } from 'react-router-dom'
import { BUSINESS_FORM_PATH } from '../../lib/returnTo'
import ServiceIcon from '../home/ServiceIcon'

/** Банер «як у /vezu»; гостя форма сама відправляє на вхід і повертає назад. */
export default function AddBusinessCta() {
  return (
    <section
      aria-labelledby="add-business"
      className="rounded-[20px] bg-[#0e393f] p-5.5 text-white min-[851px]:flex min-[851px]:items-center min-[851px]:gap-4 min-[851px]:px-8.5 min-[851px]:py-7.5"
    >
      <span className="hidden h-14 w-14 shrink-0 items-center justify-center rounded-2xl bg-white/7 text-[#72dfd7] min-[851px]:flex">
        <ServiceIcon name="business" className="h-8 w-8" />
      </span>
      <div className="min-w-0">
        <h2 id="add-business" className="text-[17px] leading-tight text-white min-[961px]:text-[21px]">Ви надаєте послуги?</h2>
        <p className="mt-3 text-[15px] leading-[1.55] text-[#e0f3f2] min-[851px]:mt-1 min-[851px]:text-base">
          Додайте свій бізнес або сервіс у каталог Gaido UA — вас знайдуть українці по всьому світу.
        </p>
      </div>
      <Link
        to={BUSINESS_FORM_PATH}
        className="vezu-btn vezu-btn--light mt-4.5 w-full min-[851px]:ml-auto min-[851px]:mt-0 min-[851px]:w-auto"
      >
        <svg viewBox="0 0 24 24" className="h-5 w-5 shrink-0" fill="none" stroke="currentColor" strokeWidth="2" aria-hidden>
          <path strokeLinecap="round" d="M12 5v14M5 12h14" />
        </svg>
        Додати сервіс
      </Link>
    </section>
  )
}
