import { Form, Link, usePage } from '@inertiajs/react';
import { buttonClass, Errors, inputClass, Shell } from '../../components/Kimlik';
import { type EventRef, ExternalLink, formatDate, mediaStatuses, type MediaPost, type Option, visibilities } from '../../components/Sosyal';

type Comment = { id: number; author_name: string; body: string; created_at: string; hidden_at: string | null; hidden_reason: string };
type History = { id: number; from_status: string; to_status: string; actor_name: string; reason: string; occurred_at: string };
type DetailPage = {
    event: EventRef;
    time_zone: string;
    post: MediaPost;
    comments: Comment[];
    albums: Option[];
    can_interact: boolean;
    can_report: boolean;
    can_moderate: boolean;
    is_tagged: boolean;
    history: History[];
};

export default function Gonderi({ page }: { page: DetailPage }) {
    const { errors } = usePage<{ errors: Partial<Record<string, string | string[]>> }>().props;
    const { post, event } = page;
    const base = `/etkinlikler/${event.slug}/duvar/${post.id}`;
    return (
        <Shell title={`${event.name} — Paylaşım`}>
            <div className="flex flex-wrap items-center gap-4 text-sm">
                <Link className="underline" href={`/etkinlikler/${event.slug}/duvar`}>Paylaşım duvarı</Link>
                {page.can_moderate && <Link className="underline" href={`/yonetim/etkinlikler/${event.id}/medya`}>Medya moderasyonu</Link>}
            </div>
            <Errors errors={errors} />
            {post.status !== 'approved' && (
                <p className="rounded bg-amber-50 p-3 text-sm text-amber-900" role="status">
                    Durum: {mediaStatuses[post.status]}
                    {post.status_reason && (post.status === 'rejected' || post.status === 'removed') && ` · Gerekçe: ${post.status_reason}`}
                </p>
            )}
            <article className="space-y-3">
                {post.kind === 'image' ? (
                    <img src={post.image_url} alt={post.caption || 'Etkinlik fotoğrafı'} width={post.width ?? undefined}
                        height={post.height ?? undefined} className="h-auto max-w-full rounded bg-slate-100" />
                ) : (
                    <p className="rounded bg-slate-50 p-3"><ExternalLink href={post.link_url} /></p>
                )}
                {post.caption && <p className="whitespace-pre-wrap">{post.caption}</p>}
                <p className="text-sm text-slate-600">
                    {post.author_name}{post.team_name && ` · ${post.team_name}`} · {visibilities[post.visibility]}
                    {post.approved_at && ` · ${formatDate(post.approved_at, page.time_zone)}`}
                </p>
                {post.tags.length > 0 && <p className="text-sm">Etiketler: {post.tags.map((tag) => tag.public_name).join(', ')}</p>}
                {page.albums.length > 0 && (
                    <p className="text-sm">Albümler: {page.albums.map((album) => (
                        <Link key={album.id} className="mr-2 underline" href={`/etkinlikler/${event.slug}/albumler/${album.id}`}>{album.name}</Link>
                    ))}</p>
                )}
                <div className="flex flex-wrap gap-3 text-sm">
                    {page.can_interact && (
                        <Form action={`${base}/begeni`} method={post.liked ? "delete" : "post"} options={{ preserveScroll: true }}>
                            {({ processing }) => (
                                <button type="submit" disabled={processing} className="underline">
                                    {post.liked ? 'Beğeniyi geri al' : 'Beğen'} ({post.like_count})
                                </button>
                            )}
                        </Form>
                    )}
                    {page.is_tagged && (
                        <Form action={`${base}/etiketim`} method="delete">
                            {({ processing }) => <button type="submit" disabled={processing} className="underline">Etiketimi kaldır</button>}
                        </Form>
                    )}
                </div>
            </article>

            <section className="space-y-3">
                <h2 className="text-lg font-semibold">Yorumlar</h2>
                {page.comments.length === 0 && <p className="text-sm text-slate-600">Henüz yorum yok.</p>}
                <ul className="space-y-2">
                    {page.comments.map((comment) => (
                        <li key={comment.id} className="rounded border border-slate-200 p-2 text-sm">
                            <p className="whitespace-pre-wrap">{comment.body}</p>
                            <p className="text-xs text-slate-600">
                                {comment.author_name} · {formatDate(comment.created_at, page.time_zone)}
                                {comment.hidden_at && ` · Gizlendi: ${comment.hidden_reason}`}
                            </p>
                        </li>
                    ))}
                </ul>
                {page.can_interact && (
                    <Form action={`${base}/yorumlar`} method="post" className="space-y-2" resetOnSuccess>
                        {({ processing }) => (
                            <>
                                <label className="block space-y-1">
                                    <span>Yorum yaz</span>
                                    <textarea className={inputClass} name="body" maxLength={1000} rows={2} required />
                                </label>
                                <button className={buttonClass} type="submit" disabled={processing}>Gönder</button>
                            </>
                        )}
                    </Form>
                )}
            </section>

            {page.can_report && (
                <details className="rounded border border-slate-300 p-3 text-sm">
                    <summary className="cursor-pointer">Uygunsuz içerik bildir</summary>
                    <Form action={`${base}/bildir`} method="post" className="mt-2 space-y-2" resetOnSuccess>
                        {({ processing }) => (
                            <>
                                <label className="block space-y-1">
                                    <span>Gerekçe</span>
                                    <textarea className={inputClass} name="reason" maxLength={500} rows={2} required />
                                </label>
                                <button className={buttonClass} type="submit" disabled={processing}>Bildir</button>
                            </>
                        )}
                    </Form>
                </details>
            )}

            {page.history.length > 0 && (
                <section className="space-y-2">
                    <h2 className="text-lg font-semibold">Moderasyon geçmişi</h2>
                    <ul className="text-sm">
                        {page.history.map((item) => (
                            <li key={item.id}>
                                {formatDate(item.occurred_at, page.time_zone)} · {item.actor_name} ·{' '}
                                {item.from_status ? `${mediaStatuses[item.from_status as MediaPost['status']]} → ` : ''}
                                {mediaStatuses[item.to_status as MediaPost['status']]}{item.reason && ` · ${item.reason}`}
                            </li>
                        ))}
                    </ul>
                </section>
            )}
        </Shell>
    );
}
