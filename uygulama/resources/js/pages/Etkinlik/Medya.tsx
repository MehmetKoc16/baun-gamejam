import { Form, Link, usePage } from '@inertiajs/react';
import { useState } from 'react';
import { buttonClass, Errors, inputClass, Shell } from '../../components/Kimlik';
import { type EventRef, ExternalLink, formatDate, mediaStatuses, type MediaPost, visibilities } from '../../components/Sosyal';
import type { Album } from '../Sosyal/Albumler';

type ModerationPost = MediaPost & { author_account: string };
type Report = { id: number; post_id: number; reporter_name: string; reason: string; created_at: string; resolved_at: string | null; resolution: string };
type Comment = { id: number; post_id: number; author_name: string; body: string; created_at: string };
type History = { id: number; post_id: number; from_status: string; to_status: string; actor_name: string; reason: string; occurred_at: string };
type ModerationPage = {
    event: EventRef;
    time_zone: string;
    pre_moderation: boolean;
    daily_limit: number;
    pending: ModerationPost[];
    approved: ModerationPost[];
    reports: Report[];
    comments: Comment[];
    albums: Album[];
    history: History[];
};

function PostSummary({ post, slug, timeZone }: { post: ModerationPost; slug: string; timeZone: string }) {
    return (
        <div className="space-y-1 text-sm">
            {post.kind === 'image' ? (
                <a href={post.image_url} target="_blank" rel="noopener noreferrer">
                    <img src={post.thumb_url} alt={post.caption || 'Paylaşım'} loading="lazy" className="h-32 rounded bg-zemin-ikincil object-cover" />
                </a>
            ) : (
                <ExternalLink href={post.link_url} />
            )}
            {post.caption && <p className="whitespace-pre-wrap">{post.caption}</p>}
            <p className="text-xs text-ikincil">
                <Link className="underline" href={`/etkinlikler/${slug}/duvar/${post.id}`}>#{post.id}</Link> · {post.author_name} ({post.author_account})
                {post.team_name && ` · ${post.team_name}`} · {visibilities[post.visibility]} · {formatDate(post.created_at, timeZone)}
            </p>
        </div>
    );
}

function ReasonForm({ action, decision, label }: { action: string; decision: string; label: string }) {
    return (
        <Form action={action} method="post" className="flex flex-wrap items-end gap-2" options={{ preserveScroll: true }}>
            {({ processing }) => (
                <>
                    <input type="hidden" name="decision" value={decision} />
                    <label className="space-y-1 text-sm">
                        <span>Gerekçe (zorunlu)</span>
                        <input className={inputClass} name="reason" maxLength={500} required />
                    </label>
                    <button className={buttonClass} type="submit" disabled={processing}>{label}</button>
                </>
            )}
        </Form>
    );
}

function AddToAlbum({ base, postID, albums }: { base: string; postID: number; albums: Album[] }) {
    const [albumID, setAlbumID] = useState(albums[0]?.id ?? 0);
    if (albums.length === 0) return null;
    return (
        <Form action={`${base}/albumler/${albumID}/ogeler`} method="post" className="flex items-end gap-2" options={{ preserveScroll: true }}>
            {({ processing }) => (
                <>
                    <input type="hidden" name="post_id" value={postID} />
                    <label className="space-y-1 text-sm">
                        <span>Albüme ekle</span>
                        <select className={inputClass} value={albumID} onChange={(e) => setAlbumID(Number(e.target.value))}>
                            {albums.map((album) => <option key={album.id} value={album.id}>{album.title}</option>)}
                        </select>
                    </label>
                    <button className={buttonClass} type="submit" disabled={processing}>Ekle</button>
                </>
            )}
        </Form>
    );
}

export default function Medya({ page }: { page: ModerationPage }) {
    const { errors } = usePage<{ errors: Partial<Record<string, string | string[]>> }>().props;
    const { event } = page;
    const base = `/yonetim/etkinlikler/${event.id}/medya`;
    return (
        <Shell title={`${event.name} — Medya moderasyonu`}>
            <div className="flex flex-wrap gap-4 text-sm">
                <Link className="underline" href={`/yonetim/etkinlikler/${event.id}`}>Etkinlik paneli</Link>
                <Link className="underline" href={`/etkinlikler/${event.slug}/duvar`}>Paylaşım duvarı</Link>
            </div>
            <p className="text-sm text-ikincil">
                Ön onay: {page.pre_moderation ? 'açık (paylaşımlar onaydan sonra yayınlanır)' : 'kapalı (paylaşımlar doğrudan yayınlanır)'} ·
                Kişi başı günlük sınır: {page.daily_limit}. Bu ayarlar etkinlik panelindeki dinamik ayarlardan değiştirilir.
            </p>
            <Errors errors={errors} />

            <section className="space-y-3">
                <h2 className="text-lg font-semibold">Onay bekleyenler ({page.pending.length})</h2>
                {page.pending.length === 0 && <p className="text-sm text-ikincil">Bekleyen paylaşım yok.</p>}
                {page.pending.map((post) => (
                    <div key={post.id} className="space-y-2 rounded-lg border border-cizgi bg-kart p-3">
                        <PostSummary post={post} slug={event.slug} timeZone={page.time_zone} />
                        <Form action={`${base}/paylasimlar/${post.id}/karar`} method="post" options={{ preserveScroll: true }}>
                            {({ processing }) => (
                                <>
                                    <input type="hidden" name="decision" value="onayla" />
                                    <button className={buttonClass} type="submit" disabled={processing}>Onayla</button>
                                </>
                            )}
                        </Form>
                        <ReasonForm action={`${base}/paylasimlar/${post.id}/karar`} decision="reddet" label="Reddet" />
                    </div>
                ))}
            </section>

            <section className="space-y-3">
                <h2 className="text-lg font-semibold">Bildirimler</h2>
                {page.reports.length === 0 && <p className="text-sm text-ikincil">Bildirim yok.</p>}
                {page.reports.map((report) => (
                    <div key={report.id} className="space-y-2 rounded-lg border border-cizgi bg-kart p-3 text-sm">
                        <p>
                            <Link className="underline" href={`/etkinlikler/${event.slug}/duvar/${report.post_id}`}>#{report.post_id}</Link> ·{' '}
                            {report.reporter_name} · {formatDate(report.created_at, page.time_zone)}
                        </p>
                        <p className="whitespace-pre-wrap">{report.reason}</p>
                        {report.resolved_at ? (
                            <p className="text-xs text-ikincil">Sonuç: {report.resolution === 'kaldirildi' ? 'İçerik kaldırıldı' : 'Bildirim reddedildi'}</p>
                        ) : (
                            <div className="flex flex-wrap gap-4">
                                {(['kaldir', 'reddet'] as const).map((action) => (
                                    <Form key={action} action={`${base}/bildirimler/${report.id}`} method="post" className="flex items-end gap-2" options={{ preserveScroll: true }}>
                                        {({ processing }) => (
                                            <>
                                                <input type="hidden" name="action" value={action} />
                                                <label className="space-y-1">
                                                    <span>Gerekçe</span>
                                                    <input className={inputClass} name="reason" maxLength={500} required />
                                                </label>
                                                <button className={buttonClass} type="submit" disabled={processing}>
                                                    {action === 'kaldir' ? 'İçeriği kaldır' : 'Bildirimi reddet'}
                                                </button>
                                            </>
                                        )}
                                    </Form>
                                ))}
                            </div>
                        )}
                    </div>
                ))}
            </section>

            <section className="space-y-3">
                <h2 className="text-lg font-semibold">Albümler</h2>
                <Form action={`${base}/albumler`} method="post" className="space-y-2 rounded-lg border border-cizgi bg-kart p-3" resetOnSuccess>
                    {({ processing }) => (
                        <>
                            <label className="block space-y-1 text-sm">
                                <span>Başlık</span>
                                <input className={inputClass} name="title" maxLength={120} required />
                            </label>
                            <label className="block space-y-1 text-sm">
                                <span>Açıklama</span>
                                <textarea className={inputClass} name="description" maxLength={1000} rows={2} />
                            </label>
                            <label className="block space-y-1 text-sm">
                                <span>Görünürlük</span>
                                <select className={inputClass} name="visibility" defaultValue="public">
                                    <option value="public">{visibilities.public}</option>
                                    <option value="event">{visibilities.event}</option>
                                </select>
                            </label>
                            <button className={buttonClass} type="submit" disabled={processing}>Albüm oluştur</button>
                        </>
                    )}
                </Form>
                <ul className="space-y-2 text-sm">
                    {page.albums.map((album) => (
                        <li key={album.id} className="rounded-lg border border-cizgi bg-kart p-2">
                            <Link className="font-semibold underline" href={`/etkinlikler/${event.slug}/albumler/${album.id}`}>{album.title}</Link>{' '}
                            · {album.item_count} paylaşım · {visibilities[album.visibility]}
                            {album.post_ids.length > 0 && (
                                <div className="mt-1 flex flex-wrap gap-2">
                                    {album.post_ids.map((postID) => (
                                        <Form key={postID} action={`${base}/albumler/${album.id}/ogeler/${postID}`} method="delete" options={{ preserveScroll: true }}>
                                            {({ processing }) => (
                                                <button type="submit" disabled={processing} className="border-0 bg-transparent px-1 text-xs text-vurgu-koyu underline hover:bg-transparent hover:text-murekkep">#{postID} çıkar</button>
                                            )}
                                        </Form>
                                    ))}
                                </div>
                            )}
                        </li>
                    ))}
                </ul>
            </section>

            <section className="space-y-3">
                <h2 className="text-lg font-semibold">Yayındaki paylaşımlar ({page.approved.length})</h2>
                {page.approved.map((post) => (
                    <div key={post.id} className="space-y-2 rounded-lg border border-cizgi bg-kart p-3">
                        <PostSummary post={post} slug={event.slug} timeZone={page.time_zone} />
                        <AddToAlbum base={base} postID={post.id} albums={page.albums.filter((album) => !album.post_ids.includes(post.id))} />
                        <ReasonForm action={`${base}/paylasimlar/${post.id}/karar`} decision="kaldir" label="Kaldır" />
                    </div>
                ))}
            </section>

            <section className="space-y-3">
                <h2 className="text-lg font-semibold">Son yorumlar</h2>
                {page.comments.map((comment) => (
                    <div key={comment.id} className="space-y-1 rounded-lg border border-cizgi bg-kart p-2 text-sm">
                        <p className="whitespace-pre-wrap">{comment.body}</p>
                        <p className="text-xs text-ikincil">
                            <Link className="underline" href={`/etkinlikler/${event.slug}/duvar/${comment.post_id}`}>#{comment.post_id}</Link> ·{' '}
                            {comment.author_name} · {formatDate(comment.created_at, page.time_zone)}
                        </p>
                        <Form action={`${base}/yorumlar/${comment.id}/gizle`} method="post" className="flex items-end gap-2" options={{ preserveScroll: true }}>
                            {({ processing }) => (
                                <>
                                    <label className="space-y-1">
                                        <span>Gizleme gerekçesi</span>
                                        <input className={inputClass} name="reason" maxLength={500} required />
                                    </label>
                                    <button className={buttonClass} type="submit" disabled={processing}>Gizle</button>
                                </>
                            )}
                        </Form>
                    </div>
                ))}
            </section>

            <section className="space-y-2">
                <h2 className="text-lg font-semibold">Moderasyon geçmişi</h2>
                <ul className="text-sm">
                    {page.history.map((item) => (
                        <li key={item.id}>
                            {formatDate(item.occurred_at, page.time_zone)} · #{item.post_id} · {item.actor_name} ·{' '}
                            {item.from_status ? `${mediaStatuses[item.from_status as MediaPost['status']]} → ` : ''}
                            {mediaStatuses[item.to_status as MediaPost['status']]}{item.reason && ` · ${item.reason}`}
                        </li>
                    ))}
                </ul>
            </section>
        </Shell>
    );
}
