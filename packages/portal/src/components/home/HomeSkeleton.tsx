/** Рядок-заглушка займає ту саму висоту, що й текст на його місці. */
const LINE = 'my-[0.2em] h-[1.05em] animate-pulse rounded bg-white/10'

/** Заглушка головної: повторює висоту банера й плиток, щоб готова сторінка стала на те саме місце. */
export default function HomeSkeleton() {
  return (
    <div role="status" aria-label="Завантаження">
      <div className="portal-hero portal-hero--first portal-hero--overlapped">
        <div className="portal-hero__media" />
        <div className="container-site">
          <div className="portal-hero__copy">
            <div className="flow-root text-sm lg:text-[17px]"><div className={`${LINE} w-52`} /></div>
            <div className="portal-hero__title">
              <div className="flow-root"><div className="my-[0.06em] h-[1em] w-4/5 animate-pulse rounded bg-white/10" /></div>
              <div className="flow-root"><div className="my-[0.06em] h-[1em] w-4/5 animate-pulse rounded bg-white/10" /></div>
            </div>
            <div className="mt-3 text-base lg:text-[17px]">
              {[0, 1, 2].map((i) => (
                <div key={i} className="flow-root"><div className={LINE} /></div>
              ))}
            </div>
          </div>
        </div>
      </div>
      <div className="flow-root bg-mint pb-6 lg:pb-10">
        <div className="home-tiles--overlap mx-auto grid w-full max-w-365 grid-cols-3 gap-1.5 px-2.5 min-[375px]:gap-2 sm:gap-4 sm:px-5 md:px-7.5">
          {[0, 1, 2].map((i) => (
            <div key={i} className="card-flat overflow-hidden">
              <div className="aspect-308/172 animate-pulse bg-sand-100" />
              <div className="h-24.5 md:h-47 lg:h-40" />
            </div>
          ))}
          {[3, 4, 5].map((i) => (
            <div key={i} className="card-flat h-30 sm:h-24" />
          ))}
        </div>
      </div>
      <div className="min-h-screen bg-surface" />
    </div>
  )
}
