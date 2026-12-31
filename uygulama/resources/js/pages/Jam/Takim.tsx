import { Form, Link, usePage } from '@inertiajs/react';
import { dugmeSiniflari, type UyariTon } from '../../components/Arayuz';
import { kategoriAdlari } from '../../components/Etkinlik';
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

const panoSutunlari: { status: TeamTask['status']; label: string; cizgi: string; bos: string }[] = [
    { status: 'open', label: 'Açık', cizgi: 'border-vurgu', bos: 'Bekleyen görev yok.' },
    { status: 'in_progress', label: 'Devam ediyor', cizgi: 'border-altin', bos: 'Üzerinde çalışılan görev yok.' },
    { status: 'done', label: 'Tamamlandı', cizgi: 'border-basari', bos: 'Henüz biten görev yok.' },
];

const teslimRengi: Record<UyariTon, string> = { basari: 'text-basari', uyari: 'text-uyari', hata: 'text-hata', bilgi: 'text-bilgi' };

const renkGirdisi = (it: CreativeInputItem) => (it.input_type === 'renk' || it.input_type.startsWith('renk_')) && /^#[0-9A-Fa-f]{6}$/.test(it.input_value);

// Seçilen rengin üstünde okunan yazı rengi.
function ustRenk(hex: string): string {
    const [k, y, m] = [1, 3, 5].map((i) => parseInt(hex.slice(i, i + 2), 16));
    return k * 0.299 + y * 0.587 + m * 0.114 > 140 ? '#101622' : '#ffffff';
}

function basHarfler(ad: string): string {
    const parcalar = ad.trim().split(/\s+/);
    return [parcalar[0], parcalar.length > 1 ? parcalar[parcalar.length - 1] : ''].map((p) => p.charAt(0).toLocaleUpperCase('tr')).join('');
}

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
    // Üyenin yaratıcı girdisinde seçtiği renk, takım sayfasında onun rengidir.
    const uyeRengi = new Map(workspace.creative_inputs.map((g) => [g.user_id, g.items.find(renkGirdisi)?.input_value]));
    const alan = workspace.workspace_allocation;
    const baglantilar = [
        { href: `${teamBase}/oyun`, label: 'Oyun teslimi' },
        { href: `/etkinlikler/${workspace.event.slug}/kamp`, label: 'Eğitim kampı' },
        ...(workspace.is_participant ? [{ href: `/etkinlikler/${workspace.event.slug}/girdilerim`, label: 'Yaratıcı girdilerim' }] : []),
        ...(workspace.is_organizer
            ? [
                  { href: `/yonetim/etkinlikler/${workspace.event.id}/takimlar`, label: 'Takım yönetimi' },
                  { href: `/yonetim/etkinlikler/${workspace.event.id}/izleme`, label: 'Jam izleme' },
              ]
            : []),
    ];

    return (
        <Shell
            zone="volkan"
            boy="buyuk"
            title={workspace.team.name}
            sekme={`${workspace.team.name} — Takım Çalışma Alanı`}
            meta={<Link href={`/etkinlikler/${workspace.event.slug}`}>← {workspace.event.name}</Link>}
            description={
                workspace.theme ? (
                    <p className="wrap-anywhere">Tema: <strong>{workspace.theme.title}</strong>. {workspace.theme.description}</p>
                ) : (
                    'Tema henüz açıklanmadı. Saati gelince burada görünecek.'
                )
            }
            actions={
                <>
                    <Link className={dugmeSiniflari('birincil', 'lg', '', true)} href={`${teamBase}/oyun`}>{submission.dugme}</Link>
                    <p role="status" className="max-w-64 leading-snug">
                        <span className={`block font-semibold ${teslimRengi[submission.ton]}`}>{submission.baslik}</span>
                        <span className="text-sm">{submission.aciklama}</span>
                    </p>
                </>
            }
            altBilgi={
                <ul aria-label="Takım üyeleri" className="mt-7 flex flex-wrap gap-x-5 gap-y-3">
                    {workspace.team.members.map((m) => {
                        const renk = uyeRengi.get(m.user_id);
                        return (
                            <li key={m.id} className="flex items-center gap-2.5 text-sm leading-tight">
                                <span
                                    aria-hidden="true"
                                    className="grid size-10 shrink-0 place-items-center rounded-full bg-zemin-ikincil font-baslik font-bold"
                                    style={renk ? { backgroundColor: renk, color: ustRenk(renk) } : undefined}
                                >
                                    {basHarfler(m.public_name)}
                                </span>
                                <span>
                                    <span className="block font-semibold">{m.public_name}</span>
                                    {kategoriAdlari[m.category] ?? m.category}
                                </span>
                            </li>
                        );
                    })}
                </ul>
            }
            kose={
                <div className="md:text-right">
                    <p role="timer" className="font-mono text-[clamp(1.9rem,4vw,3.2rem)] font-semibold leading-tight tabular-nums [text-shadow:0_0_24px_var(--color-zemin)]">
                        {kalanSureMetni((started ? deadlineMs : startMs) - now)}
                    </p>
                    <p className="text-sm">
                        {started ? 'Teslime kalan süre, son tarih ' : 'Yarışmanın başlamasına kalan, başlangıç '}
                        {formatDate(started ? workspace.effective_submission_deadline : workspace.jam_starts_at, workspace.time_zone)}
                    </p>
                </div>
            }
        >
            <nav aria-label="Takım sayfaları" className="flex flex-wrap gap-x-7 border-b border-cizgi text-sm font-semibold">
                {baglantilar.map(({ href, label }) => (
                    <Link key={href} className="inline-flex min-h-12 items-center text-murekkep no-underline hover:text-vurgu-koyu" href={href}>{label}</Link>
                ))}
            </nav>
            {alan && (
                <p className="wrap-anywhere">
                    <strong>{Date.parse(alan.starts_at) <= now ? 'Şu an yeriniz:' : 'Sıradaki yeriniz:'}</strong> {alan.name}
                    {alan.location && `, ${alan.location}`}
                    <span className="text-ikincil"> ({formatDate(alan.starts_at, workspace.time_zone)} – {formatDate(alan.ends_at, workspace.time_zone)})</span>
                    {workspace.team.members.length > alan.capacity && <strong className="text-hata"> Kapasite aşıldı.</strong>}
                </p>
            )}

            <Errors errors={errors} />

            <section className="space-y-5 pt-2">
                <h2 className="text-2xl">Takım görevleri</h2>
                {canWriteTeam && (
                    <details className="dugme-katlanir">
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
                <div className="grid gap-x-5 gap-y-8 md:grid-cols-3">
                    {panoSutunlari.map((sutun) => {
                        const gorevler = workspace.tasks.filter((t) => t.status === sutun.status);
                        return (
                            <div key={sutun.status} className={`border-t-[3px] pt-3.5 ${sutun.cizgi}`}>
                                <h3 className="flex justify-between">{sutun.label} <span className="font-normal text-ikincil">{gorevler.length}</span></h3>
                                {gorevler.length === 0 && <p className="mt-3 text-sm text-ikincil">{sutun.bos}</p>}
                                <ul className="mt-3 space-y-3">
                                    {gorevler.map((t) => (
                                        <li key={t.id} className="space-y-1.5 rounded-xl bg-kart p-4">
                                            <p className="font-semibold wrap-anywhere">{t.title}</p>
                                            {t.body && <p className="whitespace-pre-wrap text-sm text-ikincil wrap-anywhere">{t.body}</p>}
                                            <p className="text-sm">{t.assignee_name || 'Kimseye atanmadı'}</p>
                                            {canWriteTeam && (
                                                <details className="border-0 bg-transparent p-0">
                                                    <summary className="min-h-8 text-sm text-vurgu-koyu">Değiştir</summary>
                                                    <Form action={`${teamBase}/gorevler/${t.id}/durum`} method="post" className="space-y-2.5 pt-2">
                                                        {({ processing }) => (
                                                            <>
                                                                <input type="hidden" name="update_assignee" value="true" />
                                                                <select className={inputClass} aria-label={`${t.title}: durum`} name="status" defaultValue={t.status}>
                                                                    {panoSutunlari.map((s) => <option key={s.status} value={s.status}>{s.label}</option>)}
                                                                </select>
                                                                <select className={inputClass} aria-label={`${t.title}: atanan üye`} name="assignee_user_id" defaultValue={t.assignee_user_id ?? ''}>
                                                                    <option value="">Atanmadı</option>
                                                                    {workspace.team.members.map((m) => (
                                                                        <option key={m.user_id} value={m.user_id}>{m.public_name}</option>
                                                                    ))}
                                                                </select>
                                                                <button type="submit" className={buttonClass} disabled={processing}>Kaydet</button>
                                                            </>
                                                        )}
                                                    </Form>
                                                </details>
                                            )}
                                        </li>
                                    ))}
                                </ul>
                            </div>
                        );
                    })}
                </div>
            </section>

            <div className="grid gap-12 pt-8 lg:grid-cols-[1.7fr_1fr] lg:gap-16">
                <section className="min-w-0 space-y-5">
                    <h2 className="text-2xl">Devlog</h2>
                    {canWriteTeam && (
                        <details className="dugme-katlanir">
                            <summary>Not ekle</summary>
                            <Form action={`${teamBase}/devlog`} method="post" className="max-w-2xl space-y-3 pt-4" resetOnSuccess>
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
                        </details>
                    )}
                    {workspace.devlogs.length === 0 ? (
                        <p className="text-ikincil">Henüz devlog girişi yok.</p>
                    ) : (
                        <ol className="ml-1.5 space-y-6 border-l-2 border-cizgi pl-6">
                            {workspace.devlogs.map((d) => (
                                <li key={d.id} className="relative before:absolute before:-left-[1.9375rem] before:top-2 before:size-3 before:rounded-full before:bg-altin">
                                    <p><span className="font-semibold">{d.author_name}</span> <span className="text-sm text-ikincil">{formatDate(d.created_at, workspace.time_zone)}</span></p>
                                    <p className="whitespace-pre-wrap leading-relaxed wrap-anywhere">{d.body}</p>
                                </li>
                            ))}
                        </ol>
                    )}
                </section>

                <aside className="min-w-0 space-y-10">
                    <section className="space-y-4">
                        <h2 className="text-lg">Takımın yaratıcı girdileri</h2>
                        {workspace.creative_inputs.map((group) => {
                            const renk = uyeRengi.get(group.user_id);
                            const sozler = group.items.filter((it) => !renkGirdisi(it));
                            return (
                                <div key={group.user_id} className="space-y-1.5">
                                    <p className="text-sm text-ikincil">{group.public_name}{group.items.length === 0 && ', henüz girmedi'}</p>
                                    <ul className="flex flex-wrap gap-2">
                                        {sozler.map((it) => (
                                            <li key={`${it.input_type}-${it.position}`} className="rounded-lg border-l-[5px] border-cizgi-koyu bg-kart px-3.5 py-2 wrap-anywhere" style={renk ? { borderColor: renk } : undefined}>
                                                {it.input_value}
                                            </li>
                                        ))}
                                        {group.items.filter(renkGirdisi).map((it) => (
                                            <li key={`${it.input_type}-${it.position}`} className="flex items-center gap-2 rounded-lg bg-kart px-3.5 py-2 font-mono text-sm">
                                                <span aria-hidden="true" className="size-4 rounded-full" style={{ backgroundColor: it.input_value }} />
                                                {it.input_value}
                                            </li>
                                        ))}
                                    </ul>
                                </div>
                            );
                        })}
                    </section>

                    <section className="space-y-3">
                        <h2 className="text-lg">Eğitmen desteği</h2>
                        {workspace.support_requests.length === 0 ? (
                            <p className="text-sm text-ikincil">Takıldığınız yeri yazın, eğitmenler buradan görür.</p>
                        ) : (
                            <ul className="divide-y divide-cizgi">
                                {workspace.support_requests.map((sr) => (
                                    <li key={sr.id} className="space-y-1 py-3 text-sm wrap-anywhere">
                                        <p className="flex justify-between gap-3 text-base font-semibold">{sr.title} <span className="shrink-0 text-sm text-altin-koyu">{supportStatusLabels[sr.status]}</span></p>
                                        <p className="whitespace-pre-wrap text-ikincil">{sr.body}</p>
                                        <p className="text-ikincil">
                                            Açan: {sr.opened_by_name}
                                            {sr.assigned_name ? `, üstlenen: ${sr.assigned_name}` : ''}
                                            {sr.resolved_at ? `, çözüldü: ${formatDate(sr.resolved_at, workspace.time_zone)}` : ''}
                                        </p>
                                    </li>
                                ))}
                            </ul>
                        )}
                        {canWriteTeam && (
                            <details className="dugme-katlanir">
                                <summary>Destek iste</summary>
                                <Form action={`${teamBase}/destek`} method="post" className="space-y-3 pt-4" resetOnSuccess>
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
                    </section>
                </aside>
            </div>

            <section className="flex flex-wrap gap-6 pt-8">
                {workspace.logo_url && <img src={workspace.logo_url} alt={`${workspace.team.name} logosu`} className="size-24 rounded-xl object-cover" />}
                <div className="min-w-0 flex-1 basis-72 space-y-2">
                    <h2 className="text-2xl">Takım hakkında</h2>
                    {workspace.team.profile && <p className="max-w-3xl whitespace-pre-wrap leading-relaxed wrap-anywhere">{workspace.team.profile}</p>}
                    {workspace.team.repository_url && (
                        <p className="break-all">GitHub deposu: <a className="underline" href={workspace.team.repository_url} target="_blank" rel="noreferrer">{workspace.team.repository_url}</a></p>
                    )}
                </div>
            </section>

            <div>
                {workspace.can_edit && (
                    <details className="katlanir">
                        <summary>Takım profilini düzenle</summary>
                        <Form action={teamBase} method="post" encType="multipart/form-data" className="max-w-2xl space-y-3 pb-6">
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
                {workspace.rules_text && (
                    <details className="katlanir">
                        <summary>Etkinlik kuralları</summary>
                        <p className="max-w-3xl whitespace-pre-wrap pb-6 leading-relaxed text-ikincil">{workspace.rules_text}</p>
                    </details>
                )}
                {canWriteTeam && (
                    <details className="katlanir">
                        <summary>Etkinlikten ayrıl</summary>
                        <p className="max-w-3xl pb-3 text-ikincil">
                            Etkinlikten ayrıldığınızda takım üyeliğiniz sonlanır ve bu çalışma alanına erişiminiz anında kapatılır.
                        </p>
                        <Form action={`/etkinlikler/${workspace.event.slug}/ayril`} method="post" className="max-w-lg space-y-2 pb-6">
                            {({ processing }) => (
                                <>
                                    <input className={inputClass} name="reason" aria-label="Ayrılma gerekçesi" placeholder="Ayrılma gerekçeniz (isteğe bağlı)" maxLength={500} />
                                    <OnayDugmesi disabled={processing} baslik="Etkinlikten ayrılmak istiyor musunuz?" aciklama="Takım alanına erişiminiz hemen kapanır ve kendiniz geri dönemezsiniz." onayMetni="Etkinlikten ayrıl">Etkinlikten ayrıl</OnayDugmesi>
                                </>
                            )}
                        </Form>
                    </details>
                )}
            </div>
        </Shell>
    );
}
