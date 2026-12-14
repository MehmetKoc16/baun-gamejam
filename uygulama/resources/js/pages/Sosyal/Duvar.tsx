import { Form, Link, router, usePage } from '@inertiajs/react';
import { useEffect, useState } from 'react';
import { canliYayinHazir } from '../../canliYayin';
import { buttonClass, Errors, inputClass, Shell } from '../../components/Kimlik';
import { type EventRef, formatDate, mediaStatuses, type MediaPost, type Option, PostCard, visibilities } from '../../components/Sosyal';

type WallPage = {
    event: EventRef;
    time_zone: string;
    is_public_event: boolean;
    sees_event_only: boolean;
    can_post: boolean;
    can_interact: boolean;
    can_moderate: boolean;
    pre_moderation: boolean;
    teams: Option[];
    postable_teams: Option[];
    people: Option[];
    members: Option[];
    my_posts: MediaPost[];
};

type Props = {
    page: WallPage;
    posts: MediaPost[];
    filters: { tur: string; takim: string; kisi: string };
    live: boolean;
};

const pollInterval = 15000;
// Canlı yayın açıkken de seyrek yoklama sürer: Reverb uyuyorsa ya da bağlantı koptuysa
// duvar en geç bu sürede güncellenir (Render ücretsiz örneği boşta uyur).
const realtimeSafetyInterval = 60000;

// Duvar, yalnız görünür içerik değişince yanıtı değişen sürüm ucunu yoklar (Reverb yoksa 15 sn, varsa 60 sn);
// tarayıcı ETag ile koşullu istek atar, değişmeyen duvar 304 alır.
function useWallPolling(url: string, interval: number) {
    useEffect(() => {
        let last: string | null = null;
        let stopped = false;
        const tick = async () => {
            if (document.hidden) return;
            try {
                const response = await fetch(url, { cache: 'no-cache', credentials: 'same-origin', headers: { Accept: 'application/json' } });
                if (!response.ok) return;
                const { surum } = (await response.json()) as { surum: string };
                if (last !== null && surum !== last && !stopped) {
                    router.reload({ only: ['posts'] });
                }
                last = surum;
            } catch {
                // Ağ hatasında bir sonraki turda yeniden denenir.
            }
        };
        void tick();
        const timer = window.setInterval(() => void tick(), interval);
        return () => {
            stopped = true;
            window.clearInterval(timer);
        };
    }, [url, interval]);
}

function Filters({ page, filters, base }: { page: WallPage; filters: Props['filters']; base: string }) {
    const apply = (key: string, value: string) => {
        const next = { ...filters, [key]: value };
        const query = Object.fromEntries(Object.entries(next).filter(([, v]) => v !== ''));
        router.get(base, query, { preserveState: true, preserveScroll: true });
    };
    return (
        <div className="flex flex-wrap items-end gap-3 text-sm">
            <label className="space-y-1">
                <span>Tür</span>
                <select className={inputClass} value={filters.tur} onChange={(e) => apply('tur', e.target.value)}>
                    <option value="">Tümü</option>
                    <option value="image">Fotoğraf</option>
                    <option value="link">Bağlantı</option>
                </select>
            </label>
            <label className="space-y-1">
                <span>Takım</span>
                <select className={inputClass} value={filters.takim} onChange={(e) => apply('takim', e.target.value)}>
                    <option value="">Tümü</option>
                    {page.teams.map((team) => <option key={team.id} value={team.id}>{team.name}</option>)}
                </select>
            </label>
            {page.people.length > 0 && (
                <label className="space-y-1">
                    <span>Etiketli kişi</span>
                    <select className={inputClass} value={filters.kisi} onChange={(e) => apply('kisi', e.target.value)}>
                        <option value="">Tümü</option>
                        {page.people.map((person) => <option key={person.id} value={person.id}>{person.name}</option>)}
                    </select>
                </label>
            )}
        </div>
    );
}

function ShareForm({ page, base }: { page: WallPage; base: string }) {
    const [kind, setKind] = useState<'image' | 'link'>('image');
    return (
        <section className="space-y-3 rounded border border-slate-300 p-4">
            <h2 className="text-lg font-semibold">Paylaş</h2>
            <p className="text-sm text-slate-600">
                {page.pre_moderation ? 'Paylaşımlar organizatör onayından sonra duvarda görünür.' : 'Paylaşımlar hemen duvarda görünür.'}{' '}
                Fotoğraflar 1600 piksele küçültülür; konum (EXIF/GPS) ve diğer üst veriler silinir.
            </p>
            <Form action={base} method="post" className="space-y-3" resetOnSuccess options={{ preserveScroll: true }}>
                {({ processing }) => (
                    <>
                        <fieldset className="flex gap-4 text-sm">
                            <label><input type="radio" name="kind" value="image" checked={kind === 'image'} onChange={() => setKind('image')} /> Fotoğraf yükle</label>
                            <label><input type="radio" name="kind" value="link" checked={kind === 'link'} onChange={() => setKind('link')} /> Fotoğraf/video bağlantısı</label>
                        </fieldset>
                        {kind === 'image' ? (
                            <label className="block space-y-1">
                                <span>Görsel (JPEG veya PNG, en fazla 8 MB)</span>
                                <input className={inputClass} type="file" name="file" accept="image/jpeg,image/png" required />
                            </label>
                        ) : (
                            <label className="block space-y-1">
                                <span>Bağlantı (https://)</span>
                                <input className={inputClass} type="url" name="link_url" pattern="https://.*" maxLength={2000} required />
                            </label>
                        )}
                        <label className="block space-y-1">
                            <span>Açıklama</span>
                            <textarea className={inputClass} name="caption" maxLength={1000} rows={3} />
                        </label>
                        <div className="flex flex-wrap gap-3">
                            <label className="space-y-1">
                                <span>Görünürlük</span>
                                <select className={inputClass} name="visibility" defaultValue="public">
                                    {Object.entries(visibilities).map(([key, label]) => <option key={key} value={key}>{label}</option>)}
                                </select>
                            </label>
                            {page.postable_teams.length > 0 && (
                                <label className="space-y-1">
                                    <span>Takım etiketi</span>
                                    <select className={inputClass} name="team_id" defaultValue="">
                                        <option value="">Yok</option>
                                        {page.postable_teams.map((team) => <option key={team.id} value={team.id}>{team.name}</option>)}
                                    </select>
                                </label>
                            )}
                        </div>
                        {page.members.length > 0 && (
                            <details className="text-sm">
                                <summary className="cursor-pointer">Kişi etiketle (en fazla 10)</summary>
                                <div className="mt-2 grid gap-1 sm:grid-cols-3">
                                    {page.members.map((member) => (
                                        <label key={member.id}><input type="checkbox" name="tags[]" value={member.id} /> {member.name}</label>
                                    ))}
                                </div>
                            </details>
                        )}
                        <button className={buttonClass} type="submit" disabled={processing}>Paylaş</button>
                    </>
                )}
            </Form>
        </section>
    );
}

function MyPosts({ posts, slug, timeZone }: { posts: MediaPost[]; slug: string; timeZone: string }) {
    if (posts.length === 0) return null;
    return (
        <section className="space-y-2">
            <h2 className="text-lg font-semibold">Paylaşımlarım</h2>
            <ul className="divide-y divide-slate-200 text-sm">
                {posts.map((post) => (
                    <li key={post.id} className="flex flex-wrap items-center justify-between gap-2 py-2">
                        <Link className="underline" href={`/etkinlikler/${slug}/duvar/${post.id}`}>
                            {post.caption || (post.kind === 'image' ? 'Fotoğraf' : 'Bağlantı')}
                        </Link>
                        <span>
                            {mediaStatuses[post.status]} · {formatDate(post.created_at, timeZone)}
                            {post.status_reason && (post.status === 'rejected' || post.status === 'removed') && ` · Gerekçe: ${post.status_reason}`}
                        </span>
                    </li>
                ))}
            </ul>
        </section>
    );
}

export default function Duvar({ page, posts, filters, live }: Props) {
    const { errors } = usePage<{ errors: Partial<Record<string, string | string[]>> }>().props;
    const base = `/etkinlikler/${page.event.slug}/duvar`;
    const realtime = live && canliYayinHazir;
    useWallPolling(`${base}/surum`, realtime ? realtimeSafetyInterval : pollInterval);

    return (
        <Shell title={`${page.event.name} — Paylaşım Duvarı`}>
            <div className="flex flex-wrap items-center gap-4 text-sm">
                <Link className="underline" href={`/etkinlikler/${page.event.slug}`}>Etkinlik sayfası</Link>
                <Link className="underline" href={`/etkinlikler/${page.event.slug}/albumler`}>Albümler</Link>
                {page.can_moderate && <Link className="underline" href={`/yonetim/etkinlikler/${page.event.id}/medya`}>Medya moderasyonu</Link>}
                <span className="ml-auto rounded bg-slate-100 px-2 py-0.5 text-xs" role="status">
                    {realtime ? 'Canlı: yeni onaylanan paylaşımlar anında görünür' : 'Otomatik yenileme: 15 saniyede bir'}
                </span>
            </div>
            {!page.sees_event_only && (
                <p className="text-sm text-slate-600">Yalnız herkese açık ve onaylanmış paylaşımları görüyorsunuz.</p>
            )}
            <Errors errors={errors} />
            {page.can_post && page.event.status === 'published' && <ShareForm page={page} base={base} />}
            <MyPosts posts={page.my_posts} slug={page.event.slug} timeZone={page.time_zone} />
            <Filters page={page} filters={filters} base={base} />
            {posts.length === 0 ? (
                <p className="text-sm text-slate-600">Henüz duvarda paylaşım yok.</p>
            ) : (
                <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3" aria-live="polite">
                    {posts.map((post) => (
                        <PostCard key={post.id} post={post} slug={page.event.slug} canInteract={page.can_interact} timeZone={page.time_zone} />
                    ))}
                </div>
            )}
        </Shell>
    );
}
