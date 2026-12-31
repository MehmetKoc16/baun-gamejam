import { Link, router, usePage } from '@inertiajs/react';
import { useState, type FormEvent } from 'react';
import { buttonClass, Errors, inputClass, Shell } from '../../components/Kimlik';

type Spec = { type: string; count: number };
type Item = { input_type: string; position: number; input_value: string };
type PageData = {
    event: { id: number; slug: string; name: string; event_year: number; status: string };
    time_zone: string;
    deadline: string;
    can_edit: boolean;
    specs: Spec[];
    items: Item[];
    has_team: boolean;
    team_id: number | null;
    team_name: string;
};

const typeLabels: Record<string, string> = {
    kavram: 'Kavram',
    kelime: 'Kelime',
    renk: 'Renk',
    cumle: 'Cümle',
};

function formatDate(iso: string, timeZone: string): string {
    try {
        return new Intl.DateTimeFormat('tr-TR', { dateStyle: 'long', timeStyle: 'short', timeZone }).format(new Date(iso));
    } catch {
        return iso;
    }
}

function isColorType(t: string): boolean {
    return t === 'renk' || t.startsWith('renk_');
}

export default function Girdilerim({ page }: { page: PageData }) {
    const { errors } = usePage<{ errors: Partial<Record<string, string | string[]>> }>().props;
    const [values, setValues] = useState<Record<string, string>>(() => {
        const init: Record<string, string> = {};
        for (const spec of page.specs) {
            for (let pos = 1; pos <= spec.count; pos++) {
                const key = `${spec.type}:${pos}`;
                const found = page.items.find((it) => it.input_type === spec.type && it.position === pos);
                init[key] = found ? found.input_value : (isColorType(spec.type) ? '#2563EB' : '');
            }
        }
        return init;
    });
    const [processing, setProcessing] = useState(false);

    function handleSubmit(e: FormEvent) {
        e.preventDefault();
        const items: Item[] = [];
        for (const spec of page.specs) {
            for (let pos = 1; pos <= spec.count; pos++) {
                const val = (values[`${spec.type}:${pos}`] ?? '').trim();
                if (val !== '') {
                    items.push({ input_type: spec.type, position: pos, input_value: val });
                }
            }
        }
        setProcessing(true);
        router.post(
            `/etkinlikler/${page.event.slug}/girdilerim`,
            { inputs_json: JSON.stringify(items) },
            { onFinish: () => setProcessing(false) },
        );
    }

    return (
        <Shell title="Yaratıcı Girdilerim" sekme={`${page.event.name} — Yaratıcı Girdilerim`} meta={<Link href={`/etkinlikler/${page.event.slug}`}>← {page.event.name}</Link>}>
            <div className="flex flex-wrap items-center gap-4 text-sm">
                <Link className="underline" href={`/etkinlikler/${page.event.slug}/kamp`}>Eğitim kampı</Link>
                {page.has_team && (
                    <Link className="underline" href={`/etkinlikler/${page.event.slug}/takim`}>
                        Takım çalışma alanı ({page.team_name})
                    </Link>
                )}
            </div>

            <p className="text-sm text-ikincil">
                Son düzenleme tarihi: <strong>{formatDate(page.deadline, page.time_zone)}</strong>
                {!page.can_edit && ' · Süre doldu, salt okunur.'}
            </p>
            <p className="text-sm text-ikincil">
                Girdileriniz takımlar oluşturulana kadar yalnızca size görünür; takım kurulduğunda yalnız kendi takım arkadaşlarınız görebilir.
            </p>

            <Errors errors={errors} />

            <form onSubmit={handleSubmit} className="max-w-2xl space-y-5">
                {page.specs.map((spec) => (
                    <fieldset key={spec.type} className="space-y-3 rounded-lg border border-cizgi bg-kart p-4" disabled={!page.can_edit}>
                        <legend className="px-2 font-semibold">
                            {typeLabels[spec.type] ?? spec.type} ({spec.count} adet)
                        </legend>
                        {Array.from({ length: spec.count }, (_, idx) => {
                            const pos = idx + 1;
                            const key = `${spec.type}:${pos}`;
                            const val = values[key] ?? '';
                            const color = isColorType(spec.type);
                            return (
                                <div key={key} className="space-y-1">
                                    <label className="block text-sm font-medium" htmlFor={key}>
                                        {typeLabels[spec.type] ?? spec.type} #{pos}
                                    </label>
                                    {color ? (
                                        <div className="flex items-center gap-3">
                                            <input
                                                id={key}
                                                type="color"
                                                className="h-10 w-16 cursor-pointer rounded border border-cizgi-koyu bg-kart p-1"
                                                value={/^#[0-9A-Fa-f]{6}$/.test(val) ? val : '#2563EB'}
                                                onChange={(ev) => setValues((prev) => ({ ...prev, [key]: ev.target.value.toUpperCase() }))}
                                            />
                                            <input
                                                type="text"
                                                className={inputClass}
                                                value={val}
                                                placeholder="#1A2B3C"
                                                aria-label={`${typeLabels[spec.type] ?? spec.type} #${pos} renk kodu`}
                                                maxLength={7}
                                                onChange={(ev) => setValues((prev) => ({ ...prev, [key]: ev.target.value }))}
                                            />
                                        </div>
                                    ) : (
                                        <input
                                            id={key}
                                            type="text"
                                            className={inputClass}
                                            value={val}
                                            maxLength={500}
                                            onChange={(ev) => setValues((prev) => ({ ...prev, [key]: ev.target.value }))}
                                        />
                                    )}
                                </div>
                            );
                        })}
                    </fieldset>
                ))}
                {page.can_edit && (
                    <button type="submit" className={buttonClass} disabled={processing}>
                        {processing ? 'Kaydediliyor...' : 'Yaratıcı girdileri kaydet'}
                    </button>
                )}
            </form>
        </Shell>
    );
}
