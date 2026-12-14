import { Form, Link } from '@inertiajs/react';
import { useState } from 'react';
import { EventErrors, management, Submit, type ManagedEvent } from '../../components/Etkinlik';
import { buttonClass, inputClass, Shell } from '../../components/Kimlik';

type FieldDraft = {
    field_key: string;
    label: string;
    field_type: 'text' | 'number' | 'boolean' | 'choice' | 'multi_choice' | 'url';
    is_required: boolean;
    sort_order: number;
    choicesText: string;
};

type FormField = {
    id: number;
    field_key: string;
    label: string;
    field_type: FieldDraft['field_type'];
    is_required: boolean;
    sort_order: number;
    options: { choices?: string[] };
};

type FormVersion = {
    id: number;
    version_no: number;
    created_at: string;
    fields: FormField[] | null;
};

type Props = {
    event: ManagedEvent;
    versions: FormVersion[] | null;
};

function toDrafts(version?: FormVersion): FieldDraft[] {
    return (version?.fields ?? []).map((f) => ({
        field_key: f.field_key,
        label: f.label,
        field_type: f.field_type,
        is_required: f.is_required,
        sort_order: f.sort_order,
        choicesText: (f.options?.choices ?? []).join(', '),
    }));
}

export default function BasvuruFormu({ event, versions }: Props) {
    const base = `${management}/${event.id}`;
    const readOnly = event.status === 'archived';
    const list = versions ?? [];
    const [drafts, setDrafts] = useState<FieldDraft[]>(() => toDrafts(list[0]));

    function addField() {
        setDrafts([
            ...drafts,
            {
                field_key: '',
                label: '',
                field_type: 'text',
                is_required: false,
                sort_order: drafts.length + 1,
                choicesText: '',
            },
        ]);
    }

    function updateField(index: number, patch: Partial<FieldDraft>) {
        setDrafts(drafts.map((item, i) => (i === index ? { ...item, ...patch } : item)));
    }

    function removeField(index: number) {
        setDrafts(drafts.filter((_, i) => i !== index));
    }

    const serialized = JSON.stringify(
        drafts.map((d, idx) => ({
            field_key: d.field_key,
            label: d.label,
            field_type: d.field_type,
            is_required: d.is_required,
            sort_order: Number(d.sort_order) || idx,
            choices:
                d.field_type === 'choice' || d.field_type === 'multi_choice'
                    ? d.choicesText
                          .split(',')
                          .map((s) => s.trim())
                          .filter(Boolean)
                    : [],
        })),
    );

    return (
        <Shell title={`${event.name} — Başvuru formu`}>
            <div className="flex flex-wrap items-center gap-4">
                <Link className="underline" href={base}>Etkinlik paneli</Link>
                <Link className="underline" href={`${base}/basvurular`}>Başvurular</Link>
            </div>
            <EventErrors />

            {!readOnly && (
                <section className="space-y-4 border-t border-cizgi pt-4">
                    <h2 className="text-lg font-semibold">Yeni form sürümü yayınla</h2>
                    <p className="text-sm text-ikincil">
                        Yeni sürüm yalnız bundan sonraki başvurular için geçerlidir; eski başvuruların form sürümü değişmez.
                    </p>
                    <Form action={`${base}/form`} method="post" className="space-y-4">
                        {({ processing }) => (
                            <>
                                <input type="hidden" name="fields_json" value={serialized} />
                                {drafts.map((draft, idx) => (
                                    <div key={idx} className="space-y-2 rounded-lg border border-cizgi bg-kart p-3">
                                        <div className="grid gap-3 sm:grid-cols-3">
                                            <label className="block space-y-1">
                                                <span>Anahtar</span>
                                                <input
                                                    className={inputClass}
                                                    value={draft.field_key}
                                                    onChange={(e) => updateField(idx, { field_key: e.target.value })}
                                                    placeholder="ornek_alan"
                                                    required
                                                />
                                            </label>
                                            <label className="block space-y-1">
                                                <span>Etiket</span>
                                                <input
                                                    className={inputClass}
                                                    value={draft.label}
                                                    onChange={(e) => updateField(idx, { label: e.target.value })}
                                                    required
                                                />
                                            </label>
                                            <label className="block space-y-1">
                                                <span>Tür</span>
                                                <select
                                                    className={inputClass}
                                                    value={draft.field_type}
                                                    onChange={(e) => updateField(idx, { field_type: e.target.value as FieldDraft['field_type'] })}
                                                >
                                                    <option value="text">Metin</option>
                                                    <option value="url">Bağlantı (URL)</option>
                                                    <option value="number">Sayı</option>
                                                    <option value="boolean">Evet/Hayır</option>
                                                    <option value="choice">Tek seçim</option>
                                                    <option value="multi_choice">Çoklu seçim</option>
                                                </select>
                                            </label>
                                        </div>
                                        {(draft.field_type === 'choice' || draft.field_type === 'multi_choice') && (
                                            <label className="block space-y-1">
                                                <span>Seçenekler (virgülle ayırın)</span>
                                                <input
                                                    className={inputClass}
                                                    value={draft.choicesText}
                                                    onChange={(e) => updateField(idx, { choicesText: e.target.value })}
                                                    placeholder="Unity, Godot, Unreal"
                                                />
                                            </label>
                                        )}
                                        <div className="flex flex-wrap items-center justify-between gap-3">
                                            <label className="inline-flex items-center gap-2 text-sm">
                                                <input
                                                    type="checkbox"
                                                    checked={draft.is_required}
                                                    onChange={(e) => updateField(idx, { is_required: e.target.checked })}
                                                />
                                                <span>Zorunlu</span>
                                            </label>
                                            <button type="button" className="text-sm underline border-0 bg-transparent px-1 text-vurgu-koyu hover:bg-transparent hover:text-murekkep" onClick={() => removeField(idx)}>
                                                Alanı kaldır
                                            </button>
                                        </div>
                                    </div>
                                ))}
                                <div className="flex flex-wrap gap-3">
                                    <button type="button" className={buttonClass} onClick={addField}>
                                        Alan ekle
                                    </button>
                                    <Submit processing={processing}>Yeni sürüm yayınla</Submit>
                                </div>
                            </>
                        )}
                    </Form>
                </section>
            )}

            <section className="space-y-3 border-t border-cizgi pt-4">
                <h2 className="text-lg font-semibold">Yayınlanan sürümler</h2>
                {list.length === 0 ? (
                    <p>Henüz form sürümü yok.</p>
                ) : (
                    <ul className="space-y-3">
                        {list.map((v) => (
                            <li key={v.id} className="rounded-lg border border-cizgi bg-kart p-3">
                                <p className="font-medium">Sürüm v{v.version_no}</p>
                                <ul className="mt-2 list-disc pl-5 text-sm">
                                    {(v.fields ?? []).map((f) => (
                                        <li key={f.id}>
                                            {f.label} ({f.field_key}, {f.field_type}{f.is_required ? ', zorunlu' : ''})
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
