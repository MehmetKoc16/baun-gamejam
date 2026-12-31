import { Form, Link, usePage } from '@inertiajs/react';
import { useState } from 'react';
import { Uyari } from '../../components/Arayuz';
import { buttonClass, Errors, inputClass, Shell } from '../../components/Kimlik';
import { OnayDugmesi } from '../../components/OnayDugmesi';
import { YuklemeDurumu } from '../../components/YuklemeDurumu';

type TeamMember = {
    user_id: number;
    public_name: string;
    category: string;
};

type GameCredit = {
    user_id: number;
    public_name: string;
    role: string;
};

type GameAsset = {
    id: number;
    asset_type: string;
    position: number;
    original_filename: string;
    mime_type: string;
    size_bytes: number;
    url: string;
};

type GameVersion = {
    id: number;
    version_no: number;
    submitted_by_name: string;
    submitted_at: string | null;
    is_jury_submission: boolean;
    title: string;
    description: string;
    genre: string;
    engine: string;
    technologies: string[];
    repository_url: string;
    download_url: string;
    video_url: string;
    play_instructions: string;
    credits: GameCredit[];
    has_html5: boolean;
    html5_play_url: string;
    assets: GameAsset[];
};

type PageData = {
    event: { id: number; slug: string; name: string; status: string };
    time_zone: string;
    team_id: number;
    team_name: string;
    team_repository_url: string;
    members: TeamMember[];
    game_id: number | null;
    game_slug: string;
    game_status: string;
    public_url: string;
    effective_submission_deadline: string;
    can_submit: boolean;
    can_select_jury: boolean;
    is_participant: boolean;
    is_organizer: boolean;
    draft: GameVersion | null;
    versions: GameVersion[];
};

const assetTypeLabels: Record<string, string> = {
    cover: 'Kapak görseli (PNG/JPEG, ≤2 MB)',
    screenshot: 'Ekran görüntüsü (PNG/JPEG, ≤2 MB)',
    source: 'Kaynak kod (.zip, ≤15 MB)',
    build: 'Oyun derlemesi (.zip, ≤15 MB)',
    html5: 'HTML5 web paketi (.zip, kökte index.html, ≤15 MB)',
};

const dosyaAdlari: Record<string, string> = {
    cover: 'Kapak', screenshot: 'Ekran görüntüsü', source: 'Kaynak kod', build: 'Oyun derlemesi', html5: 'Web oyunu',
};

function formatDate(iso: string, timeZone: string): string {
    try {
        return new Intl.DateTimeFormat('tr-TR', { dateStyle: 'long', timeStyle: 'short', timeZone }).format(new Date(iso));
    } catch {
        return iso;
    }
}

export default function Oyun({ page, jury_feedback }: {
    page: PageData; jury_feedback: { criterion: string; feedback: string }[];
}) {
    const { errors } = usePage<{ errors: Partial<Record<string, string | string[]>> }>().props;
    const base = `/etkinlikler/${page.event.slug}/takim/${page.team_id}/oyun`;

    const initialRoles: Record<number, string> = {};
    for (const m of page.members) {
        const existing = page.draft?.credits.find((c) => c.user_id === m.user_id);
        initialRoles[m.user_id] = existing?.role ?? '';
    }
    const [memberRoles, setMemberRoles] = useState<Record<number, string>>(initialRoles);
    const creditsJSON = JSON.stringify(
        page.members.map((m) => ({ user_id: m.user_id, role: memberRoles[m.user_id] ?? '' })),
    );

    // Sunucudaki teslim koşulunun aynısı; asıl denetim SubmitGameVersion içindedir.
    const playable = Boolean(page.draft && (page.draft.download_url || page.draft.assets.some((a) => a.asset_type === 'build' || a.asset_type === 'html5')));
    const juryVersion = page.versions.find((v) => v.is_jury_submission);
    const latestNo = Math.max(0, ...page.versions.map((v) => v.version_no));
    const durum = page.game_status === 'published' ? 'Yayında'
        : juryVersion ? `Teslim edildi, jüri v${juryVersion.version_no} sürümünü görecek`
        : latestNo ? 'Teslim edildi, jüri sürümü seçilmedi'
        : page.game_id ? 'Taslak, henüz teslim edilmedi' : 'Henüz taslak oluşturulmadı';

    return (
        <Shell title="Oyun teslimi" sekme={`${page.team_name} — Oyun teslimi`}
            meta={<Link href={`/etkinlikler/${page.event.slug}/takim/${page.team_id}`}>← {page.team_name}</Link>}>
            {jury_feedback.length > 0 && (
                <section className="space-y-2 rounded-lg border border-cizgi bg-kart p-4">
                    <h2 className="font-semibold">Jüri geri bildirimleri</h2>
                    <ul className="space-y-3">{jury_feedback.map((item, index) => (
                        <li key={index}><h3 className="text-sm font-medium">{item.criterion}</h3>
                            <p className="whitespace-pre-wrap">{item.feedback}</p>
                        </li>
                    ))}</ul>
                </section>
            )}
            <div className="flex flex-wrap items-center gap-4 text-sm">
                <Link className="underline" href={`/etkinlikler/${page.event.slug}/takim/${page.team_id}`}>Takım çalışma alanı</Link>
                {page.public_url && (
                    <Link className="underline font-semibold" href={page.public_url}>Kalıcı oyun sayfası</Link>
                )}
            </div>

            <Errors errors={errors} />

            <section className="rounded-lg border border-cizgi bg-kart p-4 text-sm space-y-1">
                <p>Teslim son tarihi: <strong>{formatDate(page.effective_submission_deadline, page.time_zone)}</strong></p>
                <p>Durum: <strong>{durum}</strong></p>
                {!page.can_submit && page.is_participant && (
                    <p className="text-hata">Teslim penceresi şu anda kapalı (son tarih geçmiş veya etkinlik teslim için açık değil).</p>
                )}
            </section>

            {page.is_participant && (
                <section className="space-y-4 border-t border-cizgi pt-5">
                    <h2 className="text-lg font-semibold">
                        {page.draft ? `Aktif taslak (Sürüm v${page.draft.version_no})` : 'Yeni sürüm taslağı oluştur'}
                    </h2>
                    <Form action={base} method="post" className="max-w-3xl space-y-3 rounded-lg border border-cizgi bg-kart p-4">
                        {({ processing }) => (
                            <fieldset className="space-y-3" disabled={!page.can_select_jury}>
                                <input type="hidden" name="credits_json" value={creditsJSON} />
                                <label className="block space-y-1">
                                    <span>Oyun başlığı</span>
                                    <input className={inputClass} name="title" defaultValue={page.draft?.title ?? ''} maxLength={150} required />
                                </label>
                                <label className="block space-y-1">
                                    <span>Açıklama</span>
                                    <textarea className={inputClass} name="description" rows={4} defaultValue={page.draft?.description ?? ''} maxLength={8000} />
                                </label>
                                <div className="grid gap-3 sm:grid-cols-2">
                                    <label className="block space-y-1">
                                        <span>Tür</span>
                                        <input className={inputClass} name="genre" defaultValue={page.draft?.genre ?? ''} maxLength={80} />
                                    </label>
                                    <label className="block space-y-1">
                                        <span>Oyun motoru</span>
                                        <input className={inputClass} name="engine" defaultValue={page.draft?.engine ?? ''} maxLength={80} />
                                    </label>
                                </div>
                                <label className="block space-y-1">
                                    <span>Teknolojiler (virgülle ayırın)</span>
                                    <input className={inputClass} name="technologies" defaultValue={(page.draft?.technologies ?? []).join(', ')} placeholder="Godot, C#, Pixel Art" />
                                </label>
                                <label className="block space-y-1">
                                    <span>GitHub deposu (yalnız https://github.com/sahip/depo)</span>
                                    <input className={inputClass} name="repository_url" type="url" defaultValue={page.draft?.repository_url || page.team_repository_url} placeholder="https://github.com/sahip/depo" maxLength={500} />
                                </label>
                                <div className="grid gap-3 sm:grid-cols-2">
                                    <label className="block space-y-1">
                                        <span>İndirme bağlantısı (http/https)</span>
                                        <input className={inputClass} name="download_url" type="url" defaultValue={page.draft?.download_url ?? ''} maxLength={2000} />
                                    </label>
                                    <label className="block space-y-1">
                                        <span>Video bağlantısı (http/https)</span>
                                        <input className={inputClass} name="video_url" type="url" defaultValue={page.draft?.video_url ?? ''} maxLength={2000} />
                                    </label>
                                </div>
                                <label className="block space-y-1">
                                    <span>Oynanış talimatları</span>
                                    <textarea className={inputClass} name="play_instructions" rows={3} defaultValue={page.draft?.play_instructions ?? ''} maxLength={4000} />
                                </label>
                                <div className="space-y-2">
                                    <p className="font-medium text-sm">Takım üyeleri ve görevleri</p>
                                    {page.members.map((m) => (
                                        <label key={m.user_id} className="grid items-center gap-2 sm:grid-cols-2 text-sm">
                                            <span>{m.public_name}</span>
                                            <input
                                                className={inputClass}
                                                value={memberRoles[m.user_id] ?? ''}
                                                onChange={(e) => setMemberRoles((prev) => ({ ...prev, [m.user_id]: e.target.value }))}
                                                placeholder="Ör. Oynanış Programcısı / 2D Sanatçı"
                                                maxLength={120}
                                            />
                                        </label>
                                    ))}
                                </div>
                                <button type="submit" className={buttonClass} disabled={processing}>
                                    {processing ? 'Kaydediliyor...' : 'Taslağı kaydet'}
                                </button>
                            </fieldset>
                        )}
                    </Form>

                    {page.draft && (
                        <div className="space-y-4 rounded-lg border border-cizgi bg-kart p-4 max-w-3xl">
                            <h3 className="font-semibold">Taslak dosyaları</h3>
                            <Form action={`${base}/dosyalar`} method="post" encType="multipart/form-data" className="flex flex-wrap items-end gap-3">
                                {({ processing, progress }) => (
                                    <>
                                        <label className="block space-y-1">
                                            <span>Dosya türü</span>
                                            <select className={inputClass} name="asset_type" defaultValue="cover">
                                                {Object.entries(assetTypeLabels).map(([k, label]) => (
                                                    <option key={k} value={k}>{label}</option>
                                                ))}
                                            </select>
                                        </label>
                                        <label className="block space-y-1">
                                            <span>Dosya</span>
                                            <input className={inputClass} name="file" type="file" required />
                                        </label>
                                        <button type="submit" className={buttonClass} disabled={processing}>
                                            {processing ? 'Yükleniyor...' : 'Yükle'}
                                        </button>
                                        <YuklemeDurumu progress={progress} />
                                    </>
                                )}
                            </Form>

                            {page.draft.assets.length > 0 && (
                                <ul className="divide-y divide-cizgi text-sm">
                                    {page.draft.assets.map((a) => (
                                        <li key={a.id} className="flex flex-wrap items-center justify-between gap-2 py-2">
                                            <span>
                                                <strong>{dosyaAdlari[a.asset_type] ?? a.asset_type}</strong> · <a className="underline" href={a.url}>{a.original_filename || `dosya-${a.id}`}</a>
                                            </span>
                                            <Form action={`${base}/dosyalar/${a.id}`} method="delete">
                                                {({ processing }) => (
                                                    <button type="submit" className="text-hata underline text-xs" disabled={processing}>Kaldır</button>
                                                )}
                                            </Form>
                                        </li>
                                    ))}
                                </ul>
                            )}

                            {page.draft.has_html5 && page.draft.html5_play_url && (
                                <div className="space-y-2">
                                    <p className="text-sm font-medium">HTML5 önizleme (izole sandbox)</p>
                                    <iframe
                                        src={page.draft.html5_play_url}
                                        title={`${page.draft.title} önizleme`}
                                        sandbox="allow-scripts allow-pointer-lock"
                                        referrerPolicy="no-referrer"
                                        className="h-96 w-full rounded border border-cizgi bg-black"
                                    />
                                </div>
                            )}

                            {page.can_submit && (
                                <Form action={`${base}/teslim`} method="post" className="space-y-3 border-t border-cizgi pt-3">
                                    {({ processing }) => (
                                        <>
                                        {!playable && (
                                            <Uyari ton="uyari" title="Oyun dosyası eksik">
                                                Teslim için yukarıdan “Oyun derlemesi” ya da “HTML5 web paketi” yükleyin; dosya büyükse indirme
                                                bağlantısını yazıp taslağı kaydedin.
                                            </Uyari>
                                        )}
                                        <OnayDugmesi disabled={processing || !playable} tehlike={false} className="rounded bg-basari px-4 py-2 text-sm font-medium text-white disabled:opacity-50" baslik={`v${page.draft?.version_no} teslim edilsin mi?`} aciklama="Teslim edilen sürüm değiştirilemez. Süre dolana kadar yeni bir sürüm hazırlayıp yeniden teslim edebilirsiniz." onayMetni="Teslim et">{processing ? 'Teslim ediliyor...' : `Sürüm v${page.draft?.version_no} olarak teslim et`}</OnayDugmesi>
                                        </>
                                    )}
                                </Form>
                            )}
                        </div>
                    )}
                </section>
            )}

            <section className="space-y-3 border-t border-cizgi pt-5">
                <h2 className="text-lg font-semibold">Teslim geçmişi</h2>
                {juryVersion && latestNo > juryVersion.version_no && page.can_select_jury && (
                    <Uyari ton="uyari" title={`Jüri v${juryVersion.version_no} sürümünü görecek`}>
                        Daha yeni bir sürüm teslim ettiniz. Jürinin onu görmesini istiyorsanız aşağıdan “Jüri sürümü seç” düğmesine basın.
                    </Uyari>
                )}
                {page.versions.length === 0 ? (
                    <p className="text-sm text-ikincil">Henüz teslim edilmiş sürüm bulunmuyor.</p>
                ) : (
                    <ul className="space-y-3">
                        {page.versions.map((v) => (
                            <li key={v.id} className="rounded-lg border border-cizgi bg-kart p-4 space-y-2">
                                <div className="flex flex-wrap items-center justify-between gap-2">
                                    <div>
                                        <span className="font-semibold">v{v.version_no} — {v.title}</span>
                                        {v.is_jury_submission && (
                                            <span className="ml-2 rounded bg-basari-zemin px-2 py-0.5 text-xs font-medium text-basari">Jüri sürümü</span>
                                        )}
                                    </div>
                                    {page.can_select_jury && !v.is_jury_submission && (
                                        <Form action={`${base}/surumler/${v.id}/juri`} method="post">
                                            {({ processing }) => (
                                                <button type="submit" className={buttonClass} disabled={processing}>
                                                    Jüri sürümü seç
                                                </button>
                                            )}
                                        </Form>
                                    )}
                                </div>
                                <p className="text-xs text-ikincil">
                                    Teslim eden: {v.submitted_by_name}
                                    {v.submitted_at ? ` · ${formatDate(v.submitted_at, page.time_zone)}` : ''}
                                </p>
                                {v.assets.length > 0 && (
                                    <div className="flex flex-wrap gap-3 text-xs">
                                        {v.assets.map((a) => (
                                            <a key={a.id} className="underline" href={a.url}>{dosyaAdlari[a.asset_type] ?? a.asset_type}: {a.original_filename || `#${a.id}`}</a>
                                        ))}
                                    </div>
                                )}
                            </li>
                        ))}
                    </ul>
                )}
            </section>
        </Shell>
    );
}
