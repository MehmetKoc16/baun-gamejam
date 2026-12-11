import { Form, Link } from '@inertiajs/react';
import { useState } from 'react';
import { EventErrors, management, Submit, type ManagedEvent } from '../../components/Etkinlik';
import { inputClass, Shell } from '../../components/Kimlik';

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
};

type Props = {
    event: ManagedEvent;
    application: ApplicationDetail;
    canDownloadTranscript: boolean;
    evaluation: Evaluation;
};

const statusLabels: Record<string, string> = {
    draft: 'Taslak',
    submitted: 'Gönderildi',
    withdrawn: 'Geri çekildi',
};

function outcomeLabel(outcome: string, waitlistPosition: number | null): string {
    switch (outcome) {
        case 'selected':
            return 'Asil';
        case 'waitlisted':
            return waitlistPosition ? `Yedek (#${waitlistPosition})` : 'Yedek';
        case 'rejected':
            return 'Reddedildi';
        default:
            return 'Kararsız';
    }
}

function formatAnswer(value: unknown): string {
    if (Array.isArray(value)) return value.join(', ');
    if (typeof value === 'boolean') return value ? 'Evet' : 'Hayır';
    return String(value ?? '');
}

export default function BasvuruDetay({ event, application: app, canDownloadTranscript, evaluation }: Props) {
    const base = `${management}/${event.id}`;
    const answers = app.answers ?? [];
    const criteria = evaluation.criteria ?? [];
    const notes = evaluation.notes ?? [];
    const decisions = evaluation.decisions ?? [];

    const initialScoreMap: Record<number, string> = {};
    for (const s of evaluation.own_scores ?? []) {
        initialScoreMap[s.criterion_id] = s.score;
    }
    const [scoreMap, setScoreMap] = useState<Record<number, string>>(initialScoreMap);
    const [decisionOutcome, setDecisionOutcome] = useState<string>(evaluation.current_outcome || 'selected');

    const serializedScores = JSON.stringify(
        criteria
            .filter((c) => (scoreMap[c.id] ?? '').trim() !== '')
            .map((c) => ({ criterion_id: c.id, score: scoreMap[c.id] })),
    );

    return (
        <Shell title={`${event.name} — Başvuru #${app.id}`}>
            <div className="flex flex-wrap items-center gap-4">
                <Link className="underline" href={`${base}/basvurular`}>Tüm başvurular</Link>
                {evaluation.is_organizer && (
                    <>
                        <Link className="underline" href={`${base}/kriterler`}>Kriterler</Link>
                        <Link className="underline" href={`${base}/secim`}>Seçim önerisi</Link>
                    </>
                )}
                {canDownloadTranscript && app.has_transcript && (
                    <a
                        className="rounded bg-slate-900 px-4 py-2 text-sm font-medium text-white"
                        href={`${base}/basvurular/${app.id}/transkript`}
                    >
                        Transkript indir (PDF)
                    </a>
                )}
            </div>
            <EventErrors />

            <div className="rounded bg-slate-100 p-4 text-sm space-y-1">
                <p>
                    Toplam puan: <strong>{evaluation.has_score ? `${evaluation.total_score} / 100 (${evaluation.scorer_count} organizatör)` : 'Henüz puanlanmadı'}</strong>
                    {' · '}Güncel karar: <strong>{outcomeLabel(evaluation.current_outcome, evaluation.waitlist_position)}</strong>
                </p>
                <p>
                    Öncelikler: {evaluation.previously_rejected ? 'Önceki yıl reddedildi' : 'Önceki ret yok'} · {evaluation.priority_class ? 'Öncelikli sınıf' : 'Standart sınıf'}
                </p>
            </div>

            <dl className="divide-y divide-slate-200">
                <div className="grid gap-1 py-2 sm:grid-cols-2"><dt>Ad soyad</dt><dd>{app.full_name}</dd></div>
                <div className="grid gap-1 py-2 sm:grid-cols-2"><dt>Öğrenci no</dt><dd>{app.student_number}</dd></div>
                <div className="grid gap-1 py-2 sm:grid-cols-2"><dt>Üniversite e-postası</dt><dd>{app.university_email}</dd></div>
                <div className="grid gap-1 py-2 sm:grid-cols-2"><dt>Telefon</dt><dd>{app.phone}</dd></div>
                <div className="grid gap-1 py-2 sm:grid-cols-2"><dt>Fakülte / Bölüm</dt><dd>{app.faculty_name} / {app.department_name}</dd></div>
                <div className="grid gap-1 py-2 sm:grid-cols-2"><dt>Sınıf / GNO</dt><dd>{app.class_year}. sınıf · {app.grade_average}</dd></div>
                <div className="grid gap-1 py-2 sm:grid-cols-2"><dt>Kategori</dt><dd>{app.category}</dd></div>
                <div className="grid gap-1 py-2 sm:grid-cols-2"><dt>Durum</dt><dd>{statusLabels[app.status] ?? app.status}</dd></div>
                <div className="grid gap-1 py-2 sm:grid-cols-2"><dt>Form sürümü</dt><dd>v{app.form_version_no}</dd></div>
            </dl>

            <section className="space-y-3 border-t border-slate-300 pt-4">
                <h2 className="text-lg font-semibold">Dinamik form yanıtları</h2>
                {answers.length === 0 ? (
                    <p>Ek yanıt girilmemiş.</p>
                ) : (
                    <dl className="divide-y divide-slate-200">
                        {answers.map((ans) => (
                            <div key={ans.field_id} className="grid gap-1 py-2 sm:grid-cols-2">
                                <dt>{ans.label}</dt>
                                <dd className="whitespace-pre-wrap">{formatAnswer(ans.value)}</dd>
                            </div>
                        ))}
                    </dl>
                )}
            </section>

            <section className="space-y-3 border-t border-slate-300 pt-4">
                <div className="flex flex-wrap items-center justify-between gap-3">
                    <h2 className="text-lg font-semibold">GitHub bilgisi</h2>
                    {evaluation.is_organizer && evaluation.github_username && (
                        <Form action={`${base}/basvurular/${app.id}/github-yenile`} method="post">
                            {({ processing }) => (
                                <Submit processing={processing}>GitHub bilgisini yenile</Submit>
                            )}
                        </Form>
                    )}
                </div>
                {!evaluation.github_username && !evaluation.github ? (
                    <p className="text-sm text-slate-600">Geçerli bir GitHub kullanıcı adı bulunmuyor.</p>
                ) : !evaluation.github ? (
                    <p className="text-sm text-slate-600">
                        Kullanıcı adı: <strong>{evaluation.github_username}</strong> — Henüz sorgulanmadı.
                    </p>
                ) : evaluation.github.status === 'ok' ? (
                    <p className="text-sm">
                        Kullanıcı: <strong>{evaluation.github.username}</strong> · Herkese açık depo: <strong>{evaluation.github.public_repos}</strong> · Takipçi: <strong>{evaluation.github.followers}</strong>
                    </p>
                ) : evaluation.github.status === 'not_found' ? (
                    <p className="text-sm text-amber-800">
                        GitHub kullanıcısı ({evaluation.github.username}) bulunamadı.
                    </p>
                ) : (
                    <p className="text-sm text-amber-800">
                        GitHub API şu anda erişilemiyor ({evaluation.github.username}); değerlendirme elle devam edebilir.
                    </p>
                )}
            </section>

            {evaluation.is_organizer && (
                <>
                    <section className="space-y-3 border-t border-slate-300 pt-4">
                        <h2 className="text-lg font-semibold">
                            Bağımsız puanlama {evaluation.active_rubric > 0 ? `(Sürüm v${evaluation.active_rubric})` : ''}
                        </h2>
                        {criteria.length === 0 ? (
                            <p className="text-sm text-slate-600">
                                Puanlama için önce <Link className="underline" href={`${base}/kriterler`}>değerlendirme kriterleri</Link> yayınlayın.
                            </p>
                        ) : (
                            <Form action={`${base}/basvurular/${app.id}/puanlar`} method="post" className="max-w-xl space-y-3">
                                {({ processing }) => (
                                    <>
                                        <input type="hidden" name="scores_json" value={serializedScores} />
                                        {criteria.map((c) => (
                                            <label key={c.id} className="block space-y-1">
                                                <span>
                                                    {c.label} (0 - {c.max_score}, ağırlık %{c.weight})
                                                </span>
                                                <input
                                                    className={inputClass}
                                                    value={scoreMap[c.id] ?? ''}
                                                    onChange={(e) => setScoreMap({ ...scoreMap, [c.id]: e.target.value })}
                                                    placeholder={`0 - ${c.max_score}`}
                                                />
                                            </label>
                                        ))}
                                        <Submit processing={processing}>Puanlarımı kaydet</Submit>
                                    </>
                                )}
                            </Form>
                        )}
                    </section>

                    <section className="space-y-3 border-t border-slate-300 pt-4">
                        <h2 className="text-lg font-semibold">
                            Özel notlar ({evaluation.notes_shared ? 'Organizatörler arası paylaşımlı' : 'Yalnız size özel'})
                        </h2>
                        <Form action={`${base}/basvurular/${app.id}/notlar`} method="post" className="max-w-xl space-y-3" resetOnSuccess>
                            {({ processing }) => (
                                <>
                                    <label className="block space-y-1">
                                        <span>Yeni not</span>
                                        <textarea className={inputClass} name="body" rows={3} maxLength={4000} required />
                                    </label>
                                    <Submit processing={processing}>Not ekle</Submit>
                                </>
                            )}
                        </Form>
                        {notes.length === 0 ? (
                            <p className="text-sm text-slate-600">Henüz not eklenmedi.</p>
                        ) : (
                            <ul className="space-y-2">
                                {notes.map((n) => (
                                    <li key={n.id} className="rounded border border-slate-200 p-3 text-sm">
                                        <p className="font-medium">{n.author_name}{n.is_mine ? ' (Siz)' : ''}</p>
                                        <p className="whitespace-pre-wrap">{n.body}</p>
                                    </li>
                                ))}
                            </ul>
                        )}
                    </section>

                    <section className="space-y-3 border-t border-slate-300 pt-4">
                        <h2 className="text-lg font-semibold">Seçim kararı ve geçmişi</h2>
                        {evaluation.selection_open ? (
                            <Form action={`${base}/basvurular/${app.id}/karar`} method="post" className="max-w-xl space-y-3" resetOnSuccess>
                                {({ processing }) => (
                                    <>
                                        <div className="grid gap-3 sm:grid-cols-2">
                                            <label className="block space-y-1">
                                                <span>Karar</span>
                                                <select
                                                    className={inputClass}
                                                    name="outcome"
                                                    value={decisionOutcome}
                                                    onChange={(e) => setDecisionOutcome(e.target.value)}
                                                    required
                                                >
                                                    <option value="selected">Asil (Kabul)</option>
                                                    <option value="waitlisted">Yedek</option>
                                                    <option value="rejected">Reddedildi</option>
                                                </select>
                                            </label>
                                            {decisionOutcome === 'waitlisted' && (
                                                <label className="block space-y-1">
                                                    <span>Yedek sırası</span>
                                                    <input
                                                        className={inputClass}
                                                        name="waitlist_position"
                                                        type="number"
                                                        min={1}
                                                        required
                                                    />
                                                </label>
                                            )}
                                        </div>
                                        <label className="block space-y-1">
                                            <span>Gerekçe (zorunlu)</span>
                                            <textarea className={inputClass} name="reason" rows={2} maxLength={1000} required />
                                        </label>
                                        <Submit processing={processing}>Kararı kaydet</Submit>
                                    </>
                                )}
                            </Form>
                        ) : (
                            <p className="text-sm text-amber-800">
                                Seçim kararı yalnızca başvuru penceresi kapandıktan sonra ve sonuç yayınlanmadan önce verilebilir.
                            </p>
                        )}

                        {decisions.length === 0 ? (
                            <p className="text-sm text-slate-600">Henüz seçim kararı verilmedi.</p>
                        ) : (
                            <ul className="space-y-2">
                                {decisions.map((d) => (
                                    <li key={d.id} className="rounded border border-slate-200 p-3 text-sm">
                                        <p className="font-medium">
                                            {outcomeLabel(d.outcome, d.waitlist_position)} · {d.organizer_name}
                                        </p>
                                        <p>{d.reason}</p>
                                    </li>
                                ))}
                            </ul>
                        )}
                    </section>
                </>
            )}
        </Shell>
    );
}
