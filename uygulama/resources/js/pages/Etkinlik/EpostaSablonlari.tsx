import { Form } from '@inertiajs/react';
import { Alan, Kart, Uyari } from '../../components/Arayuz';
import { EventErrors, management, Submit } from '../../components/Etkinlik';
import { inputClass, Shell } from '../../components/Kimlik';
import { OnayDugmesi } from '../../components/OnayDugmesi';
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
            <Uyari ton="bilgi">
                Gövdede {'{{baglanti}}'} yer almalı. Başvuru hatırlatmasının gövdesine {'{{etkinlik}}'} ve {'{{son_tarih}}'} de ekleyin.
            </Uyari>
            <EventErrors />
            {page.templates.map((t) => (
                <Kart key={t.kind} className="min-w-0 space-y-3">
                    <h2 className="text-lg font-semibold">{t.label}</h2>
                    <p className="wrap-anywhere text-sm">
                        {t.custom ? `Özel şablon v${t.version}` : 'Varsayılan şablon'}{t.updated_at && ` · ${formatDate(t.updated_at)}`} ·
                        yer tutucular: {t.placeholders.map((p) => `{{${p}}}`).join(', ')}
                    </p>
                    <Form key={t.kind + t.version} action={action} method="post" className="space-y-3">
                        {({ processing }) => (
                            <fieldset className="min-w-0 space-y-3" disabled={readOnly}>
                                <input type="hidden" name="kind" value={t.kind} />
                                <Alan label="Konu" htmlFor={`konu-${t.kind}`} required>
                                    <input id={`konu-${t.kind}`} className={inputClass} name="subject" defaultValue={t.subject || t.default_subject} maxLength={200} required />
                                </Alan>
                                <Alan label="Gövde" htmlFor={`govde-${t.kind}`} required>
                                    <textarea id={`govde-${t.kind}`} className={inputClass} name="body" defaultValue={t.body || t.default_body} rows={6} maxLength={5000} required />
                                </Alan>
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
                                    <OnayDugmesi baslik="Varsayılan şablona dön" aciklama="Sonraki e-postalarda varsayılan metin kullanılacak."
                                        onayMetni="Varsayılana dön" disabled={processing} tehlike={false}>
                                        Varsayılana döndür
                                    </OnayDugmesi>
                                </>
                            )}
                        </Form>
                    )}
                    <details className="wrap-anywhere rounded bg-zemin-ikincil p-3 text-sm">
                        <summary>Örnek değerlerle önizleme</summary>
                        <p className="mt-2 font-medium">{t.preview_subject}</p>
                        <p className="whitespace-pre-line">{t.preview_text}</p>
                    </details>
                </Kart>
            ))}
        </Shell>
    );
}
