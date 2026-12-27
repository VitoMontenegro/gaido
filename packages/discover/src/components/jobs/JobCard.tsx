import { Link } from 'react-router-dom'
import { CheckBadgeIcon, MapPinIcon } from '@heroicons/react/24/solid'
import type { Job } from '@gaido/api-client/api/types/jobs'
import { cn } from '@gaido/ui-primitives/cn'
import { jobDate, jobPath, jobPlace } from '../../lib/jobs'
import { FOCUS_RING } from '../catalog/focusRing'

type Props = {
  job: Job
  /** На сторінці бізнесу назву компанії не повторюємо. */
  showCompany?: boolean
  heading?: 'h2' | 'h3'
}

export default function JobCard({ job, showCompany = true, heading: Heading = 'h3' }: Props) {
  return (
    <article className="flex h-full flex-col gap-2 rounded-[28px] border border-divider bg-surface p-5 shadow-[0_2px_10px_rgba(0,0,0,0.04)] transition hover:-translate-y-0.5 hover:shadow-[0_12px_32px_rgba(0,0,0,0.08)]">
      {job.category && <p className="text-sm text-muted">{job.category.name}</p>}
      <Heading className="text-base leading-snug wrap-anywhere">
        <Link to={jobPath(job)} className={cn('rounded text-ink no-underline transition hover:text-muted', FOCUS_RING)}>
          {job.title}
        </Link>
      </Heading>
      {showCompany && (
        <p className="flex items-center gap-1 text-sm text-ink">
          <span className="min-w-0 wrap-anywhere">{job.company}</span>
          {job.business.is_verified && (
            <>
              <CheckBadgeIcon className="h-4 w-4 shrink-0 text-teal" aria-hidden />
              <span className="sr-only">Перевірено</span>
            </>
          )}
        </p>
      )}
      <p className="flex items-center gap-1 text-sm text-ink">
        <MapPinIcon className="h-4 w-4 shrink-0 text-teal" aria-hidden />
        {jobPlace(job)}
      </p>
      {job.salary_text && <p className="text-sm font-medium text-ink wrap-anywhere">{job.salary_text}</p>}
      <p className="line-clamp-2 text-sm text-muted wrap-anywhere">{job.description}</p>
      <p className="mt-auto pt-2 text-sm text-muted">Опубліковано {jobDate(job.published_at)}</p>
    </article>
  )
}
