import { Form, Link } from '@inertiajs/react';

export type MediaTag = { user_id: number; public_name: string };
export type MediaPost = {
    id: number;
    kind: 'image' | 'link';
    caption: string;
    link_url: string;
    image_url: string;
    thumb_url: string;
    width: number | null;
    height: number | null;
    visibility: 'public' | 'event';
    status: 'pending' | 'approved' | 'rejected' | 'removed';
    status_reason: string;
    team_id: number | null;
    team_name: string;
    author_name: string;
    created_at: string;
    approved_at: string | null;
    like_count: number;
    comment_count: number;
    liked: boolean;
    tags: MediaTag[];
};
export type EventRef = { id: number; slug: string; name: string; event_year: number; status: string };
export type Option = { id: number; name: string };

export const mediaStatuses: Record<MediaPost['status'], string> = {
    pending: 'Onay bekliyor',
    approved: 'Yayında',
    rejected: 'Reddedildi',
    removed: 'Kaldırıldı',
};

export const visibilities: Record<MediaPost['visibility'], string> = {
    public: 'Herkese açık',
    event: 'Etkinliğe özel',
};

export function formatDate(iso: string | null, timeZone = 'Europe/Istanbul'): string {
    if (!iso) return '';
    try {
        return new Intl.DateTimeFormat('tr-TR', { dateStyle: 'short', timeStyle: 'short', timeZone }).format(new Date(iso));
    } catch {
        return iso;
    }
}

// Dış bağlantı gömülmez ve önizlenmez: izleyicinin IP'si üçüncü tarafa sızmaz, bağlantı sayfaya erişemez.
export function ExternalLink({ href }: { href: string }) {
    return (
        <a className="break-all text-blue-800 underline" href={href} target="_blank" rel="noopener noreferrer nofollow ugc">
            {href}
        </a>
    );
}

export function PostCard({ post, slug, canInteract, timeZone }: { post: MediaPost; slug: string; canInteract: boolean; timeZone: string }) {
    const detail = `/etkinlikler/${slug}/duvar/${post.id}`;
    return (
        <article className="space-y-2 rounded border border-slate-300 p-3">
            {post.kind === 'image' ? (
                <Link href={detail}>
                    <img
                        src={post.thumb_url}
                        alt={post.caption || 'Etkinlik fotoğrafı'}
                        loading="lazy"
                        className="aspect-[4/3] w-full rounded bg-slate-100 object-cover"
                    />
                </Link>
            ) : (
                <p className="rounded bg-slate-50 p-3 text-sm">
                    <span className="block text-xs text-slate-600">Fotoğraf/video bağlantısı</span>
                    <ExternalLink href={post.link_url} />
                </p>
            )}
            {post.caption && <p className="whitespace-pre-wrap text-sm">{post.caption}</p>}
            <p className="text-xs text-slate-600">
                {post.author_name}
                {post.team_name && ` · ${post.team_name}`}
                {post.approved_at && ` · ${formatDate(post.approved_at, timeZone)}`}
                {post.visibility === 'event' && ' · Etkinliğe özel'}
            </p>
            {post.tags.length > 0 && (
                <p className="text-xs text-slate-600">Etiketler: {post.tags.map((tag) => tag.public_name).join(', ')}</p>
            )}
            <div className="flex flex-wrap items-center gap-3 text-sm">
                {canInteract ? (
                    <Form action={`${detail}/begeni`} method="post" options={{ preserveScroll: true }}>
                        {({ processing }) => (
                            <button type="submit" disabled={processing} className="underline" aria-pressed={post.liked}>
                                {post.liked ? 'Beğeniyi geri al' : 'Beğen'} ({post.like_count})
                            </button>
                        )}
                    </Form>
                ) : (
                    <span>Beğeni: {post.like_count}</span>
                )}
                <Link className="underline" href={detail}>Yorumlar ({post.comment_count})</Link>
            </div>
        </article>
    );
}
