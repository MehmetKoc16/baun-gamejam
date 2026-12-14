import { Link, useForm } from '@inertiajs/react';
import { buttonClass, Errors, inputClass, Shell } from '../../components/Kimlik';

type Criterion = { key: string; label: string; min_score: string; max_score: string; weight: string };
type StoredCriterion = Criterion & { id: number; rubric_version: number };
const blankCriterion: Criterion = { key: '', label: '', min_score: '0', max_score: '10', weight: '' };
const fields = [
    ['key', 'Anahtar'], ['label', 'Etiket'], ['min_score', 'Alt puan'], ['max_score', 'Üst puan'], ['weight', 'Ağırlık (%)'],
] as const;

export default function JuriKriterleri({ event, active_version, criteria }: {
    event: { id: number; name: string }; active_version: number; criteria: StoredCriterion[];
}) {
    const base = `/yonetim/etkinlikler/${event.id}`;
    const active = criteria.filter((criterion) => criterion.rubric_version === active_version);
    const form = useForm<{ criteria: Criterion[] }>({ criteria: active.length ? active.map(
        ({ key, label, min_score, max_score, weight }) => ({ key, label, min_score, max_score, weight }),
    ) : [{ ...blankCriterion }] });

    return (
        <Shell title={`Jüri kriterleri · ${event.name}`}>
            <Link className="underline" href={base}>Etkinlik yönetimi</Link>
            <p>{active_version ? `Etkin kriter sürümü v${active_version}` : 'Etkin kriter sürümü yok.'}</p>
            <form className="space-y-4" onSubmit={(e) => { e.preventDefault(); form.post(base + '/juri-kriterleri'); }}>
                <Errors errors={form.errors} />
                {form.data.criteria.map((criterion, index) => (
                    <fieldset key={index} className="grid items-end gap-2 rounded-lg border border-cizgi bg-kart p-3 sm:grid-cols-6">
                        <legend className="text-sm">Kriter {index + 1}</legend>
                        {fields.map(([key, label]) => (
                            <label key={key} className="space-y-1 text-sm">{label}
                                <input className={inputClass} required value={criterion[key]} inputMode={key === 'key' || key === 'label' ? 'text' : 'decimal'}
                                    onChange={(e) => form.setData('criteria', form.data.criteria.map((item, i) => i === index ? { ...item, [key]: e.target.value } : item))} />
                            </label>
                        ))}
                        <button type="button" className="border-0 bg-transparent px-1 text-vurgu-koyu underline hover:bg-transparent hover:text-murekkep disabled:opacity-50" disabled={form.data.criteria.length <= 1}
                            onClick={() => form.setData('criteria', form.data.criteria.filter((_, i) => i !== index))}>Kaldır</button>
                    </fieldset>
                ))}
                <div className="flex gap-4">
                    <button type="button" className="border-0 bg-transparent px-1 text-vurgu-koyu underline hover:bg-transparent hover:text-murekkep" disabled={form.data.criteria.length >= 50}
                        onClick={() => form.setData('criteria', [...form.data.criteria, { ...blankCriterion }])}>Kriter ekle</button>
                    <button className={buttonClass} disabled={form.processing}>Yeni sürümü yayımla</button>
                </div>
            </form>
            {criteria.length > 0 && (
                <section className="space-y-2">
                    <h2 className="font-semibold">Sürüm geçmişi</h2>
                    <ul className="divide-y divide-cizgi">
                        {criteria.map((c) => <li key={c.id} className="py-2 text-sm">v{c.rubric_version} · {c.label} ({c.key}) · {c.min_score}–{c.max_score} · %{c.weight}</li>)}
                    </ul>
                </section>
            )}
        </Shell>
    );
}
