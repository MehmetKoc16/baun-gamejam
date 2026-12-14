import { Form, Link, useForm } from '@inertiajs/react';
import { type FormEvent, useState } from 'react';
import { buttonClass, Errors, inputClass, Shell } from '../../components/Kimlik';

type Department = { id: number; faculty_id: number; name: string; is_active: boolean };
type Faculty = { id: number; name: string; is_active: boolean; departments: Department[] };
type FormField = {
    id: number;
    field_key: string;
    label: string;
    field_type: 'text' | 'number' | 'boolean' | 'choice' | 'multi_choice' | 'url';
    is_required: boolean;
    sort_order: number;
    options: { choices?: string[] };
};
type FormVersion = { id: number; version_no: number; fields: FormField[] | null };
type AnswerView = { field_id: number; field_key: string; label: string; field_type: string; value: unknown };
type ApplicationDetail = {
    id: number;
    category: string;
    status: 'draft' | 'submitted' | 'withdrawn';
    selection_outcome: string;
    full_name: string;
    phone: string;
    university_email: string;
    student_number: string;
    faculty_id: number;
    department_id: number;
    faculty_name: string;
    department_name: string;
    class_year: number;
    grade_average: string;
    has_transcript: boolean;
    answers: AnswerView[] | null;
};
type Workspace = {
    event: { slug: string; name: string; event_year: number };
    window_open: boolean;
    categories: string[] | null;
    faculties: Faculty[] | null;
    form_version: FormVersion;
    application: ApplicationDetail | null;
    email: string;
};

const statusLabels: Record<string, string> = {
    draft: 'Taslak',
    submitted: 'Gönderildi',
    withdrawn: 'Geri çekildi',
};

function initialAnswers(app: ApplicationDetail | null): Record<string, unknown> {
    const out: Record<string, unknown> = {};
    for (const ans of app?.answers ?? []) {
        out[ans.field_key] = ans.value;
    }
    return out;
}

export default function Basvurum({ workspace }: { workspace: Workspace }) {
    const { event, window_open: windowOpen, application: app, email } = workspace;
    const faculties = workspace.faculties ?? [];
    const categories = workspace.categories ?? [];
    const fields = workspace.form_version?.fields ?? [];
    const base = `/etkinlikler/${event.slug}`;

    const [answers, setAnswers] = useState<Record<string, unknown>>(() => initialAnswers(app));

    const form = useForm<{
        full_name: string;
        student_number: string;
        phone: string;
        faculty_id: string;
        department_id: string;
        class_year: string;
        grade_average: string;
        category: string;
        answers_json: string;
        transcript: File | null;
    }>({
        full_name: app?.full_name ?? '',
        student_number: app?.student_number ?? '',
        phone: app?.phone ?? '',
        faculty_id: app ? String(app.faculty_id) : '',
        department_id: app ? String(app.department_id) : '',
        class_year: app ? String(app.class_year) : '1',
        grade_average: app?.grade_average ?? '',
        category: app?.category ?? (categories[0] ?? ''),
        answers_json: JSON.stringify(initialAnswers(app)),
        transcript: null,
    });

    const selectedFaculty = faculties.find((f) => String(f.id) === form.data.faculty_id);
    const departments = selectedFaculty?.departments ?? [];

    function updateAnswer(key: string, value: unknown) {
        const next = { ...answers, [key]: value };
        setAnswers(next);
        form.setData('answers_json', JSON.stringify(next));
    }

    function toggleMultiChoice(key: string, choice: string) {
        const current = Array.isArray(answers[key]) ? (answers[key] as string[]) : [];
        const next = current.includes(choice) ? current.filter((c) => c !== choice) : [...current, choice];
        updateAnswer(key, next);
    }

    function handleSubmit(e: FormEvent) {
        e.preventDefault();
        const url = app ? `${base}/basvurum/guncelle` : `${base}/basvurum`;
        form.post(url, { forceFormData: true });
    }

    return (
        <Shell title={`${event.name} — Başvurum`}>
            <div className="flex flex-wrap items-center justify-between gap-3 rounded-lg border border-cizgi bg-kart p-4 text-sm">
                <div>
                    <p>Doğrulanan e-posta: <strong>{email}</strong></p>
                    {app && (
                        <p>
                            Başvuru durumu: <strong>{statusLabels[app.status] ?? app.status}</strong> · Seçim sonucu:{' '}
                            <strong>{app.selection_outcome}</strong>
                        </p>
                    )}
                </div>
                <div className="flex flex-wrap items-center gap-3">
                    {app?.has_transcript && (
                        <a className="underline" href={`/basvurular/${app.id}/transkript`}>
                            Transkriptimi indir
                        </a>
                    )}
                    <Form action={`${base}/basvuru/cikis`} method="post">
                        {({ processing }) => (
                            <button type="submit" className="border-0 bg-transparent px-1 text-vurgu-koyu underline hover:bg-transparent hover:text-murekkep" disabled={processing}>
                                Başvuru oturumunu kapat
                            </button>
                        )}
                    </Form>
                </div>
            </div>

            {!windowOpen && (
                <p className="rounded bg-uyari-zemin p-3 text-sm text-uyari">
                    Başvuru penceresi kapalı olduğu için başvuru oluşturulamaz veya değiştirilemez.
                </p>
            )}

            {app && windowOpen && app.status !== 'withdrawn' && (
                <Form action={`${base}/basvurum/geri-cek`} method="post">
                    {({ processing }) => (
                        <button type="submit" className="rounded border border-hata px-3 py-1.5 text-sm text-hata" disabled={processing}>
                            Başvuruyu geri çek
                        </button>
                    )}
                </Form>
            )}

            {(windowOpen || app) && (
                <form onSubmit={handleSubmit} className="max-w-2xl space-y-4">
                    <Errors errors={form.errors} />
                    <fieldset disabled={!windowOpen} className="space-y-4">
                        <label className="block space-y-1">
                            <span>Ad soyad</span>
                            <input
                                className={inputClass}
                                value={form.data.full_name}
                                onChange={(e) => form.setData('full_name', e.target.value)}
                                maxLength={150}
                                required
                            />
                        </label>
                        <div className="grid gap-3 sm:grid-cols-2">
                            <label className="block space-y-1">
                                <span>Öğrenci numarası</span>
                                <input
                                    className={inputClass}
                                    value={form.data.student_number}
                                    onChange={(e) => form.setData('student_number', e.target.value)}
                                    maxLength={32}
                                    required
                                />
                            </label>
                            <label className="block space-y-1">
                                <span>Telefon</span>
                                <input
                                    className={inputClass}
                                    value={form.data.phone}
                                    onChange={(e) => form.setData('phone', e.target.value)}
                                    maxLength={30}
                                    required
                                />
                            </label>
                        </div>
                        <div className="grid gap-3 sm:grid-cols-2">
                            <label className="block space-y-1">
                                <span>Fakülte / Yüksekokul</span>
                                <select
                                    className={inputClass}
                                    value={form.data.faculty_id}
                                    onChange={(e) => {
                                        form.setData('faculty_id', e.target.value);
                                        form.setData('department_id', '');
                                    }}
                                    required
                                >
                                    <option value="">Fakülte seçin</option>
                                    {faculties.map((f) => (
                                        <option key={f.id} value={f.id}>{f.name}</option>
                                    ))}
                                </select>
                            </label>
                            <label className="block space-y-1">
                                <span>Bölüm</span>
                                <select
                                    className={inputClass}
                                    value={form.data.department_id}
                                    onChange={(e) => form.setData('department_id', e.target.value)}
                                    required
                                >
                                    <option value="">Bölüm seçin</option>
                                    {departments.map((d) => (
                                        <option key={d.id} value={d.id}>{d.name}</option>
                                    ))}
                                </select>
                            </label>
                        </div>
                        <div className="grid gap-3 sm:grid-cols-3">
                            <label className="block space-y-1">
                                <span>Sınıf</span>
                                <select
                                    className={inputClass}
                                    value={form.data.class_year}
                                    onChange={(e) => form.setData('class_year', e.target.value)}
                                    required
                                >
                                    {[1, 2, 3, 4, 5, 6].map((y) => (
                                        <option key={y} value={y}>{y}. sınıf</option>
                                    ))}
                                </select>
                            </label>
                            <label className="block space-y-1">
                                <span>Genel not ortalaması (0.00 - 4.00)</span>
                                <input
                                    className={inputClass}
                                    value={form.data.grade_average}
                                    onChange={(e) => form.setData('grade_average', e.target.value)}
                                    placeholder="3.25"
                                    required
                                />
                            </label>
                            <label className="block space-y-1">
                                <span>Kategori</span>
                                <select
                                    className={inputClass}
                                    value={form.data.category}
                                    onChange={(e) => form.setData('category', e.target.value)}
                                    required
                                >
                                    <option value="">Kategori seçin</option>
                                    {categories.map((c) => (
                                        <option key={c} value={c}>{c}</option>
                                    ))}
                                </select>
                            </label>
                        </div>
                        <label className="block space-y-1">
                            <span>Transkript (PDF, en fazla 10 MB){app ? ' — Yeni dosya seçmezseniz mevcut dosya korunur' : ''}</span>
                            <input
                                className={inputClass}
                                type="file"
                                accept="application/pdf,.pdf"
                                onChange={(e) => form.setData('transcript', e.target.files?.[0] ?? null)}
                                required={!app}
                            />
                        </label>

                        {fields.length > 0 && (
                            <div className="space-y-4 border-t border-cizgi pt-4">
                                <h2 className="text-lg font-semibold">Ek bilgiler</h2>
                                {fields.map((field) => {
                                    const val = answers[field.field_key];
                                    return (
                                        <div key={field.id} className="space-y-1">
                                            <label className="block space-y-1">
                                                <span>
                                                    {field.label}
                                                    {field.is_required ? ' *' : ''}
                                                </span>
                                                {field.field_type === 'text' && (
                                                    <textarea
                                                        className={inputClass}
                                                        value={typeof val === 'string' ? val : ''}
                                                        onChange={(e) => updateAnswer(field.field_key, e.target.value)}
                                                        required={field.is_required}
                                                    />
                                                )}
                                                {field.field_type === 'url' && (
                                                    <input
                                                        className={inputClass}
                                                        type="url"
                                                        placeholder="https://..."
                                                        value={typeof val === 'string' ? val : ''}
                                                        onChange={(e) => updateAnswer(field.field_key, e.target.value)}
                                                        required={field.is_required}
                                                    />
                                                )}
                                                {field.field_type === 'number' && (
                                                    <input
                                                        className={inputClass}
                                                        type="number"
                                                        step="any"
                                                        value={val !== undefined && val !== null ? String(val) : ''}
                                                        onChange={(e) => updateAnswer(field.field_key, e.target.value)}
                                                        required={field.is_required}
                                                    />
                                                )}
                                                {field.field_type === 'boolean' && (
                                                    <select
                                                        className={inputClass}
                                                        value={val === true ? 'true' : val === false ? 'false' : ''}
                                                        onChange={(e) => updateAnswer(field.field_key, e.target.value === '' ? '' : e.target.value === 'true')}
                                                        required={field.is_required}
                                                    >
                                                        <option value="">Seçin</option>
                                                        <option value="true">Evet</option>
                                                        <option value="false">Hayır</option>
                                                    </select>
                                                )}
                                                {field.field_type === 'choice' && (
                                                    <select
                                                        className={inputClass}
                                                        value={typeof val === 'string' ? val : ''}
                                                        onChange={(e) => updateAnswer(field.field_key, e.target.value)}
                                                        required={field.is_required}
                                                    >
                                                        <option value="">Seçin</option>
                                                        {(field.options?.choices ?? []).map((choice) => (
                                                            <option key={choice} value={choice}>{choice}</option>
                                                        ))}
                                                    </select>
                                                )}
                                            </label>
                                            {field.field_type === 'multi_choice' && (
                                                <div className="flex flex-wrap gap-3 pt-1">
                                                    {(field.options?.choices ?? []).map((choice) => {
                                                        const checked = Array.isArray(val) && val.includes(choice);
                                                        return (
                                                            <label key={choice} className="inline-flex items-center gap-2 text-sm">
                                                                <input
                                                                    type="checkbox"
                                                                    checked={checked}
                                                                    onChange={() => toggleMultiChoice(field.field_key, choice)}
                                                                />
                                                                <span>{choice}</span>
                                                            </label>
                                                        );
                                                    })}
                                                </div>
                                            )}
                                        </div>
                                    );
                                })}
                            </div>
                        )}

                        {windowOpen && (
                            <button type="submit" className={buttonClass} disabled={form.processing}>
                                {app ? 'Başvuruyu güncelle' : 'Başvuruyu gönder'}
                            </button>
                        )}
                    </fieldset>
                </form>
            )}

            <Link className="underline" href={base}>Etkinlik sayfasına dön</Link>
        </Shell>
    );
}
