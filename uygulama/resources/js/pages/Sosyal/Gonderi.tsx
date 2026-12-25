import { Form, Link, usePage } from '@inertiajs/react';
import { BosDurum, dugmeSiniflari, Kart, Uyari } from '../../components/Arayuz';
import { Errors, kamusalButtonClass, kamusalInputClass, Shell } from '../../components/Kimlik';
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
        <Shell
            variant="kamusal"
            zone="kamp"
            zoneLabel="Kamp · Paylaşım"
            title={`${event.name} — Paylaşım`}
            meta={
                <Link className="text-altin underline hover:text-gece-murekkep" href={`/etkinlikler/${event.slug}/duvar`}>
                    ← Paylaşım duvarı
                </Link>
            }
            actions={
                page.can_moderate ? (
                    <Link className={dugmeSiniflari('ikincil', 'sm', '', true)} href={`/yonetim/etkinlikler/${event.id}/medya`}>
                        Medya moderasyonu
                    </Link>
                ) : undefined
            }
        >
            <Errors errors={errors} />
            {post.status !== 'approved' && (
                <Uyari ton="uyari" role="status">
                    Durum: {mediaStatuses[post.status]}
                    {post.status_reason && (post.status === 'rejected' || post.status === 'removed') && ` · Gerekçe: ${post.status_reason}`}
                </Uyari>
            )}

            <Kart as="article" className="space-y-5" padding="lg">
                {post.kind === 'image' ? (
                    <img
                        src={post.image_url}
                        alt={post.caption || 'Etkinlik fotoğrafı'}
                        width={post.width ?? undefined}
                        height={post.height ?? undefined}
                        className="h-auto max-w-full rounded-xl border border-[rgba(var(--murekkep-rgb),0.14)] bg-gece-yuzey"
                    />
                ) : (
                    <p className="rounded-xl border border-[rgba(var(--murekkep-rgb),0.16)] bg-gece-yuzey p-4">
                        <ExternalLink href={post.link_url} />
                    </p>
                )}
                {post.caption && (
                    <p className="whitespace-pre-wrap text-base leading-relaxed text-gece-murekkep">{post.caption}</p>
                )}
                <p className="text-sm text-[rgba(var(--murekkep-rgb),0.74)]">
                    <span className="font-semibold text-gece-murekkep">{post.author_name}</span>
                    {post.team_name && ` · ${post.team_name}`} · {visibilities[post.visibility]}
                    {post.approved_at && ` · ${formatDate(post.approved_at, page.time_zone)}`}
                </p>
                {post.tags.length > 0 && (
                    <p className="text-sm text-[rgba(var(--murekkep-rgb),0.74)]">
                        Etiketler: <span className="text-gece-murekkep">{post.tags.map((tag) => tag.public_name).join(', ')}</span>
                    </p>
                )}
                {page.albums.length > 0 && (
                    <p className="text-sm text-[rgba(var(--murekkep-rgb),0.74)]">
                        Albümler:{' '}
                        {page.albums.map((album) => (
                            <Link
                                key={album.id}
                                className="mr-2 font-medium text-altin underline hover:text-gece-murekkep"
                                href={`/etkinlikler/${event.slug}/albumler/${album.id}`}
                            >
                                {album.name}
                            </Link>
                        ))}
                    </p>
                )}
                <div className="flex flex-wrap gap-3 border-t border-[rgba(var(--murekkep-rgb),0.12)] pt-3.5 text-sm">
                    {page.can_interact && (
                        <Form action={`${base}/begeni`} method={post.liked ? 'delete' : 'post'} options={{ preserveScroll: true }}>
                            {({ processing }) => (
                                <button
                                    type="submit"
                                    disabled={processing}
                                    className="min-h-10 border-0 bg-transparent px-1 font-medium text-altin underline hover:bg-transparent hover:text-gece-murekkep"
                                >
                                    {post.liked ? 'Beğeniyi geri al' : 'Beğen'} ({post.like_count})
                                </button>
                            )}
                        </Form>
                    )}
                    {page.is_tagged && (
                        <Form action={`${base}/etiketim`} method="delete">
                            {({ processing }) => (
                                <button
                                    type="submit"
                                    disabled={processing}
                                    className="min-h-10 border-0 bg-transparent px-1 font-medium text-altin underline hover:bg-transparent hover:text-gece-murekkep"
                                >
                                    Etiketimi kaldır
                                </button>
                            )}
                        </Form>
                    )}
                </div>
            </Kart>

            <Kart className="space-y-4" padding="lg">
                <h2 className="font-baslik text-xl font-bold text-gece-murekkep">Yorumlar</h2>
                {page.comments.length === 0 ? (
                    <BosDurum title="Henüz yorum yok." />
                ) : (
                    <ul className="space-y-3">
                        {page.comments.map((comment) => (
                            <li
                                key={comment.id}
                                className="rounded-xl border border-[rgba(var(--murekkep-rgb),0.14)] bg-gece-yuzey/60 p-4 text-sm"
                            >
                                <p className="whitespace-pre-wrap text-gece-murekkep">{comment.body}</p>
                                <p className="mt-1.5 text-xs text-[rgba(var(--murekkep-rgb),0.74)]">
                                    <span className="font-semibold text-gece-murekkep">{comment.author_name}</span> ·{' '}
                                    <span className="font-mono">{formatDate(comment.created_at, page.time_zone)}</span>
                                    {comment.hidden_at && ` · Gizlendi: ${comment.hidden_reason}`}
                                </p>
                            </li>
                        ))}
                    </ul>
                )}
                {page.can_interact && (
                    <Form
                        action={`${base}/yorumlar`}
                        method="post"
                        className="space-y-3 border-t border-[rgba(var(--murekkep-rgb),0.12)] pt-4"
                        resetOnSuccess
                    >
                        {({ processing }) => (
                            <>
                                <label className="block space-y-1.5">
                                    <span>Yorum yaz</span>
                                    <textarea className={kamusalInputClass} name="body" maxLength={1000} rows={2} required />
                                </label>
                                <button className={kamusalButtonClass} type="submit" disabled={processing}>Gönder</button>
                            </>
                        )}
                    </Form>
                )}
            </Kart>

            {page.can_report && (
                <details className="text-sm">
                    <summary className="cursor-pointer">Uygunsuz içerik bildir</summary>
                    <Form action={`${base}/bildir`} method="post" className="mt-3 space-y-3" resetOnSuccess>
                        {({ processing }) => (
                            <>
                                <label className="block space-y-1.5">
                                    <span>Gerekçe</span>
                                    <textarea className={kamusalInputClass} name="reason" maxLength={500} rows={2} required />
                                </label>
                                <button className={kamusalButtonClass} type="submit" disabled={processing}>Bildir</button>
                            </>
                        )}
                    </Form>
                </details>
            )}

            {page.history.length > 0 && (
                <Kart className="space-y-3">
                    <h2 className="font-baslik text-lg font-bold text-gece-murekkep">Moderasyon geçmişi</h2>
                    <ul className="divide-y divide-[rgba(var(--murekkep-rgb),0.12)] text-sm">
                        {page.history.map((item) => (
                            <li key={item.id} className="py-2.5 first:pt-0 last:pb-0">
                                <span className="font-mono text-xs text-[rgba(var(--murekkep-rgb),0.74)]">
                                    {formatDate(item.occurred_at, page.time_zone)}
                                </span>
                                {' · '}
                                <span className="font-semibold text-gece-murekkep">{item.actor_name}</span>
                                {' · '}
                                {item.from_status ? `${mediaStatuses[item.from_status as MediaPost['status']]} → ` : ''}
                                {mediaStatuses[item.to_status as MediaPost['status']]}
                                {item.reason && ` · ${item.reason}`}
                            </li>
                        ))}
                    </ul>
                </Kart>
            )}
        </Shell>
    );
}
