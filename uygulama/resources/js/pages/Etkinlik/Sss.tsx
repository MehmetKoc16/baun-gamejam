import { Link, useForm, usePage } from '@inertiajs/react';
import { useRef } from 'react';
import { Alan, BosDurum, dugmeSiniflari, Kart, Uyari } from '../../components/Arayuz';
import { management, type EventSummary } from '../../components/Etkinlik';
import { inputClass, Shell } from '../../components/Kimlik';
import { OnayDugmesi } from '../../components/OnayDugmesi';

type Soru = { question: string; answer: string };

export default function Sss({ event, faqs }: { event: EventSummary; faqs: Soru[] }) {
    const base = `${management}/${event.id}`;
    const readOnly = event.status === 'archived';
    const nextKey = useRef(faqs.length);
    const form = useForm({ faqs: faqs.map((faq, key) => ({ ...faq, key })) });
    const statusError = usePage<{ errors?: { status?: string } }>().props.errors?.status;
    const rows = form.data.faqs;
    const hasRemoval = rows.filter((row) => row.key < faqs.length).length < faqs.length;
    form.transform(({ faqs: items }) => ({ faqs: items.map(({ question, answer }) => ({ question, answer })) }));

    function edit(index: number, field: keyof Soru, value: string) {
        form.setData('faqs', rows.map((row, i) => i === index ? { ...row, [field]: value } : row));
    }

    function move(index: number, shift: number) {
        const moved = [...rows];
        [moved[index], moved[index + shift]] = [moved[index + shift], moved[index]];
        form.clearErrors();
        form.setData('faqs', moved);
    }

    return (
        <Shell title={`${event.name} — Sık sorulan sorular`}>
            <Link href={`${base}/onizleme`} className={dugmeSiniflari('ikincil', 'sm')}>Etkinliği ön izle</Link>
            {readOnly ? (
                <div className="space-y-3">
                    <Uyari>Arşivlenen etkinliğin soruları salt okunur.</Uyari>
                    {faqs.map(({ question, answer }, index) => (
                        <Kart key={index} className="wrap-anywhere">
                            <details>
                                <summary className="cursor-pointer font-semibold">{question}</summary>
                                <p className="mt-2 whitespace-pre-wrap text-sm">{answer}</p>
                            </details>
                        </Kart>
                    ))}
                    {faqs.length === 0 && <BosDurum title="Henüz soru yok" />}
                </div>
            ) : (
                <form className="space-y-4" onSubmit={(e) => {
                    e.preventDefault();
                    form.put(`${base}/sss`, {
                        preserveScroll: true,
                        onSuccess: (page) => {
                            const saved = (page.props.faqs as Soru[]).map((faq, key) => ({ ...faq, key }));
                            nextKey.current = saved.length;
                            form.setData('faqs', saved);
                            form.setDefaults({ faqs: saved });
                        },
                    });
                }}>
                    {(form.errors.faqs || statusError) && <Uyari ton="hata">{form.errors.faqs ?? statusError}</Uyari>}
                    {rows.length === 0 && <BosDurum title="Henüz soru yok" />}
                    {rows.map((row, index) => (
                        <Kart key={row.key} className="min-w-0 space-y-3">
                            <Alan label={`Soru ${index + 1}`} htmlFor={`soru-${row.key}`} required error={form.errors[`faqs.${index}.question`]}>
                                <input id={`soru-${row.key}`} value={row.question} onChange={(e) => edit(index, 'question', e.target.value)}
                                    className={inputClass} required disabled={form.processing} />
                            </Alan>
                            <Alan label="Yanıt" htmlFor={`yanit-${row.key}`} required error={form.errors[`faqs.${index}.answer`]}>
                                <textarea id={`yanit-${row.key}`} rows={3} value={row.answer} onChange={(e) => edit(index, 'answer', e.target.value)}
                                    className={inputClass} required disabled={form.processing} />
                            </Alan>
                            <div className="flex flex-wrap gap-2">
                                <button type="button" className={dugmeSiniflari('ikincil', 'sm')} disabled={form.processing || index === 0}
                                    onClick={() => move(index, -1)} aria-label={`${index + 1}. soruyu yukarı taşı`}>Yukarı</button>
                                <button type="button" className={dugmeSiniflari('ikincil', 'sm')} disabled={form.processing || index === rows.length - 1}
                                    onClick={() => move(index, 1)} aria-label={`${index + 1}. soruyu aşağı taşı`}>Aşağı</button>
                                <button type="button" className={dugmeSiniflari('ikincil', 'sm')} disabled={form.processing}
                                    aria-label={`${index + 1}. soruyu sil`} onClick={() => {
                                        form.clearErrors();
                                        form.setData('faqs', rows.filter((_, i) => i !== index));
                                    }}>Sil</button>
                            </div>
                        </Kart>
                    ))}
                    <div className="flex flex-wrap gap-2">
                        {hasRemoval ? (
                            <OnayDugmesi disabled={form.processing} baslik="Sorular silinsin mi?"
                                aciklama="Listeden çıkardığınız kayıtlı sorular kalıcı olarak silinecek." onayMetni="Kaydet">
                                Kaydet
                            </OnayDugmesi>
                        ) : (
                            <button type="submit" disabled={form.processing || !form.isDirty} className={dugmeSiniflari('birincil', 'md')}>Kaydet</button>
                        )}
                        <button type="button" className={dugmeSiniflari('ikincil', 'md')} disabled={form.processing || rows.length >= 30}
                            onClick={() => form.setData('faqs', [...rows, { key: nextKey.current++, question: '', answer: '' }])}>Soru ekle</button>
                    </div>
                </form>
            )}
        </Shell>
    );
}
