import { Form, Link } from '@inertiajs/react';
import { useKamusal } from './Arayuz';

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
    const kamusal = useKamusal();
    return (
        <a
            className={
                kamusal
                    ? 'break-all text-altin underline decoration-altin/50 hover:text-gece-murekkep'
                    : 'break-all text-vurgu-koyu underline hover:text-murekkep'
            }
            href={href}
            target="_blank"
            rel="noopener noreferrer nofollow ugc"
        >
            {href}
        </a>
    );
}

export function PostCard({ post, slug, canInteract, timeZone, buyuk = false }: { post: MediaPost; slug: string; canInteract: boolean; timeZone: string; buyuk?: boolean }) {
    const kamusal = useKamusal();
    const detail = `/etkinlikler/${slug}/duvar/${post.id}`;

    if (kamusal) {
        return (
            <article className="flex flex-col overflow-hidden rounded-xl border border-[rgba(var(--murekkep-rgb),0.16)] bg-gece-kart transition hover:border-[rgba(var(--murekkep-rgb),0.3)]">
                {post.kind === 'image' ? (
                    <Link href={detail} className="block overflow-hidden bg-gece-yuzey">
                        <img
                            src={buyuk ? post.image_url : post.thumb_url}
                            alt={post.caption || 'Etkinlik fotoğrafı'}
                            loading="lazy"
                            className={`w-full object-cover transition duration-300 hover:scale-[1.03] ${buyuk ? 'aspect-[16/10]' : 'aspect-[4/3]'}`}
                        />
                    </Link>
                ) : (
                    <div className="border-b border-[rgba(var(--murekkep-rgb),0.12)] bg-gece-yuzey/80 p-4 text-sm">
                        <span className="mb-1 block font-semibold text-altin">Fotoğraf/video bağlantısı</span>
                        <ExternalLink href={post.link_url} />
                    </div>
                )}
                <div className="flex flex-1 flex-col justify-between gap-3 p-4">
                    <div className="space-y-2">
                        {post.caption && <p className="whitespace-pre-wrap text-sm leading-relaxed text-gece-murekkep">{post.caption}</p>}
                        <p className="text-xs text-[rgba(var(--murekkep-rgb),0.74)]">
                            <span className="font-semibold text-gece-murekkep">{post.author_name}</span>
                            {post.team_name && ` · ${post.team_name}`}
                            {post.approved_at && ` · ${formatDate(post.approved_at, timeZone)}`}
                            {post.visibility === 'event' && ' · Etkinliğe özel'}
                        </p>
                        {post.tags.length > 0 && (
                            <p className="text-xs text-[rgba(var(--murekkep-rgb),0.72)]">
                                Etiketler: <span className="text-gece-murekkep">{post.tags.map((tag) => tag.public_name).join(', ')}</span>
                            </p>
                        )}
                    </div>
                    <div className="flex flex-wrap items-center justify-between gap-3 border-t border-[rgba(var(--murekkep-rgb),0.12)] pt-3 text-sm">
                        {canInteract ? (
                            <Form action={`${detail}/begeni`} method="post" options={{ preserveScroll: true }}>
                                {({ processing }) => (
                                    <button
                                        type="submit"
                                        disabled={processing}
                                        className="min-h-10 border-0 bg-transparent px-1 font-medium text-altin underline decoration-altin/50 hover:bg-transparent hover:text-gece-murekkep"
                                        aria-pressed={post.liked}
                                    >
                                        {post.liked ? 'Beğeniyi geri al' : 'Beğen'} ({post.like_count})
                                    </button>
                                )}
                            </Form>
                        ) : (
                            <span className="font-mono text-xs text-[rgba(var(--murekkep-rgb),0.74)]">Beğeni: {post.like_count}</span>
                        )}
                        <Link
                            className="inline-flex min-h-10 items-center font-medium text-gece-murekkep underline decoration-[rgba(var(--murekkep-rgb),0.3)] hover:text-altin"
                            href={detail}
                        >
                            Yorumlar ({post.comment_count})
                        </Link>
                    </div>
                </div>
            </article>
        );
    }

    return (
        <article className="space-y-3 rounded-lg border border-cizgi bg-kart p-4">
            {post.kind === 'image' ? (
                <Link href={detail} className="block overflow-hidden rounded-md bg-zemin-ikincil">
                    <img
                        src={post.thumb_url}
                        alt={post.caption || 'Etkinlik fotoğrafı'}
                        loading="lazy"
                        className="aspect-[4/3] w-full object-cover transition duration-200 hover:scale-[1.01]"
                    />
                </Link>
            ) : (
                <p className="rounded-md border border-cizgi bg-zemin p-3 text-sm">
                    <span className="block text-xs font-medium text-ikincil">Fotoğraf/video bağlantısı</span>
                    <ExternalLink href={post.link_url} />
                </p>
            )}
            {post.caption && <p className="whitespace-pre-wrap text-sm text-murekkep">{post.caption}</p>}
            <p className="text-xs text-ikincil">
                <span className="font-medium text-murekkep">{post.author_name}</span>
                {post.team_name && ` · ${post.team_name}`}
                {post.approved_at && ` · ${formatDate(post.approved_at, timeZone)}`}
                {post.visibility === 'event' && ' · Etkinliğe özel'}
            </p>
            {post.tags.length > 0 && (
                <p className="text-xs text-ikincil">Etiketler: {post.tags.map((tag) => tag.public_name).join(', ')}</p>
            )}
            <div className="flex flex-wrap items-center gap-3 border-t border-cizgi pt-2.5 text-sm">
                {canInteract ? (
                    <Form action={`${detail}/begeni`} method="post" options={{ preserveScroll: true }}>
                        {({ processing }) => (
                            <button
                                type="submit"
                                disabled={processing}
                                className="min-h-10 border-0 bg-transparent px-1 font-medium text-vurgu-koyu underline hover:bg-transparent hover:text-murekkep"
                                aria-pressed={post.liked}
                            >
                                {post.liked ? 'Beğeniyi geri al' : 'Beğen'} ({post.like_count})
                            </button>
                        )}
                    </Form>
                ) : (
                    <span className="text-ikincil">Beğeni: {post.like_count}</span>
                )}
                <Link className="font-medium underline" href={detail}>Yorumlar ({post.comment_count})</Link>
            </div>
        </article>
    );
}

// En yeni fotoğraf iki sütun kaplar; akış böylece eşit kutulardan oluşan bir tabloya benzemez.
export function PostGrid({ posts, slug, canInteract, timeZone, live = false }: { posts: MediaPost[]; slug: string; canInteract: boolean; timeZone: string; live?: boolean }) {
    return (
        <div className="grid items-start gap-5 sm:grid-cols-2 lg:grid-cols-3" aria-live={live ? 'polite' : undefined}>
            {posts.map((post, i) => (
                <div key={post.id} className={i === 0 && post.kind === 'image' ? 'sm:col-span-2 lg:row-span-2' : ''}>
                    <PostCard post={post} slug={slug} canInteract={canInteract} timeZone={timeZone} buyuk={i === 0 && post.kind === 'image'} />
                </div>
            ))}
        </div>
    );
}
