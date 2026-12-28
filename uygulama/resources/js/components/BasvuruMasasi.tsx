import { Form, Link, router } from '@inertiajs/react';
import { useEffect, useRef, useState } from 'react';
import { Dugme, DurumRozeti, Kart, Uyari, dugmeSiniflari, type RozetTon } from './Arayuz';
import { management, type ManagedEvent } from './Etkinlik';
import { inputClass, Shell } from './Kimlik';

type AnswerView = {
    field_id: number;
    field_key: string;
    label: string;
    field_type: string;
    value: unknown;
};

type ApplicationDetail = {
    id: number;
    form_version_no: number;
    category: string;
    status: string;
    full_name: string;
    phone: string;
    university_email: string;
    student_number: string;
    faculty_name: string;
    department_name: string;
    class_year: number;
    grade_average: string;
    has_transcript: boolean;
    answers: AnswerView[] | null;
};

type Criterion = {
    id: number;
    key: string;
    label: string;
    max_score: string;
    weight: string;
};

type OwnScore = {
    id: number;
    criterion_id: number;
    score: string;
    max_score: string;
};

type NoteView = {
    id: number;
    author_name: string;
    is_mine: boolean;
    body: string;
    created_at: string;
};

type GitHubView = {
    username: string;
    public_repos: number;
    followers: number;
    fetched_at: string;
    status: 'ok' | 'unavailable' | 'not_found';
};

type DecisionItem = {
    id: number;
    organizer_name: string;
    outcome: 'selected' | 'waitlisted' | 'rejected';
    reason: string;
    waitlist_position: number | null;
    decided_at: string;
};

type Evaluation = {
    is_organizer: boolean;
    active_rubric: number;
    criteria: Criterion[] | null;
    own_scores: OwnScore[] | null;
    has_score: boolean;
    total_score: string;
    scorer_count: number;
    previously_rejected: boolean;
    priority_class: boolean;
    notes_shared: boolean;
    notes: NoteView[] | null;
    github: GitHubView | null;
    github_username: string;
    decisions: DecisionItem[] | null;
    current_outcome: string;
    waitlist_position: number | null;
    selection_open: boolean;
    data_purged: boolean;
};


export type CandidateRow = {
    id: number;
    full_name: string;
    class_year: number;
    department_name: string;
    current_outcome: string;
    waitlist_position: number | null;
    has_score: boolean;
    total_score: string;
};

export type QueueRow = CandidateRow & { scored_by_me: boolean };

export type Quota = {
    category: string;
    capacity: number;
    selected: number;
    waitlisted: number;
    rejected: number;
    pending: number;
};

export type CandidateFile = {
    application: ApplicationDetail;
    canDownloadTranscript: boolean;
    evaluation: Evaluation;
};

export type ApplicationFilters = {
    categoryFilter?: string;
    statusFilter?: string;
    classFilter?: number;
    decisionFilter?: string;
    minScoreFilter?: string;
    maxScoreFilter?: string;
    searchFilter?: string;
};

export type ApplicationPagination = {
    page: number;
    per_page: number;
    total: number;
    total_pages: number;
    from: number;
    to: number;
};

type DeskProps = {
    event: ManagedEvent;
    isOrganizer: boolean;
    selectedCategory: string;
    quotas: Quota[] | null;
    queue: QueueRow[] | null;
    current: CandidateFile | null;
    applications?: CandidateRow[] | null;
    filters?: ApplicationFilters;
    pagination?: ApplicationPagination;
    sort?: string;
    dir?: string;
    rosterView?: boolean;
};

const sortOptions = [
    { value: 'oncelik', label: 'Öncelik sırası' },
    { value: 'puan', label: 'Puan' },
    { value: 'ad', label: 'Ad' },
    { value: 'tarih', label: 'Başvuru tarihi' },
    { value: 'sinif', label: 'Sınıf' },
] as const;

const dirOptions = [
    { value: 'azalan', label: 'Azalan' },
    { value: 'artan', label: 'Artan' },
] as const;

const categories: Record<string, string> = { programci: 'Programcı', tasarimci: 'Tasarımcı', ses: 'Ses' };
const statuses: Record<string, string> = { submitted: 'Gönderildi', withdrawn: 'Geri çekildi', draft: 'Taslak' };
const outcomes = [
    { value: 'selected', label: 'Asil' },
    { value: 'waitlisted', label: 'Yedek' },
    { value: 'rejected', label: 'Ret' },
] as const;
type Outcome = (typeof outcomes)[number]['value'];

const outcomeTones: Record<string, RozetTon> = { selected: 'basari', waitlisted: 'uyari', rejected: 'hata' };
const tabColors: Record<string, string> = {
    selected: 'border-basari-cizgi bg-basari-zemin text-basari',
    waitlisted: 'border-uyari-cizgi bg-uyari-zemin text-uyari',
    rejected: 'border-hata-cizgi bg-hata-zemin text-hata',
};

function outcomeLabel(outcome: string, position?: number | null) {
    const label = outcomes.find((item) => item.value === outcome)?.label ?? 'Kararsız';
    return outcome === 'waitlisted' && position ? `Yedek #${position}` : label;
}

function categoryLabel(category: string) {
    return Object.hasOwn(categories, category) ? categories[category] : category.charAt(0).toLocaleUpperCase('tr') + category.slice(1);
}

function categoryHref(base: string, category: string, roster = false) {
    const query = new URLSearchParams({ kategori: category });
    if (roster) query.set('gorunum', 'kadro');
    return `${base}?${query}`;
}

function listHref(
    base: string,
    filters: ApplicationFilters,
    opts: { category?: string; roster?: boolean; sort?: string; dir?: string; page?: number },
) {
    const query = new URLSearchParams();
    const search = filters.searchFilter?.trim() ?? '';
    if (!search && opts.category) query.set('kategori', opts.category);
    if (opts.roster) query.set('gorunum', 'kadro');
    if (search) query.set('ara', search);
    if (filters.statusFilter) query.set('durum', filters.statusFilter);
    if (filters.classFilter) query.set('sinif', String(filters.classFilter));
    if (filters.decisionFilter) query.set('karar', filters.decisionFilter);
    if (filters.minScoreFilter) query.set('min_puan', filters.minScoreFilter);
    if (filters.maxScoreFilter) query.set('max_puan', filters.maxScoreFilter);
    if (opts.sort) query.set('sirala', opts.sort);
    if (opts.dir) query.set('yon', opts.dir);
    if (opts.page && opts.page > 1) query.set('sayfa', String(opts.page));
    const qs = query.toString();
    return qs ? `${base}?${qs}` : base;
}

function SearchTools({ base, filters, isOrganizer, sort, dir }: {
    base: string; filters: ApplicationFilters; isOrganizer: boolean; sort: string; dir: string;
}) {
    const [open, setOpen] = useState(false);

    return (
        <Form
            action={base}
            method="get"
            className="relative flex w-full min-w-0 flex-wrap gap-2 sm:w-auto"
            transform={(data) => Object.fromEntries(Object.entries(data).filter(([key, value]) => value && (key !== 'kategori' || !String(data.ara ?? '').trim())))}
            onSuccess={() => setOpen(false)}
        >
            <input type="hidden" name="kategori" value={filters.categoryFilter ?? ''} />
            <input type="hidden" name="sirala" value={sort} />
            <input type="hidden" name="yon" value={dir} />
            <input type="search" name="ara" enterKeyHint="search" aria-label="Ad ya da öğrenci no ara"
                placeholder="Ad ya da öğrenci no ara" defaultValue={filters.searchFilter} className={`${inputClass} min-w-0 flex-1 sm:w-60`} />
            <Dugme aria-expanded={open} aria-controls="basvuru-suzgecleri" onClick={() => setOpen(!open)}>Süz</Dugme>
            {isOrganizer && <a className={dugmeSiniflari()} href={`${base}/disa-aktar`}>CSV indir</a>}
            <div id="basvuru-suzgecleri" hidden={!open} className="absolute inset-x-0 top-full z-20 mt-2 rounded-lg border border-cizgi bg-kart p-4">
                <div className="grid grid-cols-2 gap-3 text-sm">
                    <label className="grid min-w-0 gap-1">
                        Durum
                        <select name="durum" className={inputClass} defaultValue={filters.statusFilter ?? ''}>
                            <option value="">Tümü</option>
                            {Object.entries(statuses).map(([value, label]) => <option key={value} value={value}>{label}</option>)}
                        </select>
                    </label>
                    <label className="grid min-w-0 gap-1">
                        Sınıf
                        <select name="sinif" className={inputClass} defaultValue={filters.classFilter || ''}>
                            <option value="">Tümü</option>
                            {[1, 2, 3, 4, 5, 6].map((year) => <option key={year} value={year}>{year}. sınıf</option>)}
                        </select>
                    </label>
                    <label className="col-span-2 grid gap-1">
                        Karar
                        <select name="karar" className={inputClass} defaultValue={filters.decisionFilter ?? ''}>
                            <option value="">Tümü</option>
                            {outcomes.map(({ value, label }) => <option key={value} value={value}>{label}</option>)}
                            <option value="kararsiz">Kararsız</option>
                        </select>
                    </label>
                    <label className="grid min-w-0 gap-1">
                        En az puan
                        <input className={inputClass} name="min_puan" inputMode="decimal" defaultValue={filters.minScoreFilter} />
                    </label>
                    <label className="grid min-w-0 gap-1">
                        En çok puan
                        <input className={inputClass} name="max_puan" inputMode="decimal" defaultValue={filters.maxScoreFilter} />
                    </label>
                </div>
                <Dugme type="submit" variant="birincil" className="mt-3">Uygula</Dugme>
            </div>
            <button type="submit" hidden={open} className="sr-only">Ara</button>
        </Form>
    );
}

function QuotaCards({ base, quotas, selectedCategory }: { base: string; quotas: Quota[]; selectedCategory: string }) {
    const [expanded, setExpanded] = useState(false);
    const hasSelection = quotas.some((quota) => quota.category === selectedCategory);
    return (
        <nav aria-label="Başvuru kategorileri" className="grid gap-2.5 sm:grid-cols-3">
            {quotas.map((quota) => {
                const active = quota.category === selectedCategory;
                const fill = quota.capacity > 0 ? Math.min(100, (quota.selected / quota.capacity) * 100) : 0;
                const label = categoryLabel(quota.category);
                return (
                    <div key={quota.category} className={`relative min-w-0 rounded-lg border ${active
                        ? 'border-murekkep bg-murekkep text-zemin'
                        : 'border-cizgi text-ikincil'} ${active || expanded || !hasSelection ? '' : 'hidden sm:block'}`}>
                        <Link href={categoryHref(base, quota.category)} aria-current={active ? 'true' : undefined} className="block rounded-lg px-4 pt-3 pb-3.5">
                            <span className={`block font-baslik text-lg font-extrabold wrap-anywhere ${active && quotas.length > 1 ? 'pr-24 sm:pr-0' : ''}`}>{label}</span>
                            <span className="mt-0.5 block text-sm sm:text-base">{quota.selected} asil / {quota.capacity} kontenjan, {quota.pending ? `${quota.pending} bekliyor` : 'bitti'}</span>
                            <span aria-hidden="true" className={`mt-2.5 block h-1.5 overflow-hidden rounded-full ${active ? 'bg-zemin/25' : 'bg-cizgi'}`}>
                                <span className="block h-full bg-vurgu" style={{ width: `${fill}%` }} />
                            </span>
                        </Link>
                        {active && quotas.length > 1 && (
                            <button type="button" aria-expanded={expanded} onClick={() => setExpanded(!expanded)}
                                className="absolute top-1 right-2 min-h-10 rounded-md px-2 text-sm font-medium sm:hidden">
                                {expanded ? 'Kapat' : 'Değiştir'}
                            </button>
                        )}
                    </div>
                );
            })}
        </nav>
    );
}

function CandidateTabs({ base, queue, current }: { base: string; queue: CandidateRow[]; current: CandidateRow }) {
    const strip = useRef<HTMLElement>(null);
    const activeTab = useRef<HTMLAnchorElement>(null);
    useEffect(() => {
        const scroller = strip.current;
        const tab = activeTab.current;
        if (!scroller || !tab) return;
        const view = scroller.getBoundingClientRect();
        const item = tab.getBoundingClientRect();
        if (item.left < view.left || item.right > view.right) {
            scroller.scrollLeft += item.left - view.left - (view.width - item.width) / 2;
        }
    }, [current.id]);

    const tabs = queue.some((row) => row.id === current.id) ? queue : [current, ...queue];
    return (
        <nav ref={strip} aria-label="Aday dosyaları"
            className="relative flex min-w-0 items-end gap-1.5 overflow-x-auto overscroll-x-contain px-3 pt-1 [scrollbar-width:none]">
            {tabs.map((row) => {
                const active = row.id === current.id;
                const label = `${row.full_name}, ${outcomeLabel(row.current_outcome, row.waitlist_position).toLocaleLowerCase('tr')}`;
                const initials = row.full_name.trim().split(/\s+/).filter((_, index, words) => index === 0 || index === words.length - 1)
                    .map((word) => word.charAt(0).toLocaleUpperCase('tr')).join('');
                return (
                    <Link key={row.id} ref={active ? activeTab : undefined} href={`${base}/${row.id}`} preserveScroll
                        aria-current={active ? 'page' : undefined} aria-label={label} title={label}
                        className={`inline-flex shrink-0 items-center justify-center rounded-t-lg border px-3.5 text-sm font-medium focus-visible:outline-offset-[-3px]
                            ${active ? 'min-h-12 max-w-[80%] border-cizgi bg-kart px-4 text-murekkep' : `min-h-10 min-w-10 ${tabColors[row.current_outcome] ?? 'border-cizgi bg-zemin-ikincil text-ikincil'}`}`}>
                        <span className="truncate">{active ? row.full_name : initials}</span>
                    </Link>
                );
            })}
        </nav>
    );
}

function CandidateGrid({ base, quota, queue, results, clearCategory, filters, pagination, sort, dir, rosterView }: {
    base: string;
    quota?: Quota;
    queue: QueueRow[];
    results?: CandidateRow[];
    clearCategory?: string;
    filters: ApplicationFilters;
    pagination?: ApplicationPagination;
    sort: string;
    dir: string;
    rosterView: boolean;
}) {
    const rows = results ?? queue;
    const total = pagination?.total ?? rows.length;
    const totalPages = pagination?.total_pages ?? 1;
    const page = pagination?.page ?? 1;
    const from = pagination?.from ?? (rows.length > 0 ? 1 : 0);
    const to = pagination?.to ?? rows.length;
    const isRoster = !results;
    const keepRoster = isRoster && Boolean(rosterView || (quota && quota.pending > 0));
    const activeCategory = isRoster ? (quota?.category ?? clearCategory) : filters.categoryFilter;

    function hrefFor(next: { sort?: string; dir?: string; page?: number }) {
        return listHref(base, filters, {
            category: activeCategory,
            roster: keepRoster,
            sort: next.sort ?? sort,
            dir: next.dir ?? dir,
            page: next.page,
        });
    }

    return (
        <Kart className="space-y-4 p-5 sm:p-7" padding="none">
            {results ? (
                <div className="flex flex-wrap items-center justify-between gap-2">
                    <h2 className="font-baslik text-2xl font-extrabold">{total} sonuç</h2>
                    <Link className={dugmeSiniflari()} href={clearCategory ? categoryHref(base, clearCategory) : base}>Süzgeci temizle</Link>
                </div>
            ) : quota && (
                <div className="flex flex-wrap items-center justify-between gap-2">
                    <div>
                        <h2 className="font-baslik text-2xl font-extrabold sm:text-3xl">{categoryLabel(quota.category)} kadrosu{total > 0 && !quota.pending ? ' tamam' : ''}</h2>
                        <p className="mt-1 text-ikincil">{quota.selected} asil, {quota.waitlisted} yedek, {quota.rejected} ret.{total > 0 && ' Bir kişiye basınca dosyası açılır.'}</p>
                    </div>
                    {quota.pending > 0 && <Link className={dugmeSiniflari()} href={categoryHref(base, quota.category)}>Kararsızları incele</Link>}
                </div>
            )}
            {total > 0 && (
                <div className="flex flex-wrap items-end justify-between gap-3 border-t border-cizgi pt-3">
                    <p className="text-sm text-ikincil">{from}–{to} / {total} aday</p>
                    <div className="flex flex-wrap items-end gap-2 text-sm">
                        <label className="grid min-w-0 gap-1">
                            <span className="text-xs text-ikincil">Sırala</span>
                            <select
                                className={inputClass}
                                value={sort}
                                onChange={(e) => router.get(hrefFor({ sort: e.target.value, dir: '', page: 1 }))}
                            >
                                {sortOptions.map((opt) => <option key={opt.value} value={opt.value}>{opt.label}</option>)}
                            </select>
                        </label>
                        <label className="grid min-w-0 gap-1">
                            <span className="text-xs text-ikincil">Yön</span>
                            <select
                                className={inputClass}
                                value={dir}
                                onChange={(e) => router.get(hrefFor({ dir: e.target.value, page: 1 }))}
                            >
                                {dirOptions.map((opt) => <option key={opt.value} value={opt.value}>{opt.label}</option>)}
                            </select>
                        </label>
                    </div>
                </div>
            )}
            {rows.length === 0 ? (
                <p className="text-ikincil">{results ? 'Eşleşen başvuru bulunamadı.' : 'Henüz başvuru yok.'}</p>
            ) : (
                <ul className="grid gap-2.5 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4">
                    {rows.map((row) => (
                        <li key={row.id} className="min-w-0">
                            <Link href={`${base}/${row.id}`} className="block h-full rounded-lg border border-cizgi px-3.5 py-2.5 wrap-anywhere hover:bg-zemin-ikincil">
                                <span className="block font-semibold">{row.full_name}</span>
                                <span className="block text-sm text-ikincil">{row.department_name}, {row.class_year}. sınıf</span>
                                {row.current_outcome !== 'selected' && (
                                    <DurumRozeti className="mt-1" ton={outcomeTones[row.current_outcome]}>{outcomeLabel(row.current_outcome, row.waitlist_position)}</DurumRozeti>
                                )}
                            </Link>
                        </li>
                    ))}
                </ul>
            )}
            {totalPages > 1 && (
                <nav aria-label="Sayfalama" className="flex flex-wrap items-center justify-between gap-2 border-t border-cizgi pt-3">
                    {page > 1 ? (
                        <Link className={dugmeSiniflari('ikincil', 'sm')} href={hrefFor({ page: page - 1 })}>Önceki</Link>
                    ) : (
                        <Dugme size="sm" disabled>Önceki</Dugme>
                    )}
                    <span className="text-sm text-ikincil">Sayfa {page} / {totalPages}</span>
                    {page < totalPages ? (
                        <Link className={dugmeSiniflari('ikincil', 'sm')} href={hrefFor({ page: page + 1 })}>Sonraki</Link>
                    ) : (
                        <Dugme size="sm" disabled>Sonraki</Dugme>
                    )}
                </nav>
            )}
        </Kart>
    );
}


function formatAnswer(value: unknown): string {
    if (Array.isArray(value)) return value.join(', ');
    if (typeof value === 'boolean') return value ? 'Evet' : 'Hayır';
    return String(value ?? '');
}

function CandidateInfo({ file, href }: { file: CandidateFile; href: string }) {
    const { application: app, evaluation, canDownloadTranscript } = file;
    const answers = (app.answers ?? []).filter((answer) => formatAnswer(answer.value).trim() !== '');
    const profile = evaluation.github;
    const notes = evaluation.notes ?? [];
    const decisions = evaluation.decisions ?? [];

    return (
        <article className="min-w-0 p-5 wrap-anywhere sm:p-7">
            <h2 className="font-baslik text-3xl font-extrabold tracking-tight sm:text-4xl">{app.full_name}</h2>
            <p className="mt-2 text-base text-ikincil">{app.faculty_name}, {app.department_name}</p>
            <div className="mt-3 flex flex-wrap items-center gap-2 text-sm font-medium">
                <span className="rounded-md bg-zemin-ikincil px-2.5 py-1.5">{app.class_year}. sınıf</span>
                {!evaluation.data_purged && <span className="rounded-md bg-zemin-ikincil px-2.5 py-1.5">GNO {app.grade_average.replace('.', ',')}</span>}
                {profile?.status === 'ok' && <span className="rounded-md bg-zemin-ikincil px-2.5 py-1.5">GitHub: {profile.public_repos} depo</span>}
                {evaluation.priority_class && <span className="rounded-md bg-vurgu-acik px-2.5 py-1.5 text-vurgu-koyu">Öncelikli sınıf</span>}
                {evaluation.previously_rejected && <span className="rounded-md bg-uyari-zemin px-2.5 py-1.5 text-uyari">Önceki yıl reddedildi</span>}
                {app.status !== 'submitted' && <DurumRozeti>{statuses[app.status] ?? app.status}</DurumRozeti>}
                {canDownloadTranscript && app.has_transcript && (
                    <a className="inline-flex min-h-10 items-center px-1 underline" href={`${href}/transkript`}>Transkripti aç</a>
                )}
            </div>
            {evaluation.data_purged && <Uyari className="mt-4">Kişisel veriler saklama süresi dolduğu için silindi.</Uyari>}
            {answers.length === 0 ? <p className="mt-5 text-ikincil">Formda yanıt yok.</p> : (
                <dl className="mt-5 space-y-4">
                    {answers.map((answer) => (
                        <div key={answer.field_id} className="space-y-1">
                            <dt className="text-sm text-ikincil">{answer.label}</dt>
                            <dd className="text-base/relaxed whitespace-pre-wrap sm:text-lg/relaxed">{formatAnswer(answer.value)}</dd>
                        </div>
                    ))}
                </dl>
            )}
            <details className="group mt-5 rounded-none border-0 border-t border-cizgi bg-transparent px-0 pt-2 pb-0">
                <summary className="flex min-h-10 cursor-pointer list-none items-center justify-between gap-3 text-ikincil [&::-webkit-details-marker]:hidden">
                    <span>İletişim bilgileri ve karar geçmişi</span>
                    <span aria-hidden="true" className="shrink-0 group-open:hidden">Göster</span>
                    <span aria-hidden="true" className="hidden shrink-0 group-open:inline">Gizle</span>
                </summary>
                <div className="space-y-4 pt-2 text-sm">
                    <dl className="grid gap-2 sm:grid-cols-2">
                        {!evaluation.data_purged && <div><dt className="text-ikincil">E-posta</dt><dd>{app.university_email}</dd></div>}
                        {!evaluation.data_purged && <div><dt className="text-ikincil">Telefon</dt><dd>{app.phone}</dd></div>}
                        {!evaluation.data_purged && <div><dt className="text-ikincil">Öğrenci no</dt><dd>{app.student_number}</dd></div>}
                        <div><dt className="text-ikincil">Form sürümü</dt><dd>v{app.form_version_no}</dd></div>
                        <div><dt className="text-ikincil">Toplam puan</dt><dd>{evaluation.has_score ? `${evaluation.total_score.replace('.', ',')} / 100` : 'Henüz puanlanmadı'}</dd></div>
                    </dl>
                    <section className="space-y-2">
                        <h3 className="font-semibold">GitHub</h3>
                        <p className="text-ikincil">{profile?.status === 'ok'
                            ? `${profile.username} · ${profile.public_repos} depo · ${profile.followers} takipçi`
                            : profile?.status === 'not_found' ? `${profile.username} bulunamadı.`
                            : profile?.status === 'unavailable' ? `${profile.username} bilgisi alınamadı.`
                            : evaluation.github_username ? `${evaluation.github_username} · Henüz sorgulanmadı.` : 'GitHub kullanıcı adı yok.'}</p>
                        {evaluation.is_organizer && evaluation.github_username && (
                            <Form action={`${href}/github-yenile`} method="post" options={{ preserveScroll: true }}>
                                {({ processing }) => <Dugme type="submit" disabled={processing}>GitHub bilgisini yenile</Dugme>}
                            </Form>
                        )}
                    </section>
                    {evaluation.is_organizer && (
                        <section className="space-y-2">
                            <h3 className="font-semibold">Özel notlar</h3>
                            {notes.length ? <ul className="space-y-2">{notes.map((note) => (
                                <li key={note.id} className="rounded-md border border-cizgi p-3">
                                    <p className="font-medium">{note.author_name}{note.is_mine ? ' (Siz)' : ''}</p>
                                    <p className="whitespace-pre-wrap">{note.body}</p>
                                </li>
                            ))}</ul> : <p className="text-ikincil">Henüz not yok.</p>}
                        </section>
                    )}
                    <section className="space-y-2">
                        <h3 className="font-semibold">Karar geçmişi</h3>
                        {decisions.length ? <ul className="space-y-2">{decisions.map((decision) => (
                            <li key={decision.id} className="rounded-md border border-cizgi p-3">
                                <p className="font-medium">{outcomeLabel(decision.outcome, decision.waitlist_position)} · {decision.organizer_name}</p>
                                <p className="whitespace-pre-wrap">{decision.reason}</p>
                            </li>
                        ))}</ul> : <p className="text-ikincil">Henüz karar yok.</p>}
                    </section>
                </div>
            </details>
        </article>
    );
}

function FieldError({ id, message }: { id: string; message?: string | string[] }) {
    return message && <p id={id} role="alert" className="text-sm text-hata">{Array.isArray(message) ? message.join(' ') : message}</p>;
}

function ReviewForm({ base, file, suggestedPosition }: { base: string; file: CandidateFile; suggestedPosition: number }) {
    const { application: app, evaluation } = file;
    const criteria = evaluation.criteria ?? [];
    const initialScores = Object.fromEntries((evaluation.own_scores ?? []).map((score) => [score.criterion_id, score.score]));
    const [scores, setScores] = useState<Record<number, string>>(initialScores);
    const [outcome, setOutcome] = useState<Outcome | ''>('');
    const [note, setNote] = useState('');
    const [reason, setReason] = useState('');
    const [position, setPosition] = useState(String(suggestedPosition));
    const changedScores = criteria
        .filter(({ id }) => scores[id]?.trim() && scores[id] !== initialScores[id])
        .map(({ id }) => ({ criterion_id: id, score: scores[id] }));
    const needsReason = outcome === 'waitlisted' || outcome === 'rejected';

    return (
        <Form action={`${base}/${app.id}/degerlendir`} method="post" options={{ preserveScroll: 'errors' }}
            className="min-w-0 space-y-4 border-t border-dashed border-cizgi bg-zemin/45 p-5 lg:border-t-0 lg:border-l">
            {({ processing, errors }) => (
                <>
                    <input type="hidden" name="scores_json" value={JSON.stringify(changedScores)} />
                    <fieldset className="min-w-0 space-y-2 border-0 bg-transparent p-0">
                        <legend id="aday-degerlendirme" tabIndex={-1} className="scroll-mt-6 p-0 font-baslik text-lg font-bold">Puan ver</legend>
                        {criteria.length === 0 && (
                            <Link href={`${base.slice(0, -'/basvurular'.length)}/kriterler`} className="inline-flex min-h-10 items-center text-sm underline">Değerlendirme kriterleri</Link>
                        )}
                        {criteria.map((criterion) => (
                            <label key={criterion.id} className="flex min-w-0 items-center justify-between gap-2 text-sm">
                                <span className="min-w-0 wrap-anywhere">{criterion.label}</span>
                                <span className="flex max-w-28 shrink-0 items-center overflow-hidden rounded-md border border-cizgi-koyu bg-kart pr-2">
                                    <input className="min-h-10 w-12 min-w-0 border-0 bg-transparent px-1 text-right" inputMode="decimal"
                                        value={scores[criterion.id] ?? ''} aria-describedby={errors.score || errors.scores ? 'puan-hatasi' : undefined}
                                        onChange={(e) => setScores({ ...scores, [criterion.id]: e.target.value })} />
                                    <span className="text-xs text-ikincil">/{Number(criterion.max_score).toLocaleString('tr')}</span>
                                </span>
                            </label>
                        ))}
                        <FieldError id="puan-hatasi" message={errors.score ?? errors.scores} />
                    </fieldset>
                    <div className="space-y-2">
                        <label htmlFor="aday-notu" className="block font-baslik text-lg font-bold">Özel not</label>
                        <textarea id="aday-notu" className={inputClass} name="note" rows={2} maxLength={4000} value={note}
                            aria-describedby={errors.body ? 'not-hatasi' : undefined} onChange={(e) => setNote(e.target.value)} />
                        <FieldError id="not-hatasi" message={errors.body} />
                    </div>
                    {evaluation.current_outcome && <p className="text-sm text-ikincil">Şu an: {outcomeLabel(evaluation.current_outcome, evaluation.waitlist_position)}</p>}
                    {evaluation.selection_open ? (
                        <fieldset className="min-w-0 space-y-2 border-0 bg-transparent p-0" aria-describedby={errors.outcome ? 'karar-hatasi' : undefined}>
                            <legend className="p-0 font-baslik text-lg font-bold">Karar</legend>
                            <div className="grid grid-cols-3 gap-1.5">
                                {outcomes.map(({ value, label }) => (
                                    <label key={value} className="relative min-w-0 cursor-pointer">
                                        <input type="radio" name="outcome" value={value} checked={outcome === value}
                                            onChange={() => setOutcome(value)} className="peer sr-only" />
                                        <span className={`flex min-h-10 items-center justify-center rounded-md border px-1 text-sm font-semibold peer-focus-visible:outline-2 peer-focus-visible:outline-offset-2 peer-focus-visible:outline-vurgu
                                            ${outcome === value
                                                ? value === 'selected' ? 'border-basari bg-basari text-zemin' : tabColors[value]
                                                : 'border-cizgi-koyu bg-kart'}`}>{label}</span>
                                    </label>
                                ))}
                            </div>
                            {outcome && <Dugme variant="baglanti" onClick={() => setOutcome('')}>Seçimi kaldır</Dugme>}
                            <FieldError id="karar-hatasi" message={errors.outcome} />
                            {needsReason && (
                                <label className="grid gap-1 text-sm font-medium">
                                    Gerekçe
                                    <textarea name="reason" className={inputClass} maxLength={1000} rows={2} value={reason}
                                        aria-describedby={errors.reason ? 'gerekce-hatasi' : undefined} onChange={(e) => setReason(e.target.value)} />
                                    <FieldError id="gerekce-hatasi" message={errors.reason} />
                                </label>
                            )}
                            {outcome === 'waitlisted' && (
                                <label className="grid gap-1 text-sm font-medium">
                                    Yedek sırası
                                    <input name="waitlist_position" className={inputClass} type="number" min={1} value={position}
                                        aria-describedby={errors.waitlist_position ? 'sira-hatasi' : undefined} onChange={(e) => setPosition(e.target.value)} />
                                    <FieldError id="sira-hatasi" message={errors.waitlist_position} />
                                </label>
                            )}
                        </fieldset>
                    ) : <p className="text-sm text-ikincil">Şu anda seçim kararı verilemiyor.</p>}
                    <FieldError id="kayit-hatasi" message={errors.review ?? errors.window ?? errors.status} />
                    <Dugme type="submit" variant="birincil" className="w-full" disabled={processing}>Kaydet, sıradakine geç</Dugme>
                </>
            )}
        </Form>
    );
}

function CandidateFileView({ base, file, queue }: { base: string; file: CandidateFile; queue: QueueRow[] }) {
    const { application: app, evaluation } = file;
    const index = queue.findIndex((row) => row.id === app.id);
    const previous = queue[index - 1];
    const next = queue[index + 1];
    const suggestedPosition = queue.reduce((max, row) => Math.max(max, row.waitlist_position ?? 0), 0) + 1;
    const current = {
        ...app, current_outcome: evaluation.current_outcome, waitlist_position: evaluation.waitlist_position,
        has_score: evaluation.has_score, total_score: evaluation.total_score,
    };

    function focusReview() {
        const heading = document.getElementById('aday-degerlendirme');
        heading?.focus({ preventScroll: true });
        heading?.scrollIntoView({ block: 'start' });
    }

    return (
        <div className="min-w-0 pb-16 lg:pb-0">
            <CandidateTabs base={base} queue={queue} current={current} />
            <Kart padding="none" className={`relative -mt-px grid min-w-0 overflow-hidden rounded-xl
                ${evaluation.is_organizer ? 'lg:grid-cols-[minmax(0,1fr)_minmax(14rem,31%)]' : ''}`}>
                <CandidateInfo file={file} href={`${base}/${app.id}`} />
                {evaluation.is_organizer && <ReviewForm key={app.id} base={base} file={file} suggestedPosition={suggestedPosition} />}
            </Kart>
            <nav aria-label="Önceki ve sonraki aday" className="fixed inset-x-0 bottom-0 z-30 flex items-stretch justify-between gap-2 border-t border-cizgi bg-kart px-3 pt-2 pb-[max(0.5rem,env(safe-area-inset-bottom))] lg:static lg:mt-3 lg:border-0 lg:bg-transparent lg:p-0">
                {previous ? <Link className={dugmeSiniflari('ikincil', 'sm')} href={`${base}/${previous.id}`}>Önceki</Link>
                    : <Dugme size="sm" disabled>Önceki</Dugme>}
                {evaluation.is_organizer && <Dugme variant="birincil" className="min-w-0 flex-1 px-2 lg:hidden" onClick={focusReview}>Puan ve karar ver</Dugme>}
                {next ? <Link className={dugmeSiniflari('ikincil', 'sm')} href={`${base}/${next.id}`}>Sonraki</Link>
                    : <Dugme size="sm" disabled>Sonraki</Dugme>}
            </nav>
        </div>
    );
}

export default function BasvuruMasasi({
    event, isOrganizer, selectedCategory, quotas, queue, current, applications, filters = {},
    pagination, sort = 'oncelik', dir = 'artan', rosterView = false,
}: DeskProps) {
    const base = `${management}/${event.id}/basvurular`;
    const quotaList = quotas ?? [];
    const candidates = queue ?? [];
    const filtered = Boolean(filters.searchFilter || filters.statusFilter || filters.classFilter
        || filters.decisionFilter || filters.minScoreFilter || filters.maxScoreFilter);
    return (
        <Shell title={`${event.name} — Başvurular`} actions={
            <SearchTools key={JSON.stringify({ filters, sort, dir })} base={base} filters={filters} isOrganizer={isOrganizer} sort={sort} dir={dir} />
        }>
            <QuotaCards key={selectedCategory} base={base} quotas={quotaList} selectedCategory={selectedCategory} />
            {current ? <CandidateFileView key={current.application.id} base={base} file={current} queue={candidates} /> : (
                <CandidateGrid base={base} quota={quotaList.find((quota) => quota.category === selectedCategory)}
                    queue={candidates} results={filtered ? applications ?? [] : undefined} clearCategory={filters.categoryFilter}
                    filters={filters} pagination={pagination} sort={sort} dir={dir} rosterView={rosterView} />
            )}
        </Shell>
    );
}

