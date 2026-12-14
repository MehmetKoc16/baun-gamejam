import { Form, Link } from '@inertiajs/react';
import { useState } from 'react';
import { EventErrors, management, Submit, type ManagedEvent } from '../../components/Etkinlik';
import { buttonClass, inputClass, Shell } from '../../components/Kimlik';

type Criterion = {
    id: number;
    rubric_version: number;
    key: string;
    label: string;
    max_score: string;
    weight: string;
};

type RubricGroup = {
    rubric_version: number;
    is_active: boolean;
    criteria: Criterion[] | null;
};

type CriterionDraft = {
    key: string;
    label: string;
    max_score: string;
    weight: string;
};

type Props = {
    event: ManagedEvent;
    versions: RubricGroup[] | null;
    activeRubric: number;
};

function initialDrafts(versions: RubricGroup[]): CriterionDraft[] {
    const first = versions[0];
    if (first?.criteria && first.criteria.length > 0) {
        return first.criteria.map((c) => ({
            key: c.key,
            label: c.label,
            max_score: c.max_score,
            weight: c.weight,
        }));
    }
    return [
        { key: 'teknik', label: 'Teknik yeterlilik', max_score: '10', weight: '60' },
        { key: 'motivasyon', label: 'Motivasyon ve portfolyo', max_score: '10', weight: '40' },
    ];
}

export default function Kriterler({ event, versions, activeRubric }: Props) {
    const base = `${management}/${event.id}`;
    const readOnly = event.status === 'archived';
    const list = versions ?? [];
    const [drafts, setDrafts] = useState<CriterionDraft[]>(() => initialDrafts(list));

    function addRow() {
        setDrafts([...drafts, { key: '', label: '', max_score: '10', weight: '' }]);
    }

    function updateRow(idx: number, patch: Partial<CriterionDraft>) {
        setDrafts(drafts.map((item, i) => (i === idx ? { ...item, ...patch } : item)));
    }

    function removeRow(idx: number) {
        setDrafts(drafts.filter((_, i) => i !== idx));
    }

    const totalWeight = drafts.reduce((acc, item) => {
        const parsed = Number.parseFloat(item.weight.replace(',', '.'));
        return acc + (Number.isFinite(parsed) ? parsed : 0);
    }, 0);

    const serialized = JSON.stringify(drafts);

    return (
        <Shell title={`${event.name} — Değerlendirme kriterleri`}>
            <div className="flex flex-wrap items-center gap-4">
                <Link className="underline" href={base}>Etkinlik paneli</Link>
                <Link className="underline" href={`${base}/basvurular`}>Başvurular</Link>
                <Link className="underline" href={`${base}/secim`}>Seçim önerisi</Link>
            </div>
            <EventErrors />

            {!readOnly && (
                <section className="space-y-4 border-t border-cizgi pt-4">
                    <h2 className="text-lg font-semibold">Yeni kriter sürümü yayınla</h2>
                    <p className="text-sm text-ikincil">
                        Ağırlıkların toplamı tam olarak 100 olmalıdır. Eski sürümler değiştirilmez; yeni sürüm aktif olur.
                    </p>
                    <Form action={`${base}/kriterler`} method="post" className="space-y-4">
                        {({ processing }) => (
                            <>
                                <input type="hidden" name="criteria_json" value={serialized} />
                                {drafts.map((draft, idx) => (
                                    <div key={idx} className="space-y-2 rounded-lg border border-cizgi bg-kart p-3">
                                        <div className="grid gap-3 sm:grid-cols-4">
                                            <label className="block space-y-1">
                                                <span>Anahtar</span>
                                                <input
                                                    className={inputClass}
                                                    value={draft.key}
                                                    onChange={(e) => updateRow(idx, { key: e.target.value })}
                                                    placeholder="teknik"
                                                    required
                                                />
                                            </label>
                                            <label className="block space-y-1">
                                                <span>Etiket</span>
                                                <input
                                                    className={inputClass}
                                                    value={draft.label}
                                                    onChange={(e) => updateRow(idx, { label: e.target.value })}
                                                    required
                                                />
                                            </label>
                                            <label className="block space-y-1">
                                                <span>Azami puan</span>
                                                <input
                                                    className={inputClass}
                                                    value={draft.max_score}
                                                    onChange={(e) => updateRow(idx, { max_score: e.target.value })}
                                                    placeholder="10"
                                                    required
                                                />
                                            </label>
                                            <label className="block space-y-1">
                                                <span>Ağırlık (%)</span>
                                                <input
                                                    className={inputClass}
                                                    value={draft.weight}
                                                    onChange={(e) => updateRow(idx, { weight: e.target.value })}
                                                    placeholder="50"
                                                    required
                                                />
                                            </label>
                                        </div>
                                        <div className="flex justify-end">
                                            <button type="button" className="border-0 bg-transparent px-1 text-sm text-vurgu-koyu underline hover:bg-transparent hover:text-murekkep" onClick={() => removeRow(idx)}>
                                                Kriteri kaldır
                                            </button>
                                        </div>
                                    </div>
                                ))}
                                <p className="text-sm font-medium">
                                    Toplam ağırlık: {totalWeight.toFixed(2)} / 100.00
                                </p>
                                <div className="flex flex-wrap gap-3">
                                    <button type="button" className={buttonClass} onClick={addRow}>
                                        Kriter ekle
                                    </button>
                                    <Submit processing={processing}>Yeni sürüm yayınla</Submit>
                                </div>
                            </>
                        )}
                    </Form>
                </section>
            )}

            <section className="space-y-3 border-t border-cizgi pt-4">
                <h2 className="text-lg font-semibold">
                    Yayınlanan sürümler {activeRubric > 0 ? `(Aktif: v${activeRubric})` : '(Henüz aktif sürüm yok)'}
                </h2>
                {list.length === 0 ? (
                    <p>Henüz kriter sürümü yayınlanmadı.</p>
                ) : (
                    <ul className="space-y-3">
                        {list.map((v) => (
                            <li key={v.rubric_version} className="rounded-lg border border-cizgi bg-kart p-3">
                                <p className="font-medium">
                                    Sürüm v{v.rubric_version} {v.is_active ? '· Aktif' : ''}
                                </p>
                                <ul className="mt-2 list-disc pl-5 text-sm">
                                    {(v.criteria ?? []).map((c) => (
                                        <li key={c.id}>
                                            {c.label} ({c.key}) — Azami: {c.max_score}, Ağırlık: %{c.weight}
                                        </li>
                                    ))}
                                </ul>
                            </li>
                        ))}
                    </ul>
                )}
            </section>
        </Shell>
    );
}
