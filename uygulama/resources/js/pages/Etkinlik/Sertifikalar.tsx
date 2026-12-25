import { Form, Link } from '@inertiajs/react';
import { EventErrors, management, Submit } from '../../components/Etkinlik';
import { inputClass, Shell } from '../../components/Kimlik';
import { formatDate } from '../../components/Sosyal';
import { OnayDugmesi } from '../../components/OnayDugmesi';

type Template = { version: number; title: string; body: string; signer_name: string; signer_title: string; created_at: string | null };
type Kind = { kind: string; label: string; template: Template; eligible_count: number; issued_count: number; revoked_count: number; pending: boolean; can_issue: boolean; no_attendance: string[] };
type Certificate = {
    id: number; number: string; kind: string; recipient_name: string; achievement: string; issued_at: string;
    revoked_at: string | null; revoke_reason: string | null;
};
type Batch = {
    id: number; kind: string; status: 'queued' | 'completed' | 'failed'; issued_count: number; skipped_count: number;
    requested_at: string; finished_at: string | null; last_error: string | null;
};
type Page = {
    event: { id: number; name: string; status: string }; time_zone: string; can_issue: boolean;
    rules: { devam_esigi_yuzde: number; teslim_zorunlu: boolean; juri_tum_degerlendirmeler: boolean };
    placeholders: string[]; kinds: Kind[]; certificates: Certificate[]; batches: Batch[];
};

const batchStatuses: Record<Batch['status'], string> = { queued: 'Kuyrukta', completed: 'Tamamlandı', failed: 'Başarısız' };
const sectionClass = 'space-y-4 border-t border-cizgi pt-5';

function TemplateForm({ base, kind, disabled }: { base: string; kind: Kind; disabled: boolean }) {
    const t = kind.template;
    return (
        <Form key={kind.kind + t.version} action={base + '/sablonlar'} method="post" className="space-y-3">
            {({ processing }) => (
                <fieldset className="space-y-3" disabled={disabled}>
                    <input type="hidden" name="kind" value={kind.kind} />
                    <label className="block space-y-1"><span>Başlık</span>
                        <input className={inputClass} name="title" defaultValue={t.title} maxLength={120} required />
                    </label>
                    <label className="block space-y-1"><span>Metin</span>
                        <textarea className={inputClass} name="body" defaultValue={t.body} rows={4} maxLength={1200} required />
                    </label>
                    <div className="grid gap-3 sm:grid-cols-2">
                        <label className="block space-y-1"><span>İmzalayan</span>
                            <input className={inputClass} name="signer_name" defaultValue={t.signer_name} maxLength={120} required />
                        </label>
                        <label className="block space-y-1"><span>Unvan</span>
                            <input className={inputClass} name="signer_title" defaultValue={t.signer_title} maxLength={120} required />
                        </label>
                    </div>
                    {!disabled && <Submit processing={processing}>Şablonun yeni sürümünü kaydet</Submit>}
                </fieldset>
            )}
        </Form>
    );
}

export default function Sertifikalar({ page }: { page: Page }) {
    const base = `${management}/${page.event.id}/sertifikalar`;
    const canEdit = page.can_issue && page.event.status === 'published';
    const labels = Object.fromEntries(page.kinds.map((k) => [k.kind, k.label]));
    return (
        <Shell title={`Sertifikalar · ${page.event.name}`}>
            <Link className="underline" href={`${management}/${page.event.id}`}>Etkinlik yönetimi</Link>
            <EventErrors />
            <p className="text-sm">
                Koşullar: devam eşiği %{page.rules.devam_esigi_yuzde} · teslim {page.rules.teslim_zorunlu ? 'zorunlu' : 'zorunlu değil'} ·
                jüri belgesi için {page.rules.juri_tum_degerlendirmeler ? 'tüm değerlendirmeler onaylı olmalı' : 'en az bir onaylı değerlendirme yeterli'}.
                Ayarlardaki "sertifika_kosullari" ile değiştirilir. Şablon yer tutucuları: {page.placeholders.map((p) => `{{${p}}}`).join(', ')}.
            </p>
            {page.kinds.map((kind) => (
                <section key={kind.kind} className={sectionClass}>
                    <h2 className="text-lg font-semibold">{kind.label}</h2>
                    <p className="text-sm">
                        Şablon {kind.template.version ? `v${kind.template.version}` : 'varsayılan'} · koşulu sağlayan {kind.eligible_count} ·
                        düzenlenen {kind.issued_count} · iptal {kind.revoked_count}
                    </p>
                    <TemplateForm base={base} kind={kind} disabled={!canEdit} />
                    {kind.no_attendance.length > 0 && <ul className="text-sm">{kind.no_attendance.map((name, i) => <li key={i}>{name} · Yoklama yok</li>)}</ul>}
                    {kind.can_issue && (
                        <Form action={base + '/uret'} method="post">
                            {({ processing }) => (
                                <>
                                    <input type="hidden" name="kind" value={kind.kind} />
                                    <Submit processing={processing || kind.pending}>{kind.pending ? 'Üretim sürüyor' : 'Belgeleri üret'}</Submit>
                                </>
                            )}
                        </Form>
                    )}
                </section>
            ))}
            <section className={sectionClass}>
                <h2 className="text-lg font-semibold">Düzenlenen belgeler</h2>
                {page.certificates.length === 0 && <p>Henüz belge düzenlenmedi.</p>}
                <ul className="divide-y divide-cizgi">
                    {page.certificates.map((c) => (
                        <li key={c.id} className="space-y-2 py-3">
                            <p>
                                <span className="font-mono">{c.number}</span> · {labels[c.kind] ?? c.kind} · {c.recipient_name} ·{' '}
                                {formatDate(c.issued_at, page.time_zone)}
                            </p>
                            {c.achievement && <p className="text-sm">{c.achievement}</p>}
                            {c.revoked_at ? (
                                <p className="text-sm text-hata">İptal edildi ({formatDate(c.revoked_at, page.time_zone)}): {c.revoke_reason}</p>
                            ) : (
                                <Form action={`${base}/${c.id}/iptal`} method="post" className="flex flex-wrap items-end gap-3">
                                    {({ processing }) => (
                                        <>
                                            <label className="block w-full space-y-1 sm:w-96"><span>İptal gerekçesi</span>
                                                <input className={inputClass} name="reason" maxLength={500} required />
                                            </label>
                                            <OnayDugmesi disabled={processing} baslik="Belge iptal edilsin mi?" aciklama="Doğrulama sayfasında geçersiz görünür. İptal geri alınamaz ve aynı kişiye bu belge yeniden üretilemez." onayMetni="Belgeyi iptal et">Belgeyi iptal et</OnayDugmesi>
                                        </>
                                    )}
                                </Form>
                            )}
                        </li>
                    ))}
                </ul>
            </section>
            {page.batches.length > 0 && (
                <section className={sectionClass}>
                    <h2 className="text-lg font-semibold">Üretim geçmişi</h2>
                    <ul className="divide-y divide-cizgi text-sm">
                        {page.batches.map((b) => (
                            <li key={b.id} className="py-2">
                                {labels[b.kind] ?? b.kind} · {batchStatuses[b.status]} · {formatDate(b.requested_at, page.time_zone)} ·
                                düzenlenen {b.issued_count} · atlanan {b.skipped_count}{b.last_error && ` · ${b.last_error}`}
                            </li>
                        ))}
                    </ul>
                </section>
            )}
        </Shell>
    );
}
