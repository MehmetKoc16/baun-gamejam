import { Form, Link, router, usePage } from '@inertiajs/react';
import { useEffect, useState } from 'react';
import { canliYayinHazir } from '../../canliYayin';
import { BosDurum, dugmeSiniflari, DurumRozeti, durumTonu, Kart, Uyari } from '../../components/Arayuz';
import { BuyukEkran } from '../../components/BuyukEkran';
import { Errors, kamusalButtonClass, kamusalInputClass, Shell } from '../../components/Kimlik';
import { type EventRef, formatDate, mediaStatuses, type MediaPost, type Option, PostGrid, visibilities } from '../../components/Sosyal';
import { YuklemeDurumu } from '../../components/YuklemeDurumu';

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
    filters: { tur: string; takim: string; kisi: string; tarih: string };
    live: boolean;
    screen: boolean;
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
        <div className="flex flex-wrap items-end gap-3.5 text-sm">
            <label className="min-w-36 space-y-1.5">
                <span className="text-sm font-medium">Tür</span>
                <select className={kamusalInputClass} value={filters.tur} onChange={(e) => apply('tur', e.target.value)}>
                    <option value="">Tümü</option>
                    <option value="image">Fotoğraf</option>
                    <option value="link">Bağlantı</option>
                </select>
            </label>
            <label className="min-w-44 space-y-1.5">
                <span className="text-sm font-medium">Takım</span>
                <select className={kamusalInputClass} value={filters.takim} onChange={(e) => apply('takim', e.target.value)}>
                    <option value="">Tümü</option>
                    {page.teams.map((team) => <option key={team.id} value={team.id}>{team.name}</option>)}
                </select>
            </label>
            {page.people.length > 0 && (
                <label className="min-w-44 space-y-1.5">
                    <span className="text-sm font-medium">Etiketli kişi</span>
                    <select className={kamusalInputClass} value={filters.kisi} onChange={(e) => apply('kisi', e.target.value)}>
                        <option value="">Tümü</option>
                        {page.people.map((person) => <option key={person.id} value={person.id}>{person.name}</option>)}
                    </select>
                </label>
            )}
            <label className="min-w-40 space-y-1.5">
                <span className="text-sm font-medium">Tarih</span>
                <input
                    className={kamusalInputClass}
                    type="date"
                    defaultValue={filters.tarih}
                    onChange={(e) => {
                        // Yıl elle yazılırken ara değerler (0002, 0020) geçerli tarih sayılır; onlarda istek atılmaz.
                        const value = e.target.value;
                        if (value === '' || value >= '2000') apply('tarih', value);
                    }}
                />
            </label>
        </div>
    );
}

function ShareForm({ page, base }: { page: WallPage; base: string }) {
    const [kind, setKind] = useState<'image' | 'link'>('image');
    return (
        <Kart className="space-y-4" padding="lg">
            <div id="paylas" className="scroll-mt-6 space-y-1">
                <h2 className="font-baslik text-xl font-bold text-gece-murekkep">Paylaş</h2>
                <p className="text-sm text-[rgba(var(--murekkep-rgb),0.76)]">
                    {page.pre_moderation ? 'Paylaşımlar organizatör onayından sonra duvarda görünür.' : 'Paylaşımlar hemen duvarda görünür.'}{' '}
                    Fotoğraflar 1600 piksele küçültülür; konum (EXIF/GPS) ve diğer üst veriler silinir.
                </p>
            </div>
            <Form action={base} method="post" className="space-y-4" resetOnSuccess options={{ preserveScroll: true }}>
                {({ processing, progress }) => (
                    <>
                        <fieldset className="flex flex-wrap gap-4 border-0 bg-transparent p-0 text-sm">
                            <label className="inline-flex items-center gap-2">
                                <input type="radio" name="kind" value="image" checked={kind === 'image'} onChange={() => setKind('image')} />
                                <span>Fotoğraf yükle</span>
                            </label>
                            <label className="inline-flex items-center gap-2">
                                <input type="radio" name="kind" value="link" checked={kind === 'link'} onChange={() => setKind('link')} />
                                <span>Fotoğraf/video bağlantısı</span>
                            </label>
                        </fieldset>
                        {kind === 'image' ? (
                            <label className="block space-y-1.5">
                                <span>Görsel (JPEG veya PNG, en fazla 8 MB)</span>
                                <input className={kamusalInputClass} type="file" name="file" accept="image/jpeg,image/png" required />
                            </label>
                        ) : (
                            <label className="block space-y-1.5">
                                <span>Bağlantı (https://)</span>
                                <input className={kamusalInputClass} type="url" name="link_url" pattern="https://.*" maxLength={2000} required />
                            </label>
                        )}
                        <label className="block space-y-1.5">
                            <span>Açıklama</span>
                            <textarea className={kamusalInputClass} name="caption" maxLength={1000} rows={3} />
                        </label>
                        <div className="flex flex-wrap gap-3">
                            <label className="min-w-44 space-y-1.5">
                                <span>Görünürlük</span>
                                <select className={kamusalInputClass} name="visibility" defaultValue="public">
                                    {Object.entries(visibilities).map(([key, label]) => <option key={key} value={key}>{label}</option>)}
                                </select>
                            </label>
                            {page.postable_teams.length > 0 && (
                                <label className="min-w-44 space-y-1.5">
                                    <span>Takım etiketi</span>
                                    <select className={kamusalInputClass} name="team_id" defaultValue="">
                                        <option value="">Yok</option>
                                        {page.postable_teams.map((team) => <option key={team.id} value={team.id}>{team.name}</option>)}
                                    </select>
                                </label>
                            )}
                        </div>
                        {page.members.length > 0 && (
                            <details className="text-sm">
                                <summary className="cursor-pointer">Kişi etiketle (en fazla 10)</summary>
                                <div className="mt-2.5 grid gap-2 sm:grid-cols-3">
                                    {page.members.map((member) => (
                                        <label key={member.id} className="inline-flex items-center gap-2 font-normal">
                                            <input type="checkbox" name="tags[]" value={member.id} />
                                            <span>{member.name}</span>
                                        </label>
                                    ))}
                                </div>
                            </details>
                        )}
                        <YuklemeDurumu progress={progress} />
                        <button className={kamusalButtonClass} type="submit" disabled={processing}>Paylaş</button>
                    </>
                )}
            </Form>
        </Kart>
    );
}

function MyPosts({ posts, slug, timeZone }: { posts: MediaPost[]; slug: string; timeZone: string }) {
    if (posts.length === 0) return null;
    return (
        <Kart className="space-y-3">
            <h2 className="font-baslik text-lg font-bold text-gece-murekkep">Paylaşımlarım</h2>
            <ul className="divide-y divide-[rgba(var(--murekkep-rgb),0.12)] text-sm">
                {posts.map((post) => (
                    <li key={post.id} className="flex flex-wrap items-center justify-between gap-2 py-2.5 first:pt-0 last:pb-0">
                        <Link className="font-medium text-altin underline hover:text-gece-murekkep" href={`/etkinlikler/${slug}/duvar/${post.id}`}>
                            {post.caption || (post.kind === 'image' ? 'Fotoğraf' : 'Bağlantı')}
                        </Link>
                        <span className="flex flex-wrap items-center gap-2 text-xs text-[rgba(var(--murekkep-rgb),0.74)]">
                            <DurumRozeti ton={durumTonu(post.status)}>{mediaStatuses[post.status]}</DurumRozeti>
                            <span className="font-mono">{formatDate(post.created_at, timeZone)}</span>
                            {post.status_reason && (post.status === 'rejected' || post.status === 'removed') && (
                                <span className="text-hata">· Gerekçe: {post.status_reason}</span>
                            )}
                        </span>
                    </li>
                ))}
            </ul>
        </Kart>
    );
}

export default function Duvar({ page, posts, filters, live, screen }: Props) {
    const { errors } = usePage<{ errors: Partial<Record<string, string | string[]>> }>().props;
    const base = `/etkinlikler/${page.event.slug}/duvar`;
    const realtime = live && canliYayinHazir;
    useWallPolling(`${base}/surum`, realtime ? realtimeSafetyInterval : pollInterval);

    if (screen) return <BuyukEkran event={page.event} posts={posts} geri={base} />;

    return (
        <Shell
            variant="kamusal"
            zone="kamp"
            title="Paylaşım Duvarı"
            sekme={`${page.event.name} — Paylaşım Duvarı`}
            meta={
                <>
                    <Link className="text-altin underline hover:text-gece-murekkep" href={`/${page.event.status === 'archived' ? 'arsiv' : 'etkinlikler'}/${page.event.slug}`}>
                        ← {page.event.name}
                    </Link>
                    <span>·</span>
                    <span role="status" className="font-mono text-[rgba(var(--murekkep-rgb),0.78)]">
                        {realtime ? 'Canlı: yeni onaylanan paylaşımlar anında görünür' : 'Otomatik yenileme: 15 saniyede bir'}
                    </span>
                </>
            }
            actions={
                <div className="flex flex-wrap gap-2">
                    {page.can_post && page.event.status === 'published' && (
                        <a className={dugmeSiniflari('birincil', 'md', '', true)} href="#paylas">Fotoğraf paylaş</a>
                    )}
                    <Link className={dugmeSiniflari('ikincil', 'md', '', true)} href={`/etkinlikler/${page.event.slug}/albumler`}>
                        Albümler
                    </Link>
                    <Link className={dugmeSiniflari('ikincil', 'md', '', true)} href={`${base}?ekran=1`}>
                        Büyük ekran
                    </Link>
                    {page.can_moderate && (
                        <Link className={dugmeSiniflari('ikincil', 'md', '', true)} href={`/yonetim/etkinlikler/${page.event.id}/medya`}>
                            Medya moderasyonu
                        </Link>
                    )}
                </div>
            }
        >
            {!page.sees_event_only && (
                <Uyari ton="bilgi">Yalnız herkese açık ve onaylanmış paylaşımları görüyorsunuz.</Uyari>
            )}
            <Errors errors={errors} />
            <Filters page={page} filters={filters} base={base} />
            {posts.length === 0 ? (
                <BosDurum title={Object.values(filters).some(Boolean) ? 'Bu filtreye uyan paylaşım yok.' : 'Henüz duvarda paylaşım yok.'} />
            ) : (
                <PostGrid posts={posts} slug={page.event.slug} canInteract={page.can_interact} timeZone={page.time_zone} live />
            )}
            {page.can_post && page.event.status === 'published' && <ShareForm page={page} base={base} />}
            <MyPosts posts={page.my_posts} slug={page.event.slug} timeZone={page.time_zone} />
        </Shell>
    );
}
