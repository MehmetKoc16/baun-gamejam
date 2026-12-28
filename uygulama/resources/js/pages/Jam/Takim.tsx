import { Form, Link, usePage } from '@inertiajs/react';
import { dugmeSiniflari, Uyari, type UyariTon } from '../../components/Arayuz';
import { kalanSureMetni, useSunucuSaati } from '../../components/GeriSayim';
import { buttonClass, Errors, inputClass, Shell } from '../../components/Kimlik';
import { OnayDugmesi } from '../../components/OnayDugmesi';

type TeamMember = {
    id: number;
    user_id: number;
    public_name: string;
    category: string;
    game_role: string;
};

type CreativeInputItem = {
    input_type: string;
    position: number;
    input_value: string;
};

type CreativeGroup = {
    user_id: number;
    public_name: string;
    category: string;
    items: CreativeInputItem[];
};

type TeamTask = {
    id: number;
    assignee_user_id: number | null;
    assignee_name: string;
    title: string;
    body: string;
    status: 'open' | 'in_progress' | 'done';
    due_at: string | null;
    created_at: string;
};

type DevlogItem = {
    id: number;
    author_user_id: number;
    author_name: string;
    body: string;
    created_at: string;
};

type SupportRequestItem = {
    id: number;
    title: string;
    body: string;
    status: 'open' | 'assigned' | 'resolved' | 'closed';
    opened_by_name: string;
    assigned_name: string;
    created_at: string;
    resolved_at: string | null;
};

type GameSummary = {
    id: number;
    slug: string;
    status: string;
    version_count: number;
    has_jury_choice: boolean;
};

type Workspace = {
    event: { id: number; slug: string; name: string; event_year: number; status: string };
    time_zone: string;
    rules_text: string;
    jam_starts_at: string;
    effective_submission_deadline: string;
    server_now: string;
    theme: { title: string; description: string; reveal_at: string } | null;
    team: {
        id: number;
        slug: string;
        name: string;
        profile: string;
        repository_url: string;
        has_logo: boolean;
        members: TeamMember[];
    };
    logo_url: string;
    can_edit: boolean;
    is_organizer: boolean;
    is_participant: boolean;
    creative_inputs: CreativeGroup[];
    tasks: TeamTask[];
    devlogs: DevlogItem[];
    support_requests: SupportRequestItem[];
    game_summary: GameSummary | null;
    workspace_allocation: { name: string; location: string; starts_at: string; ends_at: string; capacity: number } | null;
};

const categoryLabels: Record<string, string> = {
    programci: 'Programcı',
    tasarimci: 'Tasarımcı',
    ses: 'Ses',
};

const taskStatusLabels: Record<TeamTask['status'], string> = {
    open: 'Açık',
    in_progress: 'Devam ediyor',
    done: 'Tamamlandı',
};

const supportStatusLabels: Record<SupportRequestItem['status'], string> = {
    open: 'Açık',
    assigned: 'Üstlenildi',
    resolved: 'Çözüldü',
    closed: 'Kapalı',
};

function formatDate(iso: string, timeZone: string): string {
    try {
        return new Intl.DateTimeFormat('tr-TR', { dateStyle: 'long', timeStyle: 'short', timeZone }).format(new Date(iso));
    } catch {
        return iso;
    }
}

// teslimDurumu, takımın teslimde nerede olduğunu ve sıradaki tek işi söyler. Jüri yalnız seçilmiş
// sürümü gördüğü için "teslim edildi ama sürüm seçilmedi" ayrı bir uyarıdır.
function teslimDurumu(game: GameSummary | null, bitti: boolean): { ton: UyariTon; baslik: string; aciklama: string; dugme: string } {
    if (game?.status === 'published') {
        return { ton: 'basari', baslik: 'Oyununuz yayında', aciklama: 'Oyun sayfası ziyaretçilere açık.', dugme: 'Oyunu görüntüle' };
    }
    if (game?.has_jury_choice) {
        return {
            ton: 'basari',
            baslik: 'Teslim tamam',
            aciklama: bitti ? 'Jüriye gidecek sürüm belli.' : 'Jüriye gidecek sürüm seçildi. Süre dolana kadar yeni sürüm teslim edebilirsiniz.',
            dugme: 'Oyunu görüntüle',
        };
    }
    if (game && game.version_count > 0) {
        return {
            ton: 'uyari',
            baslik: 'Jüri sürümü seçilmedi',
            aciklama: bitti
                ? 'Oyun teslim edildi ama jüriye gidecek sürüm seçilmedi. Organizatöre haber verin.'
                : `${game.version_count} sürüm teslim edildi, ama jürinin göreceği sürümü seçmeniz gerekiyor.`,
            dugme: bitti ? 'Oyunu görüntüle' : 'Jüri sürümünü seç',
        };
    }
    if (bitti) {
        return { ton: 'hata', baslik: 'Oyun teslim edilmedi', aciklama: 'Teslim süresi doldu.', dugme: 'Oyun sayfasını aç' };
    }
    return {
        ton: 'uyari',
        baslik: 'Henüz teslim edilmedi',
        aciklama: game ? 'Oyun taslak durumunda. Taslak teslim sayılmaz.' : 'Oyun kaydınızı şimdiden açın; teslimi son dakikaya bırakmayın.',
        dugme: game ? 'Teslime devam et' : 'Oyun sayfasını aç',
    };
}

export default function Takim({ workspace }: { workspace: Workspace }) {
    const { errors } = usePage<{ errors: Partial<Record<string, string | string[]>> }>().props;
    const deadlineMs = new Date(workspace.effective_submission_deadline).getTime();
    const startMs = new Date(workspace.jam_starts_at).getTime();
    const now = useSunucuSaati(workspace.server_now);
    const started = now >= startMs;
    const submission = teslimDurumu(workspace.game_summary, now >= deadlineMs);
    const teamBase = `/etkinlikler/${workspace.event.slug}/takim/${workspace.team.id}`;
    const canWriteTeam = workspace.is_participant && workspace.event.status !== 'archived';

    return (
        <Shell title={`${workspace.team.name} — Takım Çalışma Alanı`}>
            {workspace.workspace_allocation && (
                <p className="break-words text-sm">
                    <strong>{Date.parse(workspace.workspace_allocation.starts_at) <= now ? 'Güncel alan' : 'Sıradaki alan'}</strong>{' '}
                    {workspace.workspace_allocation.name}
                    {workspace.workspace_allocation.location && ` · ${workspace.workspace_allocation.location}`}
                    {' · '}{formatDate(workspace.workspace_allocation.starts_at, workspace.time_zone)}
                    {' – '}{formatDate(workspace.workspace_allocation.ends_at, workspace.time_zone)}
                    {workspace.team.members.length > workspace.workspace_allocation.capacity && <strong className="text-hata"> · Kapasite aşıldı</strong>}
                </p>
            )}
            <div className="flex flex-wrap items-center gap-4 text-sm">
                <Link className="underline" href={`/etkinlikler/${workspace.event.slug}/kamp`}>Eğitim kampı</Link>
                <Link className="underline font-semibold" href={`${teamBase}/oyun`}>Oyun teslimi</Link>
                {workspace.is_participant && (
                    <Link className="underline" href={`/etkinlikler/${workspace.event.slug}/girdilerim`}>Yaratıcı girdilerim</Link>
                )}
                {workspace.is_organizer && (
                    <>
                        <Link className="underline" href={`/yonetim/etkinlikler/${workspace.event.id}/takimlar`}>Takım yönetimi</Link>
                        <Link className="underline" href={`/yonetim/etkinlikler/${workspace.event.id}/izleme`}>Jam izleme</Link>
                    </>
                )}
            </div>

            <Errors errors={errors} />

            <div className="grid gap-4 md:grid-cols-2">
                <section className="space-y-2 rounded-lg border border-cizgi bg-kart p-5">
                    <h2 className="text-base font-semibold">{started ? 'Teslime kalan süre' : 'Yarışmanın başlamasına kalan'}</h2>
                    <p className="font-mono text-3xl font-semibold sm:text-4xl">{kalanSureMetni((started ? deadlineMs : startMs) - now)}</p>
                    <p className="text-sm text-ikincil">
                        {started ? 'Son teslim: ' : 'Başlangıç: '}
                        {formatDate(started ? workspace.effective_submission_deadline : workspace.jam_starts_at, workspace.time_zone)}
                    </p>
                </section>
                <Uyari ton={submission.ton} title={submission.baslik}>
                    <p>{submission.aciklama}</p>
                    <Link className={dugmeSiniflari('birincil', 'md', 'mt-3')} href={`${teamBase}/oyun`}>{submission.dugme}</Link>
                </Uyari>
            </div>

            <section className="rounded-lg border border-cizgi bg-kart p-4 space-y-2">
                <h2 className="text-lg font-semibold">Game Jam Teması</h2>
                {workspace.theme ? (
                    <div className="space-y-2">
                        <h3 className="text-xl font-semibold">{workspace.theme.title}</h3>
                        <p className="whitespace-pre-wrap">{workspace.theme.description}</p>
                    </div>
                ) : (
                    <p className="text-ikincil">Tema henüz açıklanmadı. Belirlenen saatte burada otomatik olarak görünecektir.</p>
                )}
            </section>

            <section className="space-y-3 border-t border-cizgi pt-5">
                <h2 className="text-lg font-semibold">Takım görevleri</h2>
                {canWriteTeam && (
                    <details>
                        <summary>Yeni görev ekle</summary>
                        <Form action={`${teamBase}/gorevler`} method="post" className="max-w-2xl space-y-2 pt-3" resetOnSuccess>
                        {({ processing }) => (
                            <>
                                <label className="block space-y-1">
                                    <span>Başlık</span>
                                    <input className={inputClass} name="title" maxLength={200} required />
                                </label>
                                <label className="block space-y-1">
                                    <span>Açıklama (isteğe bağlı)</span>
                                    <textarea className={inputClass} name="body" rows={2} maxLength={4000} />
                                </label>
                                <label className="block space-y-1">
                                    <span>Atanan üye (isteğe bağlı)</span>
                                    <select className={inputClass} name="assignee_user_id" defaultValue="">
                                        <option value="">Atanmadı</option>
                                        {workspace.team.members.map((m) => (
                                            <option key={m.user_id} value={m.user_id}>{m.public_name}</option>
                                        ))}
                                    </select>
                                </label>
                                <button type="submit" className={buttonClass} disabled={processing}>
                                    {processing ? 'Ekleniyor...' : 'Görev ekle'}
                                </button>
                            </>
                        )}
                    </Form>
                    </details>
                )}
                {workspace.tasks.length === 0 ? (
                    <p className="text-sm text-ikincil">Henüz görev eklenmemiş.</p>
                ) : (
                    <ul className="divide-y divide-cizgi">
                        {workspace.tasks.map((t) => (
                            <li key={t.id} className="flex flex-wrap items-center justify-between gap-3 py-3">
                                <div className="space-y-1">
                                    <p className="font-medium">
                                        {t.title} <span className="text-xs rounded bg-zemin-ikincil px-2 py-0.5">{taskStatusLabels[t.status]}</span>
                                    </p>
                                    {t.body && <p className="text-sm text-ikincil whitespace-pre-wrap">{t.body}</p>}
                                    <p className="text-xs text-ikincil">
                                        {t.assignee_name ? `Atanan: ${t.assignee_name}` : 'Atanmadı'}
                                    </p>
                                </div>
                                {canWriteTeam && (
                                    <Form action={`${teamBase}/gorevler/${t.id}/durum`} method="post" className="flex flex-wrap items-center gap-2">
                                        {({ processing }) => (
                                            <>
                                                <input type="hidden" name="update_assignee" value="true" />
                                                <select className={`${inputClass} sm:w-auto`} aria-label={`${t.title}: atanan üye`} name="assignee_user_id" defaultValue={t.assignee_user_id ?? ''}>
                                                    <option value="">Atanmadı</option>
                                                    {workspace.team.members.map((m) => (
                                                        <option key={m.user_id} value={m.user_id}>{m.public_name}</option>
                                                    ))}
                                                </select>
                                                <select className={`${inputClass} sm:w-auto`} aria-label={`${t.title}: durum`} name="status" defaultValue={t.status}>
                                                    <option value="open">Açık</option>
                                                    <option value="in_progress">Devam ediyor</option>
                                                    <option value="done">Tamamlandı</option>
                                                </select>
                                                <button type="submit" className={buttonClass} disabled={processing}>Kaydet</button>
                                            </>
                                        )}
                                    </Form>
                                )}
                            </li>
                        ))}
                    </ul>
                )}
            </section>

            <section className="space-y-3 border-t border-cizgi pt-5">
                <h2 className="text-lg font-semibold">Devlog</h2>
                {canWriteTeam && (
                    <Form action={`${teamBase}/devlog`} method="post" className="max-w-2xl space-y-2 rounded-lg border border-cizgi bg-kart p-4" resetOnSuccess>
                        {({ processing }) => (
                            <>
                                <label className="block space-y-1">
                                    <span>Geliştirme notu</span>
                                    <textarea className={inputClass} name="body" rows={3} maxLength={5000} required />
                                </label>
                                <button type="submit" className={buttonClass} disabled={processing}>
                                    {processing ? 'Kaydediliyor...' : 'Devlog ekle'}
                                </button>
                            </>
                        )}
                    </Form>
                )}
                {workspace.devlogs.length === 0 ? (
                    <p className="text-sm text-ikincil">Henüz devlog girişi yok.</p>
                ) : (
                    <ul className="space-y-3">
                        {workspace.devlogs.map((d) => (
                            <li key={d.id} className="rounded-lg border border-cizgi bg-kart p-3 space-y-1">
                                <p className="text-xs text-ikincil">
                                    {d.author_name} · {formatDate(d.created_at, workspace.time_zone)}
                                </p>
                                <p className="whitespace-pre-wrap text-sm">{d.body}</p>
                            </li>
                        ))}
                    </ul>
                )}
            </section>

            <section className="space-y-3 border-t border-cizgi pt-5">
                <h2 className="text-lg font-semibold">Eğitmen destek talepleri</h2>
                {canWriteTeam && (
                    <details>
                        <summary>Destek talebi aç</summary>
                        <Form action={`${teamBase}/destek`} method="post" className="max-w-2xl space-y-2 pt-3" resetOnSuccess>
                        {({ processing }) => (
                            <>
                                <label className="block space-y-1">
                                    <span>Konu</span>
                                    <input className={inputClass} name="title" maxLength={200} required />
                                </label>
                                <label className="block space-y-1">
                                    <span>Sorun / ihtiyaç açıklaması</span>
                                    <textarea className={inputClass} name="body" rows={3} maxLength={4000} required />
                                </label>
                                <button type="submit" className={buttonClass} disabled={processing}>
                                    {processing ? 'Gönderiliyor...' : 'Talep aç'}
                                </button>
                            </>
                        )}
                    </Form>
                    </details>
                )}
                {workspace.support_requests.length === 0 ? (
                    <p className="text-sm text-ikincil">Henüz destek talebi açılmamış.</p>
                ) : (
                    <ul className="space-y-2">
                        {workspace.support_requests.map((sr) => (
                            <li key={sr.id} className="rounded-lg border border-cizgi bg-kart p-3 space-y-1 text-sm">
                                <div className="flex flex-wrap items-center justify-between gap-2">
                                    <span className="font-medium">{sr.title}</span>
                                    <span className="rounded bg-zemin-ikincil px-2 py-0.5 text-xs">{supportStatusLabels[sr.status]}</span>
                                </div>
                                <p className="whitespace-pre-wrap text-ikincil">{sr.body}</p>
                                <p className="text-xs text-ikincil">
                                    Açan: {sr.opened_by_name}
                                    {sr.assigned_name ? ` · Üstlenen: ${sr.assigned_name}` : ''}
                                    {sr.resolved_at ? ` · Çözüldü: ${formatDate(sr.resolved_at, workspace.time_zone)}` : ''}
                                </p>
                            </li>
                        ))}
                    </ul>
                )}
            </section>

            <section className="space-y-3 border-t border-cizgi pt-5">
                <h2 className="text-lg font-semibold">Takımın yaratıcı girdileri</h2>
                <div className="space-y-4">
                    {workspace.creative_inputs.map((group) => (
                        <div key={group.user_id} className="rounded-lg border border-cizgi bg-kart p-3 space-y-2">
                            <p className="font-medium">
                                {group.public_name} <span className="text-sm text-ikincil">({categoryLabels[group.category] ?? group.category})</span>
                            </p>
                            {group.items.length === 0 ? (
                                <p className="text-sm text-ikincil">Henüz yaratıcı girdi girilmemiş.</p>
                            ) : (
                                <ul className="space-y-1 text-sm">
                                    {group.items.map((it) => (
                                        <li key={`${it.input_type}-${it.position}`} className="flex items-center gap-2">
                                            <span className="font-medium">{it.input_type} #{it.position}:</span>
                                            {(it.input_type === 'renk' || it.input_type.startsWith('renk_')) && /^#[0-9A-Fa-f]{6}$/.test(it.input_value) && (
                                                <span className="inline-block h-4 w-4 rounded border border-cizgi-koyu" style={{ backgroundColor: it.input_value }} />
                                            )}
                                            <span>{it.input_value}</span>
                                        </li>
                                    ))}
                                </ul>
                            )}
                        </div>
                    ))}
                </div>
            </section>

            <section className="space-y-3 border-t border-cizgi pt-5">
                <h2 className="text-lg font-semibold">Takım üyeleri</h2>
                <ul className="divide-y divide-cizgi">
                    {workspace.team.members.map((m) => (
                        <li key={m.id} className="flex items-center justify-between py-2">
                            <span className="font-medium">{m.public_name}</span>
                            <span className="text-sm text-ikincil">{categoryLabels[m.category] ?? m.category}</span>
                        </li>
                    ))}
                </ul>
            </section>

            <section className="space-y-3 border-t border-cizgi pt-5">
                <div className="flex flex-wrap items-center gap-4">
                    {workspace.logo_url && (
                        <img src={workspace.logo_url} alt={`${workspace.team.name} logosu`} className="h-16 w-16 rounded border border-cizgi object-cover" />
                    )}
                    <div>
                        <h2 className="text-lg font-semibold">{workspace.team.name}</h2>
                        {workspace.team.profile && <p className="whitespace-pre-wrap text-sm text-ikincil">{workspace.team.profile}</p>}
                        {workspace.team.repository_url && (
                            <p className="text-sm">
                                GitHub deposu: <a className="underline" href={workspace.team.repository_url} target="_blank" rel="noreferrer">{workspace.team.repository_url}</a>
                            </p>
                        )}
                    </div>
                </div>

                {workspace.can_edit && (
                    <details>
                        <summary>Takım profilini düzenle</summary>
                    <Form
                        action={teamBase}
                        method="post"
                        encType="multipart/form-data"
                        className="max-w-2xl space-y-3 pt-3"
                    >
                        {({ processing }) => (
                            <>
                                <label className="block space-y-1">
                                    <span>Takım adı</span>
                                    <input className={inputClass} name="name" defaultValue={workspace.team.name} maxLength={120} required />
                                </label>
                                <label className="block space-y-1">
                                    <span>Takım profili / açıklaması</span>
                                    <textarea className={inputClass} name="profile" rows={3} defaultValue={workspace.team.profile} maxLength={4000} />
                                </label>
                                <label className="block space-y-1">
                                    <span>GitHub depo bağlantısı (yalnız https://github.com/sahip/depo)</span>
                                    <input className={inputClass} name="repository_url" type="url" placeholder="https://github.com/sahip/depo" defaultValue={workspace.team.repository_url} maxLength={500} />
                                </label>
                                <label className="block space-y-1">
                                    <span>Takım logosu (PNG/JPEG, en fazla 2 MB, isteğe bağlı)</span>
                                    <input className={inputClass} name="logo" type="file" accept="image/png,image/jpeg" />
                                </label>
                                <button type="submit" className={buttonClass} disabled={processing}>
                                    {processing ? 'Kaydediliyor...' : 'Profili güncelle'}
                                </button>
                            </>
                        )}
                    </Form>
                    </details>
                )}
            </section>

            {workspace.rules_text && (
                <section className="space-y-2 border-t border-cizgi pt-5">
                    <h2 className="text-lg font-semibold">Etkinlik kuralları</h2>
                    <p className="whitespace-pre-wrap text-sm">{workspace.rules_text}</p>
                </section>
            )}

            {workspace.is_participant && workspace.event.status !== 'archived' && (
                <details>
                    <summary>Etkinlikten ayrıl</summary>
                    <p className="py-3 text-sm text-ikincil">
                        Etkinlikten ayrıldığınızda takım üyeliğiniz sonlanır ve bu çalışma alanına erişiminiz anında kapatılır.
                    </p>
                    <Form action={`/etkinlikler/${workspace.event.slug}/ayril`} method="post" className="max-w-lg space-y-2">
                        {({ processing }) => (
                            <>
                                <input className={inputClass} name="reason" aria-label="Ayrılma gerekçesi" placeholder="Ayrılma gerekçeniz (isteğe bağlı)" maxLength={500} />
                                <OnayDugmesi disabled={processing} baslik="Etkinlikten ayrılmak istiyor musunuz?" aciklama="Takım alanına erişiminiz hemen kapanır ve kendiniz geri dönemezsiniz." onayMetni="Etkinlikten ayrıl">Etkinlikten ayrıl</OnayDugmesi>
                            </>
                        )}
                    </Form>
                </details>
            )}
        </Shell>
    );
}
