import { Form, Link, useForm } from '@inertiajs/react';
import { type FormEvent, useState } from 'react';
import { Dugme, dugmeSiniflari, DurumRozeti, durumTonu, Kart, type RozetTon, Uyari } from '../../components/Arayuz';
import { kategoriAdi } from '../../components/Etkinlik';
import { Errors, kamusalButtonClass, kamusalInputClass, Shell } from '../../components/Kimlik';
import { OnayDugmesi } from '../../components/OnayDugmesi';
import { formatDate } from '../../components/Sosyal';
import { YuklemeDurumu } from '../../components/YuklemeDurumu';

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
    selection_at: string | null;
    time_zone: string;
};

const statusLabels: Record<string, string> = {
    draft: 'Taslak',
    submitted: 'Gönderildi',
    withdrawn: 'Geri çekildi',
};

function applicationStatusTone(status: ApplicationDetail['status']): RozetTon {
    if (status === 'submitted') return 'basari';
    if (status === 'withdrawn') return 'hata';
    return 'altin';
}

function initialAnswers(app: ApplicationDetail | null): Record<string, unknown> {
    const out: Record<string, unknown> = {};
    for (const ans of app?.answers ?? []) {
        out[ans.field_key] = ans.value;
    }
    return out;
}

export default function Basvurum({ workspace, readOnly }: { workspace: Workspace; readOnly: boolean }) {
    const { event, application: app, email } = workspace;
    // Hesapla açılan görünüm yalnız okunur; değişiklik e-posta doğrulaması ister.
    const windowOpen = workspace.window_open && !readOnly;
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
        <Shell
            variant="kamusal"
            zone="liman"
            title="Başvurum"
            sekme={`${event.name} — Başvurum`}
            description={readOnly ? 'Başvurunuzun durumunu ve gönderdiğiniz bilgileri buradan takip edin.' : 'Başvuru bilgilerinizi doldurun, güncelleyin ve durumunuzu buradan takip edin.'}
            meta={
                <>
                    <Link
                        href={base}
                        className="inline-flex min-h-10 items-center gap-1.5 text-xs font-medium text-[rgba(var(--murekkep-rgb),0.82)] no-underline transition hover:text-altin"
                    >
                        <span aria-hidden="true">←</span>
                        <span>{event.name}</span>
                    </Link>
                    <span className="font-mono text-altin">{event.event_year}</span>
                </>
            }
        >
            <Kart padding="lg" className="space-y-4">
                <div className="flex flex-col gap-4 md:flex-row md:items-center md:justify-between">
                    <div className="min-w-0 space-y-2.5">
                        <div className="flex flex-wrap items-center gap-2">
                            <DurumRozeti ton={workspace.window_open ? 'basari' : 'uyari'}>
                                {workspace.window_open ? 'Başvuru penceresi açık' : 'Başvuru penceresi kapalı'}
                            </DurumRozeti>
                            {app && (
                                <DurumRozeti ton={applicationStatusTone(app.status)}>
                                    {statusLabels[app.status] ?? app.status}
                                </DurumRozeti>
                            )}
                            {app && (
                                <DurumRozeti ton={durumTonu(app.selection_outcome)}>
                                    Seçim sonucu: {app.selection_outcome}
                                </DurumRozeti>
                            )}
                        </div>
                        <p className="break-all text-sm text-[rgba(var(--murekkep-rgb),0.82)]">
                            {readOnly ? 'E-posta' : 'Doğrulanan e-posta'}:{' '}
                            <strong className="font-mono font-semibold text-gece-murekkep">{email}</strong>
                        </p>
                        {app?.status === 'submitted' && workspace.selection_at && (
                            <p className="text-sm text-[rgba(var(--murekkep-rgb),0.82)]">
                                Seçim sonucunuz bu sayfada açıklanacak: <strong>{formatDate(workspace.selection_at, workspace.time_zone)}</strong>
                            </p>
                        )}
                    </div>
                    <div className="flex shrink-0 flex-wrap items-center gap-2.5">
                        {app?.has_transcript && (
                            <a
                                className={dugmeSiniflari('ikincil', 'sm', '', true)}
                                href={`/basvurular/${app.id}/transkript`}
                            >
                                Transkriptimi indir
                            </a>
                        )}
                        {readOnly ? workspace.window_open && (
                            <Link className={dugmeSiniflari('ikincil', 'sm', '', true)} href={`${base}/basvuru`}>Düzenlemek için e-postanızı doğrulayın</Link>
                        ) : <Form action={`${base}/basvuru/cikis`} method="post">
                            {({ processing }) => (
                                <Dugme type="submit" variant="ikincil" size="sm" disabled={processing}>
                                    Başvuru oturumunu kapat
                                </Dugme>
                            )}
                        </Form>}
                    </div>
                </div>
            </Kart>

            {!workspace.window_open && (
                <Uyari ton="uyari">
                    Başvuru penceresi kapalı olduğu için başvuru oluşturulamaz veya değiştirilemez.
                </Uyari>
            )}

            {(windowOpen || app) && (
                <form onSubmit={handleSubmit} className="space-y-6">
                    <Errors errors={form.errors} />
                    <fieldset disabled={!windowOpen} className="space-y-6 border-0 bg-transparent p-0">
                        <Kart padding="lg" className="space-y-5">
                            <div className="border-b border-[rgba(var(--murekkep-rgb),0.12)] pb-3">
                                <h2 className="font-baslik text-lg font-bold text-gece-murekkep">Kişisel ve akademik bilgiler</h2>
                            </div>
                            <div className="grid gap-4 md:grid-cols-2">
                                <label className="block space-y-1.5 md:col-span-2">
                                    <span>Ad soyad</span>
                                    <input
                                        className={kamusalInputClass}
                                        value={form.data.full_name}
                                        onChange={(e) => form.setData('full_name', e.target.value)}
                                        maxLength={150}
                                        required
                                    />
                                </label>
                                <label className="block space-y-1.5">
                                    <span>Öğrenci numarası</span>
                                    <input
                                        className={kamusalInputClass}
                                        value={form.data.student_number}
                                        onChange={(e) => form.setData('student_number', e.target.value)}
                                        maxLength={32}
                                        required
                                    />
                                </label>
                                <label className="block space-y-1.5">
                                    <span>Telefon</span>
                                    <input
                                        className={kamusalInputClass}
                                        value={form.data.phone}
                                        onChange={(e) => form.setData('phone', e.target.value)}
                                        maxLength={30}
                                        required
                                    />
                                </label>
                                <label className="block space-y-1.5">
                                    <span>Fakülte / Yüksekokul</span>
                                    <select
                                        className={kamusalInputClass}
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
                                <label className="block space-y-1.5">
                                    <span>Bölüm</span>
                                    <select
                                        className={kamusalInputClass}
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
                                <label className="block space-y-1.5">
                                    <span>Sınıf</span>
                                    <select
                                        className={kamusalInputClass}
                                        value={form.data.class_year}
                                        onChange={(e) => form.setData('class_year', e.target.value)}
                                        required
                                    >
                                        {[1, 2, 3, 4, 5, 6].map((y) => (
                                            <option key={y} value={y}>{y}. sınıf</option>
                                        ))}
                                    </select>
                                </label>
                                <label className="block space-y-1.5">
                                    <span>Genel not ortalaması (0.00 - 4.00)</span>
                                    <input
                                        className={kamusalInputClass}
                                        value={form.data.grade_average}
                                        onChange={(e) => form.setData('grade_average', e.target.value)}
                                        placeholder="3.25"
                                        required
                                    />
                                </label>
                            </div>
                        </Kart>

                        <Kart padding="lg" className="space-y-5">
                            <div className="border-b border-[rgba(var(--murekkep-rgb),0.12)] pb-3">
                                <h2 className="font-baslik text-lg font-bold text-gece-murekkep">Kategori</h2>
                            </div>
                            <div className="grid gap-4 md:grid-cols-2">
                                <label className="block space-y-1.5">
                                    <span>Kategori</span>
                                    <select
                                        className={kamusalInputClass}
                                        value={form.data.category}
                                        onChange={(e) => form.setData('category', e.target.value)}
                                        required
                                    >
                                        <option value="">Kategori seçin</option>
                                        {categories.map((c) => (
                                            <option key={c} value={c}>{kategoriAdi(c)}</option>
                                        ))}
                                    </select>
                                </label>
                            </div>
                        </Kart>

                        <Kart padding="lg" className="space-y-5">
                            <div className="border-b border-[rgba(var(--murekkep-rgb),0.12)] pb-3">
                                <h2 className="font-baslik text-lg font-bold text-gece-murekkep">Transkript</h2>
                            </div>
                            <label className="block space-y-2">
                                <span>
                                    Transkript (PDF, en fazla 10 MB)
                                    {app ? ' — Yeni dosya seçmezseniz mevcut dosya korunur' : ''}
                                </span>
                                <input
                                    className={`${kamusalInputClass} max-w-full py-2 file:mr-3 file:min-h-8 file:rounded-md file:border-0 file:bg-gece-yuzey-acik file:px-3 file:py-1 file:text-xs file:font-semibold file:text-gece-murekkep hover:file:bg-vurgu hover:file:text-gece`}
                                    type="file"
                                    accept="application/pdf,.pdf"
                                    onChange={(e) => form.setData('transcript', e.target.files?.[0] ?? null)}
                                    required={!app}
                                />
                            </label>
                        </Kart>

                        {fields.length > 0 && (
                            <Kart padding="lg" className="space-y-5">
                                <div className="border-b border-[rgba(var(--murekkep-rgb),0.12)] pb-3">
                                    <h2 className="font-baslik text-lg font-bold text-gece-murekkep">Ek bilgiler</h2>
                                </div>
                                <div className="grid gap-4 md:grid-cols-2">
                                    {fields.map((field) => {
                                        const val = answers[field.field_key];
                                        const isFullWidth = field.field_type === 'text' || field.field_type === 'multi_choice';
                                        return (
                                            <div key={field.id} className={`space-y-1.5 ${isFullWidth ? 'md:col-span-2' : ''}`}>
                                                <label className="block space-y-1.5">
                                                    <span>
                                                        {field.label}
                                                        {field.is_required ? (
                                                            <span className="ml-0.5 text-vurgu" aria-hidden="true">*</span>
                                                        ) : null}
                                                    </span>
                                                    {field.field_type === 'text' && (
                                                        <textarea
                                                            className={`${kamusalInputClass} min-h-24`}
                                                            value={typeof val === 'string' ? val : ''}
                                                            onChange={(e) => updateAnswer(field.field_key, e.target.value)}
                                                            required={field.is_required}
                                                        />
                                                    )}
                                                    {field.field_type === 'url' && (
                                                        <input
                                                            className={kamusalInputClass}
                                                            type="url"
                                                            placeholder="https://..."
                                                            value={typeof val === 'string' ? val : ''}
                                                            onChange={(e) => updateAnswer(field.field_key, e.target.value)}
                                                            required={field.is_required}
                                                        />
                                                    )}
                                                    {field.field_type === 'number' && (
                                                        <input
                                                            className={kamusalInputClass}
                                                            type="number"
                                                            step="any"
                                                            value={val !== undefined && val !== null ? String(val) : ''}
                                                            onChange={(e) => updateAnswer(field.field_key, e.target.value)}
                                                            required={field.is_required}
                                                        />
                                                    )}
                                                    {field.field_type === 'boolean' && (
                                                        <select
                                                            className={kamusalInputClass}
                                                            value={val === true ? 'true' : val === false ? 'false' : ''}
                                                            onChange={(e) =>
                                                                updateAnswer(
                                                                    field.field_key,
                                                                    e.target.value === '' ? '' : e.target.value === 'true',
                                                                )
                                                            }
                                                            required={field.is_required}
                                                        >
                                                            <option value="">Seçin</option>
                                                            <option value="true">Evet</option>
                                                            <option value="false">Hayır</option>
                                                        </select>
                                                    )}
                                                    {field.field_type === 'choice' && (
                                                        <select
                                                            className={kamusalInputClass}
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
                                                    <div className="flex flex-wrap gap-2.5 pt-1">
                                                        {(field.options?.choices ?? []).map((choice) => {
                                                            const checked = Array.isArray(val) && val.includes(choice);
                                                            return (
                                                                <label
                                                                    key={choice}
                                                                    className="inline-flex min-h-10 cursor-pointer items-center gap-2 rounded-lg border border-[rgba(var(--murekkep-rgb),0.16)] bg-gece-yuzey px-3.5 py-2 text-sm text-gece-murekkep transition hover:border-altin/50"
                                                                >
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
                            </Kart>
                        )}

                        {windowOpen && (
                            <div className="space-y-3">
                                <YuklemeDurumu progress={form.progress} />
                                <div className="flex flex-wrap items-center justify-end gap-3">
                                    <button
                                        type="submit"
                                        className={`${kamusalButtonClass} w-full sm:w-auto sm:min-w-52`}
                                        disabled={form.processing}
                                    >
                                        {app ? 'Başvuruyu güncelle' : 'Başvuruyu gönder'}
                                    </button>
                                </div>
                            </div>
                        )}
                    </fieldset>
                </form>
            )}

            {app && windowOpen && app.status !== 'withdrawn' && (
                <section className="rounded-xl border border-hata-cizgi bg-hata-zemin p-5 sm:p-6">
                    <div className="flex flex-col gap-4 sm:flex-row sm:items-center sm:justify-between">
                        <div className="space-y-1">
                            <h2 className="font-baslik text-base font-bold text-hata">Başvuruyu geri çek</h2>
                            <p className="text-sm text-hata">
                                Başvurunuzu geri çektiğinizde değerlendirme sürecinden çıkarılır.
                            </p>
                        </div>
                        <Form action={`${base}/basvurum/geri-cek`} method="post" className="shrink-0">
                            {({ processing }) => (
                                <OnayDugmesi disabled={processing} baslik="Başvurunuz geri çekilsin mi?" aciklama="Başvurunuz değerlendirme sürecinden çıkarılır." onayMetni="Geri çek">Başvuruyu geri çek</OnayDugmesi>
                            )}
                        </Form>
                    </div>
                </section>
            )}
        </Shell>
    );
}
