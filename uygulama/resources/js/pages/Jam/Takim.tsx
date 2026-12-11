import { Form, Link, usePage } from '@inertiajs/react';
import { useEffect, useState } from 'react';
import { buttonClass, Errors, inputClass, Shell } from '../../components/Kimlik';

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
};

const categoryLabels: Record<string, string> = {
    programci: 'Programcı',
    tasarimci: 'Tasarımcı',
};

function formatDate(iso: string, timeZone: string): string {
    try {
        return new Intl.DateTimeFormat('tr-TR', { dateStyle: 'long', timeStyle: 'short', timeZone }).format(new Date(iso));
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

export default function Takim({ workspace }: { workspace: Workspace }) {
    const { errors } = usePage<{ errors: Partial<Record<string, string | string[]>> }>().props;
    const deadlineMs = new Date(workspace.effective_submission_deadline).getTime();
    const [remaining, setRemaining] = useState(() => deadlineMs - new Date(workspace.server_now).getTime());

    useEffect(() => {
        const timer = window.setInterval(() => {
            setRemaining((prev) => Math.max(0, prev - 1000));
        }, 1000);
        return () => window.clearInterval(timer);
    }, []);

    return (
        <Shell title={`${workspace.team.name} — Takım Çalışma Alanı`}>
            <div className="flex flex-wrap items-center gap-4 text-sm">
                <Link className="underline" href={`/etkinlikler/${workspace.event.slug}/kamp`}>Eğitim kampı</Link>
                {workspace.is_participant && (
                    <Link className="underline" href={`/etkinlikler/${workspace.event.slug}/girdilerim`}>Yaratıcı girdilerim</Link>
                )}
                {workspace.is_organizer && (
                    <Link className="underline" href={`/yonetim/etkinlikler/${workspace.event.id}/takimlar`}>Takım yönetimi</Link>
                )}
            </div>

            <Errors errors={errors} />

            <section className="rounded border border-slate-300 bg-slate-50 p-4 space-y-2">
                <h2 className="text-lg font-semibold">Geri sayım</h2>
                <p className="text-2xl font-mono font-semibold">{formatRemaining(remaining)}</p>
                <p className="text-sm text-slate-600">
                    Teslim son tarihi: {formatDate(workspace.effective_submission_deadline, workspace.time_zone)}
                </p>
            </section>

            <section className="rounded border border-slate-300 p-4 space-y-2">
                <h2 className="text-lg font-semibold">Game Jam Teması</h2>
                {workspace.theme ? (
                    <div className="space-y-2">
                        <h3 className="text-xl font-semibold">{workspace.theme.title}</h3>
                        <p className="whitespace-pre-wrap">{workspace.theme.description}</p>
                    </div>
                ) : (
                    <p className="text-slate-600">Tema henüz açıklanmadı. Belirlenen saatte burada otomatik olarak görünecektir.</p>
                )}
            </section>

            <section className="space-y-3 border-t border-slate-300 pt-5">
                <div className="flex flex-wrap items-center gap-4">
                    {workspace.logo_url && (
                        <img src={workspace.logo_url} alt={`${workspace.team.name} logosu`} className="h-16 w-16 rounded border border-slate-300 object-cover" />
                    )}
                    <div>
                        <h2 className="text-lg font-semibold">{workspace.team.name}</h2>
                        {workspace.team.profile && <p className="whitespace-pre-wrap text-sm text-slate-700">{workspace.team.profile}</p>}
                        {workspace.team.repository_url && (
                            <p className="text-sm">
                                Depo: <a className="underline" href={workspace.team.repository_url} target="_blank" rel="noreferrer">{workspace.team.repository_url}</a>
                            </p>
                        )}
                    </div>
                </div>

                {workspace.can_edit && (
                    <Form
                        action={`/etkinlikler/${workspace.event.slug}/takim/${workspace.team.id}`}
                        method="post"
                        encType="multipart/form-data"
                        className="max-w-2xl space-y-3 rounded border border-slate-200 p-4"
                    >
                        {({ processing }) => (
                            <>
                                <h3 className="font-semibold">Takım profilini düzenle</h3>
                                <label className="block space-y-1">
                                    <span>Takım adı</span>
                                    <input className={inputClass} name="name" defaultValue={workspace.team.name} maxLength={120} required />
                                </label>
                                <label className="block space-y-1">
                                    <span>Takım profili / açıklaması</span>
                                    <textarea className={inputClass} name="profile" rows={3} defaultValue={workspace.team.profile} maxLength={4000} />
                                </label>
                                <label className="block space-y-1">
                                    <span>GitHub / depo bağlantısı (isteğe bağlı)</span>
                                    <input className={inputClass} name="repository_url" type="url" defaultValue={workspace.team.repository_url} maxLength={500} />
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
                )}
            </section>

            <section className="space-y-3 border-t border-slate-300 pt-5">
                <h2 className="text-lg font-semibold">Takım üyeleri</h2>
                <ul className="divide-y divide-slate-200">
                    {workspace.team.members.map((m) => (
                        <li key={m.id} className="flex items-center justify-between py-2">
                            <span className="font-medium">{m.public_name}</span>
                            <span className="text-sm text-slate-600">{categoryLabels[m.category] ?? m.category}</span>
                        </li>
                    ))}
                </ul>
            </section>

            <section className="space-y-3 border-t border-slate-300 pt-5">
                <h2 className="text-lg font-semibold">Takımın yaratıcı girdileri</h2>
                <div className="space-y-4">
                    {workspace.creative_inputs.map((group) => (
                        <div key={group.user_id} className="rounded border border-slate-200 p-3 space-y-2">
                            <p className="font-medium">
                                {group.public_name} <span className="text-sm text-slate-600">({categoryLabels[group.category] ?? group.category})</span>
                            </p>
                            {group.items.length === 0 ? (
                                <p className="text-sm text-slate-500">Henüz yaratıcı girdi girilmemiş.</p>
                            ) : (
                                <ul className="space-y-1 text-sm">
                                    {group.items.map((it) => (
                                        <li key={`${it.input_type}-${it.position}`} className="flex items-center gap-2">
                                            <span className="font-medium">{it.input_type} #{it.position}:</span>
                                            {(it.input_type === 'renk' || it.input_type.startsWith('renk_')) && /^#[0-9A-Fa-f]{6}$/.test(it.input_value) && (
                                                <span className="inline-block h-4 w-4 rounded border border-slate-400" style={{ backgroundColor: it.input_value }} />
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

            {workspace.rules_text && (
                <section className="space-y-2 border-t border-slate-300 pt-5">
                    <h2 className="text-lg font-semibold">Etkinlik kuralları</h2>
                    <p className="whitespace-pre-wrap text-sm">{workspace.rules_text}</p>
                </section>
            )}

            {workspace.is_participant && workspace.event.status !== 'archived' && (
                <section className="space-y-3 border-t border-slate-300 pt-5">
                    <h2 className="text-lg font-semibold text-red-800">Etkinlikten ayrıl</h2>
                    <p className="text-sm text-slate-600">
                        Etkinlikten ayrıldığınızda takım üyeliğiniz sonlanır ve bu çalışma alanına erişiminiz anında kapatılır.
                    </p>
                    <Form action={`/etkinlikler/${workspace.event.slug}/ayril`} method="post" className="max-w-lg space-y-2">
                        {({ processing }) => (
                            <>
                                <input className={inputClass} name="reason" placeholder="Ayrılma gerekçeniz (isteğe bağlı)" maxLength={500} />
                                <button type="submit" className="rounded bg-red-700 px-4 py-2 text-sm font-medium text-white disabled:opacity-50" disabled={processing}>
                                    Etkinlikten ayrıl
                                </button>
                            </>
                        )}
                    </Form>
                </section>
            )}
        </Shell>
    );
}
