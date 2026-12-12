import { Form, Link } from '@inertiajs/react';
import { EventErrors, management, Submit } from '../../components/Etkinlik';
import { inputClass, Shell } from '../../components/Kimlik';
import { formatDate } from '../../components/Sosyal';

type Template = {
    kind: string; label: string; placeholders: string[]; default_subject: string; default_body: string; custom: boolean;
    version: number; subject: string; body: string; updated_at: string | null; preview_subject: string; preview_text: string;
};
type Page = { event: { id: number; name: string; status: string }; templates: Template[] };

export default function EpostaSablonlari({ page }: { page: Page }) {
    const base = `${management}/${page.event.id}`;
    const action = base + '/eposta-sablonlari';
    const readOnly = page.event.status === 'archived';
    return (
        <Shell title={`E-posta şablonları · ${page.event.name}`}>
            <Link className="underline" href={base}>Etkinlik yönetimi</Link>
            <p className="text-sm">
                Şablonlarda yalnız listelenen yer tutucular kullanılabilir. Değerler HTML olarak yorumlanmaz; gövde her zaman {'{{baglanti}}'} içermelidir.
            </p>
            <EventErrors />
            {page.templates.map((t) => (
                <section key={t.kind} className="space-y-3 border-t border-slate-300 pt-5">
                    <h2 className="text-lg font-semibold">{t.label}</h2>
                    <p className="text-sm">
                        {t.custom ? `Özel şablon v${t.version}` : 'Varsayılan şablon'}{t.updated_at && ` · ${formatDate(t.updated_at)}`} ·
                        yer tutucular: {t.placeholders.map((p) => `{{${p}}}`).join(', ')}
                    </p>
                    <Form key={t.kind + t.version} action={action} method="post" className="space-y-3">
                        {({ processing }) => (
                            <fieldset className="space-y-3" disabled={readOnly}>
                                <input type="hidden" name="kind" value={t.kind} />
                                <label className="block space-y-1"><span>Konu</span>
                                    <input className={inputClass} name="subject" defaultValue={t.subject || t.default_subject} maxLength={200} required />
                                </label>
                                <label className="block space-y-1"><span>Gövde</span>
                                    <textarea className={inputClass} name="body" defaultValue={t.body || t.default_body} rows={6} maxLength={5000} required />
                                </label>
                                {!readOnly && <Submit processing={processing}>Kaydet</Submit>}
                            </fieldset>
                        )}
                    </Form>
                    {t.custom && !readOnly && (
                        <Form action={action} method="post">
                            {({ processing }) => (
                                <>
                                    <input type="hidden" name="kind" value={t.kind} />
                                    <input type="hidden" name="reset" value="1" />
                                    <Submit processing={processing}>Varsayılana döndür</Submit>
                                </>
                            )}
                        </Form>
                    )}
                    <details className="rounded bg-slate-100 p-3 text-sm">
                        <summary>Örnek değerlerle önizleme</summary>
                        <p className="mt-2 font-medium">{t.preview_subject}</p>
                        <p className="whitespace-pre-line">{t.preview_text}</p>
                    </details>
                </section>
            ))}
        </Shell>
    );
}
