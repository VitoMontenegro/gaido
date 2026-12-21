import ReviewPhotosGallery from './ReviewPhotosGallery'

export default function AllReviewPhotos({ compact = false, type, title }: { compact?: boolean; type?: 'tours'; title?: string }) {
  return <ReviewPhotosGallery all={!type} type={type} compact={compact} title={title} />
}
