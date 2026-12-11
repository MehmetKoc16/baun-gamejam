import { Link } from '@inertiajs/react';
import { management, type ManagedEvent } from '../../components/Etkinlik';
import { Shell } from '../../components/Kimlik';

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

type Props = {
    event: ManagedEvent;
    application: ApplicationDetail;
    canDownloadTranscript: boolean;
};

const statusLabels: Record<string, string> = {
    draft: 'Taslak',
    submitted: 'Gönderildi',
    withdrawn: 'Geri çekildi',
};

function formatAnswer(value: unknown): string {
    if (Array.isArray(value)) return value.join(', ');
    if (typeof value === 'boolean') return value ? 'Evet' : 'Hayır';
    return String(value ?? '');
}

export default function BasvuruDetay({ event, application: app, canDownloadTranscript }: Props) {
    const base = `${management}/${event.id}`;
    const answers = app.answers ?? [];

    return (
        <Shell title={`${event.name} — Başvuru #${app.id}`}>
            <div className="flex flex-wrap items-center gap-4">
                <Link className="underline" href={`${base}/basvurular`}>Tüm başvurular</Link>
                {canDownloadTranscript && app.has_transcript && (
                    <a
                        className="rounded bg-slate-900 px-4 py-2 text-sm font-medium text-white"
                        href={`${base}/basvurular/${app.id}/transkript`}
                    >
                        Transkript indir (PDF)
                    </a>
                )}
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
        </Shell>
    );
}
