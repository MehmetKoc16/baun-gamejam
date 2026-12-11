import { Form, Link, usePage } from '@inertiajs/react';
import { useEffect, useState } from 'react';
import { management } from '../../components/Etkinlik';
import { buttonClass, Errors, inputClass, Shell } from '../../components/Kimlik';

type VersionOption = {
    id: number;
    version_no: number;
    title: string;
    submitted_at: string;
    is_jury_submission: boolean;
};

type TeamRow = {
    team_id: number;
    team_name: string;
    repository_url: string;
    member_count: number;
    tasks_open: number;
    tasks_in_progress: number;
    tasks_done: number;
    last_devlog_at: string | null;
    open_support_count: number;
    game_id: number | null;
    game_slug: string;
    game_status: string;
    submission_stage: 'taslak' | 'teslim_edildi' | 'juri_secildi' | 'yayinda';
    last_submitted_at: string | null;
    submitted_count: number;
    jury_version_id: number | null;
    jury_version_no: number | null;
    jury_version_title: string;
    submitted_versions: VersionOption[];
};

type PageData = {
    event: { id: number; slug: string; name: string; status: string };
    time_zone: string;
    jam_starts_at: string;
    effective_submission_deadline: string;
    server_now: string;
    teams: TeamRow[];
};

const stageLabels: Record<TeamRow['submission_stage'], string> = {
    taslak: 'Taslak',
    teslim_edildi: 'Teslim edildi',
    juri_secildi: 'Jüri sürümü seçildi',
    yayinda: 'Yayında',
};

function formatDate(iso: string | null, timeZone: string): string {
    if (!iso) return '—';
    try {
        return new Intl.DateTimeFormat('tr-TR', { dateStyle: 'short', timeStyle: 'short', timeZone }).format(new Date(iso));
    } catch {
        return iso;
    }
}

function formatRemaining(ms: number): string {
    if (ms <= 0) return 'Süre doldu';
    const totalSec = Math.floor(ms / 1000);
    const days = Math.floor(totalSec / 86400);
    const hours = Math.floor((totalSec % 86400) / 3600);
    const mins = Math.floor((totalSec % 3600) / 60);
    const secs = totalSec % 60;
    return `${days > 0 ? `${days} gün ` : ''}${String(hours).padStart(2, '0')}:${String(mins).padStart(2, '0')}:${String(secs).padStart(2, '0')}`;
}

export default function JamIzleme({ page }: { page: PageData }) {
    const { errors } = usePage<{ errors: Partial<Record<string, string | string[]>> }>().props;
    const base = `${management}/${page.event.id}`;
    const readOnly = page.event.status === 'archived';
    const deadlineMs = new Date(page.effective_submission_deadline).getTime();
    const [remaining, setRemaining] = useState(() => deadlineMs - new Date(page.server_now).getTime());

    useEffect(() => {
        const timer = window.setInterval(() => {
            setRemaining((prev) => Math.max(0, prev - 1000));
        }, 1000);
        return () => window.clearInterval(timer);
    }, []);

    return (
        <Shell title={`${page.event.name} — Geliştirme ve Teslim İzleme`}>
            <div className="flex flex-wrap items-center gap-4 text-sm">
                <Link className="underline" href={base}>Etkinlik paneli</Link>
                <Link className="underline" href={`${base}/takimlar`}>Takımlar</Link>
                <Link className="underline" href={`${base}/tema`}>Tema ve süre</Link>
                <Link className="underline" href={`/etkinlikler/${page.event.slug}/destek`}>Destek talepleri</Link>
            </div>

            <Errors errors={errors} />

            <section className="rounded border border-slate-300 bg-slate-50 p-4 space-y-1">
                <p className="text-sm text-slate-600">Teslime kalan süre</p>
                <p className="text-2xl font-mono font-semibold">{formatRemaining(remaining)}</p>
                <p className="text-sm text-slate-600">
                    Efektif teslim son tarihi: {formatDate(page.effective_submission_deadline, page.time_zone)}
                </p>
            </section>

            {page.teams.length === 0 ? (
                <p className="text-sm text-slate-600">Henüz aktif takım bulunmuyor.</p>
            ) : (
                <div className="space-y-4">
                    {page.teams.map((row) => (
                        <div key={row.team_id} className="rounded border border-slate-300 p-4 space-y-3">
                            <div className="flex flex-wrap items-center justify-between gap-2">
                                <div>
                                    <h2 className="text-lg font-semibold">
                                        <Link className="underline" href={`/etkinlikler/${page.event.slug}/takim/${row.team_id}`}>{row.team_name}</Link>
                                    </h2>
                                    <p className="text-xs text-slate-600">
                                        Üye: {row.member_count} · Görevler (Açık: {row.tasks_open}, Devam: {row.tasks_in_progress}, Tamam: {row.tasks_done}) · Açık destek: {row.open_support_count}
                                    </p>
                                </div>
                                <span className="rounded bg-slate-200 px-2.5 py-1 text-xs font-medium">
                                    {stageLabels[row.submission_stage]}
                                </span>
                            </div>

                            <div className="flex flex-wrap gap-4 text-xs text-slate-700">
                                <span>Son devlog: {formatDate(row.last_devlog_at, page.time_zone)}</span>
                                <span>Son teslim: {formatDate(row.last_submitted_at, page.time_zone)}</span>
                                {row.jury_version_no && (
                                    <span>Jüri sürümü: <strong>v{row.jury_version_no} ({row.jury_version_title})</strong></span>
                                )}
                                {row.repository_url && (
                                    <a className="underline" href={row.repository_url} target="_blank" rel="noreferrer">GitHub deposu</a>
                                )}
                                {row.game_id && (
                                    <Link className="underline" href={`/etkinlikler/${page.event.slug}/takim/${row.team_id}/oyun`}>Oyun sürümleri</Link>
                                )}
                                {row.game_status === 'published' && row.game_slug && (
                                    <Link className="underline font-semibold" href={`/etkinlikler/${page.event.slug}/oyunlar/${row.game_slug}`}>Kalıcı oyun sayfası</Link>
                                )}
                            </div>

                            {!readOnly && row.game_id && row.submitted_versions.length > 0 && (
                                <div className="space-y-2 border-t border-slate-200 pt-3">
                                    <div className="flex flex-wrap items-center gap-3">
                                        {row.jury_version_id && row.game_status !== 'published' && (
                                            <Form action={`${base}/oyunlar/${row.game_id}/yayinla`} method="post">
                                                {({ processing }) => (
                                                    <button type="submit" className="rounded bg-emerald-700 px-3 py-1.5 text-xs font-medium text-white disabled:opacity-50" disabled={processing}>
                                                        {processing ? 'Yayınlanıyor...' : 'Oyunu yayınla'}
                                                    </button>
                                                )}
                                            </Form>
                                        )}
                                    </div>
                                    <div className="space-y-2">
                                        <p className="text-xs font-medium text-slate-700">Organizatör jüri sürümü seçimi (gerekçeli):</p>
                                        {row.submitted_versions.map((v) => (
                                            <Form
                                                key={v.id}
                                                action={`${base}/oyunlar/${row.game_id}/surumler/${v.id}/juri`}
                                                method="post"
                                                className="flex flex-wrap items-center gap-2 text-xs"
                                            >
                                                {({ processing }) => (
                                                    <>
                                                        <span className="font-medium">
                                                            v{v.version_no} — {v.title} {v.is_jury_submission ? '(Seçili)' : ''}
                                                        </span>
                                                        {!v.is_jury_submission && (
                                                            <>
                                                                <input className={inputClass} name="reason" placeholder="Değişiklik gerekçesi (zorunlu)" maxLength={500} required />
                                                                <button type="submit" className={buttonClass} disabled={processing}>Jüri sürümü yap</button>
                                                            </>
                                                        )}
                                                    </>
                                                )}
                                            </Form>
                                        ))}
                                    </div>
                                </div>
                            )}
                        </div>
                    ))}
                </div>
            )}
        </Shell>
    );
}
