import { Link } from 'react-router-dom'
import { useQuery } from '@tanstack/react-query'
import { BellIcon as BellOutline } from '@heroicons/react/24/outline'
import { BellIcon as BellSolid } from '@heroicons/react/24/solid'
import { forumsApi } from '@gaido/api-client/api/forums'
import { useNotifications } from '@gaido/api-client/hooks/useNotifications'
import { useHasRole, useMe } from '@gaido/api-client/hooks/useAuth'
import { cn } from '@gaido/ui-primitives/cn'

const INQUIRY_TYPES = new Set([
  'INQUIRY_NEW',
  'INQUIRY_MESSAGE',
  'INQUIRY_HELP',
  'INQUIRY_UPDATE',
  'TOUR_INQUIRY_NEW',
  'TOUR_INQUIRY_MESSAGE',
  'TOUR_INQUIRY_UPDATE',
])

export default function NotificationBell({ solidHeader }: { solidHeader: boolean }) {
  const { data: me } = useMe()
  const { data = [] } = useNotifications()
  const isGuide = useHasRole('ROLE_GUIDE')
  const { data: forumUnread } = useQuery({
    queryKey: ['forum-unread-summary'],
    queryFn: forumsApi.unreadSummary,
    enabled: !!me,
    staleTime: 60_000,
    refetchInterval: 120_000,
  })
  const inquiryUnread = data.filter((n) => !n.read_at && INQUIRY_TYPES.has(n.type)).length
  const forumUnreadCount = forumUnread?.unread_topics ?? 0
  const unread = inquiryUnread + forumUnreadCount
  const href =
    inquiryUnread === 0 && forumUnreadCount > 0
      ? '/forums'
      : isGuide
        ? '/account/guide/inquiries'
        : '/account/inquiries'

  return (
    <Link
      to={href}
      className={cn(
        'relative inline-flex h-9 w-9 items-center justify-center rounded-xl transition',
        unread > 0
          ? solidHeader
            ? 'bg-ink text-white'
            : 'bg-white/15 text-white drop-shadow-[0_1px_3px_rgba(15,26,40,0.65)]'
          : solidHeader
            ? 'text-ink hover:bg-sand-200/90'
            : 'text-white drop-shadow-[0_1px_3px_rgba(15,26,40,0.65)] hover:bg-white/20',
      )}
      aria-label={unread > 0 ? `Заявки, ${unread} непрочитаних` : 'Заявки'}
    >
      {unread > 0 ? <BellSolid className="h-5 w-5" /> : <BellOutline className="h-5 w-5" />}
      {unread > 0 && (
        <span className="absolute -right-0.5 -top-0.5 flex h-4 min-w-4 items-center justify-center rounded-full bg-red-500 px-1 text-[10px] font-semibold leading-none text-white">
          {unread > 99 ? '99+' : unread}
        </span>
      )}
    </Link>
  )
}
