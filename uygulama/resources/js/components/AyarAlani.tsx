import { useId, useMemo, useState } from 'react';
import { Alan, dugmeSiniflari, Uyari } from './Arayuz';
import { inputClass } from './Kimlik';
import { TarihSaatAlani } from './TarihSaatAlani';
import { guvenliSaatDilimi } from './zaman';

export type AyarOrganizator = {
    id: number;
    user_id?: number;
    public_name: string;
    role: string;
    revoked_at: string | null;
};

export type AyarAlaniProps = {
    settingKey: string;
    label: string;
    defaultValue?: string;
    readOnly?: boolean;
    timeZone?: string;
    members?: AyarOrganizator[];
    inputName?: string;
};

type NumberConfig = {
    min: number;
    max: number;
    placeholder?: string;
    hint?: string;
};

const NUMBER_SETTINGS: Record<string, NumberConfig> = {
    devam_esigi_yuzde: { min: 0, max: 100, placeholder: '70', hint: '0 ile 100 arasında tam sayı.' },
    devamsizlik_uyari_yuzde: { min: 0, max: 100, placeholder: '80', hint: '0 ile 100 arasında tam sayı.' },
    qr_gecerlilik_saniye: { min: 10, max: 300, placeholder: '30', hint: '10 ile 300 saniye arasında.' },
    yedek_sayisi: { min: 0, max: 1000, placeholder: '5', hint: '0 ile 1000 arasında (0 yedek listeyi kapatır).' },
    onay_suresi_saat: { min: 1, max: 720, placeholder: '72', hint: '1 ile 720 saat arasında.' },
    medya_gunluk_sinir: { min: 1, max: 200, placeholder: '20', hint: '1 ile 200 arasında.' },
    aktif_juri_kriter_surumu: { min: 1, max: 2147483647, placeholder: '1', hint: 'Pozitif sürüm numarası.' },
    kisisel_veri_saklama_gun: { min: 1, max: 3650, placeholder: '365', hint: '1 ile 3650 gün arasında.' },
};

const BOOLEAN_SETTINGS: Record<string, { onLabel: string; offLabel: string }> = {
    notlar_paylasimli: {
        onLabel: 'Evet, organizatörler birbirinin başvuru notlarını görür',
        offLabel: 'Hayır, herkes yalnız kendi notunu görür',
    },
    medya_on_onay: {
        onLabel: 'Evet, paylaşımlar organizatör onayından sonra yayınlanır',
        offLabel: 'Hayır, paylaşımlar doğrudan yayınlanır',
    },
};

const PRIORITY_OPTIONS: { value: string; label: string }[] = [
    { value: 'onceki_ret', label: 'Önceki etkinlikte reddedilenler' },
    { value: 'oncelikli_sinif', label: 'Öncelikli sınıflar' },
    { value: 'puan', label: 'Değerlendirme puanı' },
];

const TIEBREAKER_OPTIONS: { value: string; label: string }[] = [
    { value: 'en_yuksek_medyan', label: 'En yüksek medyan puan' },
    { value: 'en_cok_onayli_juri', label: 'En çok onaylı jüri değerlendirmesi' },
    { value: 'erken_teslim', label: 'Daha erken oyun teslimi' },
];

const FALLBACK_TIMEZONES = [
    'Europe/Istanbul',
    'UTC',
    'Europe/London',
    'Europe/Berlin',
    'Europe/Paris',
    'Europe/Athens',
    'Europe/Moscow',
    'Asia/Baku',
    'Asia/Dubai',
    'Asia/Tokyo',
    'America/New_York',
    'America/Chicago',
    'America/Los_Angeles',
];

function isRecord(value: unknown): value is Record<string, unknown> {
    return typeof value === 'object' && value !== null && !Array.isArray(value);
}

function safeParseJson(raw?: string): { hasRaw: boolean; ok: boolean; value: unknown } {
    if (raw === undefined || raw.trim() === '') {
        return { hasRaw: false, ok: true, value: undefined };
    }
    try {
        return { hasRaw: true, ok: true, value: JSON.parse(raw) };
    } catch {
        return { hasRaw: true, ok: false, value: undefined };
    }
}

function extractExtra(obj: Record<string, unknown>, knownKeys: string[]): Record<string, unknown> {
    const extra: Record<string, unknown> = {};
    for (const [key, val] of Object.entries(obj)) {
        if (!knownKeys.includes(key)) {
            extra[key] = val;
        }
    }
    return extra;
}

function parseIntField(raw: string): number | null {
    const trimmed = raw.trim();
    if (!/^-?\d+$/.test(trimmed)) return null;
    const parsed = Number.parseInt(trimmed, 10);
    return Number.isSafeInteger(parsed) ? parsed : null;
}

function getAllTimeZones(current?: string): string[] {
    let list: string[] = FALLBACK_TIMEZONES;
    try {
        const intlAny = Intl as unknown as { supportedValuesOf?: (key: string) => string[] };
        if (typeof intlAny.supportedValuesOf === 'function') {
            const supported = intlAny.supportedValuesOf('timeZone');
            if (Array.isArray(supported) && supported.length > 0) {
                list = supported;
            }
        }
    } catch {
        list = FALLBACK_TIMEZONES;
    }

    const ordered: string[] = ['Europe/Istanbul'];
    if (current && current.trim() && !ordered.includes(current.trim())) {
        ordered.push(current.trim());
    }
    for (const tz of list) {
        if (!ordered.includes(tz)) ordered.push(tz);
    }
    return ordered;
}

function basliktanAnahtar(title: string, used: Set<string>, index: number): string {
    const trMap: Record<string, string> = {
        ç: 'c',
        Ç: 'c',
        ğ: 'g',
        Ğ: 'g',
        ı: 'i',
        İ: 'i',
        I: 'i',
        ö: 'o',
        Ö: 'o',
        ş: 's',
        Ş: 's',
        ü: 'u',
        Ü: 'u',
    };
    const normalized = title
        .split('')
        .map((ch) => trMap[ch] ?? ch)
        .join('')
        .toLowerCase()
        .replace(/[^a-z0-9]+/g, '_')
        .replace(/^_+|_+$/g, '')
        .slice(0, 56);
    const base = normalized || `odul_${index + 1}`;
    if (!used.has(base)) return base;
    let suffix = 2;
    while (used.has(`${base}_${suffix}`)) {
        suffix += 1;
    }
    return `${base}_${suffix}`.slice(0, 64);
}

function BozukDegerUyarisi() {
    return (
        <Uyari ton="uyari" className="text-xs">
            Kayıtlı eski değer okunamadı; yeni değer seçip kaydedebilirsiniz.
        </Uyari>
    );
}

function SayiAlani({
    label,
    defaultValue,
    readOnly,
    inputName,
    config,
}: {
    label: string;
    defaultValue?: string;
    readOnly?: boolean;
    inputName: string;
    config: NumberConfig;
}) {
    const id = useId();
    const initial = useMemo(() => {
        const parsed = safeParseJson(defaultValue);
        if (!parsed.hasRaw) return { text: '', corrupted: false };
        if (parsed.ok && typeof parsed.value === 'number' && Number.isInteger(parsed.value)) {
            return { text: String(parsed.value), corrupted: false };
        }
        return { text: '', corrupted: true };
    }, [defaultValue]);

    const [text, setText] = useState(initial.text);
    const num = parseIntField(text);
    const serialized = num !== null ? String(num) : '';

    return (
        <div className="w-full space-y-2 sm:max-w-xs">
            {initial.corrupted && <BozukDegerUyarisi />}
            <Alan label={label} htmlFor={id} hint={config.hint}>
                <input
                    id={id}
                    type="number"
                    className={inputClass}
                    min={config.min}
                    max={config.max}
                    step={1}
                    value={text}
                    placeholder={readOnly ? 'Ayarlanmadı' : config.placeholder}
                    onChange={(e) => setText(e.target.value)}
                    readOnly={readOnly}
                    disabled={readOnly}
                    required
                />
            </Alan>
            <input type="hidden" name={inputName} value={serialized} />
        </div>
    );
}

function EvetHayirAlani({
    label,
    defaultValue,
    readOnly,
    inputName,
    onLabel,
    offLabel,
}: {
    label: string;
    defaultValue?: string;
    readOnly?: boolean;
    inputName: string;
    onLabel: string;
    offLabel: string;
}) {
    const id = useId();
    const initial = useMemo(() => {
        const parsed = safeParseJson(defaultValue);
        if (!parsed.hasRaw) return { checked: false, corrupted: false };
        if (parsed.ok && typeof parsed.value === 'boolean') {
            return { checked: parsed.value, corrupted: false };
        }
        return { checked: false, corrupted: true };
    }, [defaultValue]);

    const [checked, setChecked] = useState(initial.checked);

    return (
        <div className="w-full space-y-2 sm:max-w-lg">
            {initial.corrupted && <BozukDegerUyarisi />}
            <p className="text-sm font-medium text-murekkep">{label}</p>
            <label htmlFor={id} className="flex cursor-pointer items-start gap-2.5 text-sm text-murekkep">
                <input
                    id={id}
                    type="checkbox"
                    className="mt-0.5 h-4 w-4 shrink-0 rounded border-cizgi-koyu accent-vurgu-koyu"
                    checked={checked}
                    onChange={(e) => setChecked(e.target.checked)}
                    disabled={readOnly}
                />
                <span>{checked ? onLabel : offLabel}</span>
            </label>
            <input type="hidden" name={inputName} value={checked ? 'true' : 'false'} />
        </div>
    );
}

function SaatDilimiAlani({
    label,
    defaultValue,
    readOnly,
    inputName,
}: {
    label: string;
    defaultValue?: string;
    readOnly?: boolean;
    inputName: string;
}) {
    const id = useId();
    const initial = useMemo(() => {
        const parsed = safeParseJson(defaultValue);
        if (!parsed.hasRaw) return { zone: 'Europe/Istanbul', corrupted: false };
        if (parsed.ok && typeof parsed.value === 'string' && parsed.value.trim() !== '') {
            return { zone: parsed.value.trim(), corrupted: false };
        }
        return { zone: 'Europe/Istanbul', corrupted: true };
    }, [defaultValue]);

    const [zone, setZone] = useState(initial.zone);
    const options = useMemo(() => getAllTimeZones(initial.zone), [initial.zone]);

    return (
        <div className="w-full space-y-2 sm:max-w-sm">
            {initial.corrupted && <BozukDegerUyarisi />}
            <Alan label={label} htmlFor={id}>
                <select
                    id={id}
                    className={inputClass}
                    value={zone}
                    onChange={(e) => setZone(e.target.value)}
                    disabled={readOnly}
                    required
                >
                    {options.map((tz) => (
                        <option key={tz} value={tz}>
                            {tz}
                        </option>
                    ))}
                </select>
            </Alan>
            <input type="hidden" name={inputName} value={JSON.stringify(zone)} />
        </div>
    );
}

function TakimBoyutuAlani({
    label,
    defaultValue,
    readOnly,
    inputName,
}: {
    label: string;
    defaultValue?: string;
    readOnly?: boolean;
    inputName: string;
}) {
    const minId = useId();
    const maxId = useId();
    const initial = useMemo(() => {
        const parsed = safeParseJson(defaultValue);
        if (!parsed.hasRaw) return { min: '2', max: '5', extra: {} as Record<string, unknown>, corrupted: false };
        if (parsed.ok && isRecord(parsed.value)) {
            const rawMin = parsed.value.min;
            const rawMax = parsed.value.max;
            const validMin = typeof rawMin === 'number' && Number.isInteger(rawMin);
            const validMax = typeof rawMax === 'number' && Number.isInteger(rawMax);
            return {
                min: validMin ? String(rawMin) : '2',
                max: validMax ? String(rawMax) : '5',
                extra: extractExtra(parsed.value, ['min', 'max']),
                corrupted: !validMin || !validMax,
            };
        }
        return { min: '2', max: '5', extra: {} as Record<string, unknown>, corrupted: true };
    }, [defaultValue]);

    const [minText, setMinText] = useState(initial.min);
    const [maxText, setMaxText] = useState(initial.max);

    const minVal = parseIntField(minText);
    const maxVal = parseIntField(maxText);
    const serialized =
        minVal !== null && maxVal !== null ? JSON.stringify({ ...initial.extra, min: minVal, max: maxVal }) : '';

    return (
        <fieldset className="w-full space-y-2 border-0 p-0 sm:max-w-md">
            <legend className="text-sm font-medium text-murekkep">{label}</legend>
            {initial.corrupted && <BozukDegerUyarisi />}
            <div className="grid grid-cols-2 gap-3">
                <Alan label="En az kişi" htmlFor={minId}>
                    <input
                        id={minId}
                        type="number"
                        className={inputClass}
                        min={1}
                        max={100}
                        value={minText}
                        onChange={(e) => setMinText(e.target.value)}
                        readOnly={readOnly}
                        disabled={readOnly}
                        required
                    />
                </Alan>
                <Alan label="En fazla kişi" htmlFor={maxId}>
                    <input
                        id={maxId}
                        type="number"
                        className={inputClass}
                        min={minVal && minVal > 0 ? minVal : 1}
                        max={100}
                        value={maxText}
                        onChange={(e) => setMaxText(e.target.value)}
                        readOnly={readOnly}
                        disabled={readOnly}
                        required
                    />
                </Alan>
            </div>
            <input type="hidden" name={inputName} value={serialized} />
        </fieldset>
    );
}

function OncelikliSiniflarAlani({
    label,
    defaultValue,
    readOnly,
    inputName,
}: {
    label: string;
    defaultValue?: string;
    readOnly?: boolean;
    inputName: string;
}) {
    const initial = useMemo(() => {
        const parsed = safeParseJson(defaultValue);
        if (!parsed.hasRaw) return { selected: [] as number[], corrupted: false };
        if (parsed.ok && Array.isArray(parsed.value)) {
            const valid: number[] = [];
            let bad = false;
            for (const item of parsed.value) {
                if (typeof item === 'number' && Number.isInteger(item) && item >= 1) {
                    if (!valid.includes(item)) valid.push(item);
                } else {
                    bad = true;
                }
            }
            return { selected: valid.sort((a, b) => a - b), corrupted: bad };
        }
        return { selected: [] as number[], corrupted: true };
    }, [defaultValue]);

    const [selected, setSelected] = useState<number[]>(initial.selected);
    const standardClasses = [1, 2, 3, 4, 5, 6];
    const extraClasses = selected.filter((c) => !standardClasses.includes(c));
    const allClasses = [...standardClasses, ...extraClasses];

    function toggle(cls: number) {
        setSelected((prev) =>
            prev.includes(cls) ? prev.filter((item) => item !== cls) : [...prev, cls].sort((a, b) => a - b),
        );
    }

    return (
        <fieldset className="w-full space-y-2 border-0 p-0">
            <legend className="text-sm font-medium text-murekkep">{label}</legend>
            {initial.corrupted && <BozukDegerUyarisi />}
            <div className="flex flex-wrap gap-3">
                {allClasses.map((cls) => (
                    <label
                        key={cls}
                        className="inline-flex cursor-pointer items-center gap-2 rounded-md border border-cizgi bg-zemin/40 px-3 py-2 text-sm text-murekkep"
                    >
                        <input
                            type="checkbox"
                            className="h-4 w-4 rounded border-cizgi-koyu accent-vurgu-koyu"
                            checked={selected.includes(cls)}
                            onChange={() => toggle(cls)}
                            disabled={readOnly}
                        />
                        <span>{cls}. sınıf</span>
                    </label>
                ))}
            </div>
            <input type="hidden" name={inputName} value={JSON.stringify(selected)} />
        </fieldset>
    );
}

function SiraliSecimAlani({
    label,
    defaultValue,
    readOnly,
    inputName,
    options,
    allowEmpty,
}: {
    label: string;
    defaultValue?: string;
    readOnly?: boolean;
    inputName: string;
    options: { value: string; label: string }[];
    allowEmpty: boolean;
}) {
    const allowedValues = useMemo(() => options.map((o) => o.value), [options]);
    const labelMap = useMemo(() => Object.fromEntries(options.map((o) => [o.value, o.label])), [options]);

    const initial = useMemo(() => {
        const parsed = safeParseJson(defaultValue);
        if (!parsed.hasRaw) {
            return { items: allowEmpty ? ([] as string[]) : [...allowedValues], corrupted: false };
        }
        if (parsed.ok && Array.isArray(parsed.value)) {
            const valid: string[] = [];
            let bad = false;
            for (const item of parsed.value) {
                if (typeof item === 'string' && allowedValues.includes(item) && !valid.includes(item)) {
                    valid.push(item);
                } else {
                    bad = true;
                }
            }
            return { items: valid, corrupted: bad };
        }
        return { items: allowEmpty ? ([] as string[]) : [...allowedValues], corrupted: true };
    }, [defaultValue, allowedValues, allowEmpty]);

    const [items, setItems] = useState<string[]>(initial.items);
    const remaining = options.filter((o) => !items.includes(o.value));

    function move(index: number, delta: -1 | 1) {
        const target = index + delta;
        if (target < 0 || target >= items.length) return;
        setItems((prev) => {
            const next = [...prev];
            const [moved] = next.splice(index, 1);
            next.splice(target, 0, moved);
            return next;
        });
    }

    function remove(value: string) {
        if (!allowEmpty && items.length <= 1) return;
        setItems((prev) => prev.filter((item) => item !== value));
    }

    function add(value: string) {
        setItems((prev) => (prev.includes(value) ? prev : [...prev, value]));
    }

    return (
        <fieldset className="w-full space-y-2.5 border-0 p-0 sm:max-w-xl">
            <legend className="text-sm font-medium text-murekkep">{label}</legend>
            {initial.corrupted && <BozukDegerUyarisi />}
            {items.length === 0 ? (
                <p className="text-xs text-ikincil">Seçili ölçüt yok.</p>
            ) : (
                <ol className="space-y-2">
                    {items.map((item, idx) => (
                        <li
                            key={item}
                            className="flex flex-wrap items-center justify-between gap-2 rounded-md border border-cizgi bg-zemin/40 px-3 py-2 text-sm"
                        >
                            <span className="min-w-0 font-medium text-murekkep">
                                {idx + 1}. {labelMap[item] ?? item}
                            </span>
                            {!readOnly && (
                                <div className="flex flex-wrap items-center gap-1.5">
                                    <button
                                        type="button"
                                        className={dugmeSiniflari('ikincil', 'sm')}
                                        onClick={() => move(idx, -1)}
                                        disabled={idx === 0}
                                        aria-label={`${labelMap[item] ?? item} ölçütünü yukarı taşı`}
                                    >
                                        Yukarı
                                    </button>
                                    <button
                                        type="button"
                                        className={dugmeSiniflari('ikincil', 'sm')}
                                        onClick={() => move(idx, 1)}
                                        disabled={idx === items.length - 1}
                                        aria-label={`${labelMap[item] ?? item} ölçütünü aşağı taşı`}
                                    >
                                        Aşağı
                                    </button>
                                    <button
                                        type="button"
                                        className={dugmeSiniflari('ikincil', 'sm')}
                                        onClick={() => remove(item)}
                                        disabled={!allowEmpty && items.length <= 1}
                                        aria-label={`${labelMap[item] ?? item} ölçütünü kaldır`}
                                    >
                                        Kaldır
                                    </button>
                                </div>
                            )}
                        </li>
                    ))}
                </ol>
            )}
            {!readOnly && remaining.length > 0 && (
                <div className="flex flex-wrap items-center gap-2 pt-1">
                    <span className="text-xs text-ikincil">Ekle:</span>
                    {remaining.map((opt) => (
                        <button
                            key={opt.value}
                            type="button"
                            className={dugmeSiniflari('ikincil', 'sm')}
                            onClick={() => add(opt.value)}
                        >
                            + {opt.label}
                        </button>
                    ))}
                </div>
            )}
            <input type="hidden" name={inputName} value={JSON.stringify(items)} />
        </fieldset>
    );
}

function EpostaAlanlariAlani({
    label,
    defaultValue,
    readOnly,
    inputName,
}: {
    label: string;
    defaultValue?: string;
    readOnly?: boolean;
    inputName: string;
}) {
    const initial = useMemo(() => {
        const parsed = safeParseJson(defaultValue);
        if (!parsed.hasRaw) return { rows: [] as string[], corrupted: false };
        if (parsed.ok && Array.isArray(parsed.value)) {
            const valid: string[] = [];
            let bad = false;
            for (const item of parsed.value) {
                if (typeof item === 'string') {
                    valid.push(item);
                } else {
                    bad = true;
                }
            }
            return { rows: valid, corrupted: bad };
        }
        return { rows: [] as string[], corrupted: true };
    }, [defaultValue]);

    const [rows, setRows] = useState<string[]>(initial.rows);

    const cleaned = rows.map((r) => r.trim().toLowerCase()).filter(Boolean);

    return (
        <fieldset className="w-full space-y-2.5 border-0 p-0 sm:max-w-lg">
            <legend className="text-sm font-medium text-murekkep">{label}</legend>
            <p className="text-xs text-ikincil">Boş bırakılırsa tüm e-posta alan adlarına izin verilir.</p>
            {initial.corrupted && <BozukDegerUyarisi />}
            {rows.length > 0 && (
                <div className="space-y-2">
                    {rows.map((row, idx) => (
                        <div key={idx} className="flex flex-wrap items-center gap-2">
                            <input
                                type="text"
                                aria-label={`İzinli e-posta alanı ${idx + 1}`}
                                className={`${inputClass} min-w-0 flex-1`}
                                placeholder="ogr.ornek.edu.tr"
                                maxLength={253}
                                value={row}
                                onChange={(e) =>
                                    setRows((prev) => prev.map((v, i) => (i === idx ? e.target.value : v)))
                                }
                                readOnly={readOnly}
                                disabled={readOnly}
                            />
                            {!readOnly && (
                                <button
                                    type="button"
                                    className={dugmeSiniflari('ikincil', 'sm')}
                                    onClick={() => setRows((prev) => prev.filter((_, i) => i !== idx))}
                                >
                                    Kaldır
                                </button>
                            )}
                        </div>
                    ))}
                </div>
            )}
            {!readOnly && (
                <button
                    type="button"
                    className={dugmeSiniflari('ikincil', 'sm')}
                    onClick={() => setRows((prev) => [...prev, ''])}
                >
                    + Alan adı ekle
                </button>
            )}
            <input type="hidden" name={inputName} value={JSON.stringify(cleaned)} />
        </fieldset>
    );
}

type NamedCountRow = { id: number; name: string; count: string };

function YaraticiGirdiTurleriAlani({
    label,
    defaultValue,
    readOnly,
    inputName,
}: {
    label: string;
    defaultValue?: string;
    readOnly?: boolean;
    inputName: string;
}) {
    const initial = useMemo(() => {
        const parsed = safeParseJson(defaultValue);
        if (!parsed.hasRaw) {
            return {
                rows: [
                    { id: 1, name: 'kavram', count: '2' },
                    { id: 2, name: 'renk', count: '2' },
                    { id: 3, name: 'cumle', count: '1' },
                ],
                corrupted: false,
            };
        }
        if (parsed.ok && isRecord(parsed.value)) {
            const rows: NamedCountRow[] = [];
            let bad = false;
            let idx = 1;
            for (const [k, v] of Object.entries(parsed.value)) {
                if (typeof v === 'number' && Number.isInteger(v)) {
                    rows.push({ id: idx++, name: k, count: String(v) });
                } else {
                    bad = true;
                }
            }
            return { rows, corrupted: bad };
        }
        return { rows: [] as NamedCountRow[], corrupted: true };
    }, [defaultValue]);

    const [rows, setRows] = useState<NamedCountRow[]>(initial.rows);
    const [nextId, setNextId] = useState(() => initial.rows.length + 1);

    const serialized = useMemo(() => {
        const out: Record<string, number> = {};
        for (const row of rows) {
            const key = row.name.trim();
            const count = parseIntField(row.count);
            if (key && count !== null) {
                out[key] = count;
            }
        }
        return JSON.stringify(out);
    }, [rows]);

    return (
        <fieldset className="w-full space-y-2.5 border-0 p-0 sm:max-w-xl">
            <legend className="text-sm font-medium text-murekkep">{label}</legend>
            <p className="text-xs text-ikincil">Her katılımcının gireceği tür adı ve adet (1–5 arası, en fazla 20 tür).</p>
            {initial.corrupted && <BozukDegerUyarisi />}
            <div className="space-y-2">
                {rows.map((row, idx) => (
                    <div key={row.id} className="flex flex-wrap items-end gap-2">
                        <label className="block min-w-36 flex-1 space-y-1 text-xs text-ikincil">
                            <span>Tür adı</span>
                            <input
                                type="text"
                                className={inputClass}
                                maxLength={40}
                                placeholder="kavram"
                                value={row.name}
                                onChange={(e) =>
                                    setRows((prev) =>
                                        prev.map((r) => (r.id === row.id ? { ...r, name: e.target.value } : r)),
                                    )
                                }
                                readOnly={readOnly}
                                disabled={readOnly}
                                required
                            />
                        </label>
                        <label className="block w-24 space-y-1 text-xs text-ikincil">
                            <span>Adet</span>
                            <input
                                type="number"
                                className={inputClass}
                                min={1}
                                max={5}
                                value={row.count}
                                onChange={(e) =>
                                    setRows((prev) =>
                                        prev.map((r) => (r.id === row.id ? { ...r, count: e.target.value } : r)),
                                    )
                                }
                                readOnly={readOnly}
                                disabled={readOnly}
                                required
                            />
                        </label>
                        {!readOnly && (
                            <button
                                type="button"
                                className={dugmeSiniflari('ikincil', 'sm')}
                                onClick={() => setRows((prev) => prev.filter((r) => r.id !== row.id))}
                                disabled={rows.length <= 1}
                                aria-label={`Satır ${idx + 1} türünü kaldır`}
                            >
                                Kaldır
                            </button>
                        )}
                    </div>
                ))}
            </div>
            {!readOnly && rows.length < 20 && (
                <button
                    type="button"
                    className={dugmeSiniflari('ikincil', 'sm')}
                    onClick={() => {
                        setRows((prev) => [...prev, { id: nextId, name: '', count: '1' }]);
                        setNextId((n) => n + 1);
                    }}
                >
                    + Tür ekle
                </button>
            )}
            <input type="hidden" name={inputName} value={serialized} />
        </fieldset>
    );
}

function TakimKurallariAlani({
    label,
    defaultValue,
    readOnly,
    inputName,
}: {
    label: string;
    defaultValue?: string;
    readOnly?: boolean;
    inputName: string;
}) {
    const teamCountId = useId();
    const initial = useMemo(() => {
        const parsed = safeParseJson(defaultValue);
        if (!parsed.hasRaw) {
            return {
                teamCount: '8',
                rows: [
                    { id: 1, name: 'programci', count: '2' },
                    { id: 2, name: 'tasarimci', count: '1' },
                ],
                extra: {} as Record<string, unknown>,
                corrupted: false,
            };
        }
        if (parsed.ok && isRecord(parsed.value)) {
            const rawCount = parsed.value.takim_sayisi;
            const rawDist = parsed.value.kategori_dagilimi;
            const validCount = typeof rawCount === 'number' && Number.isInteger(rawCount);
            const rows: NamedCountRow[] = [];
            let bad = !validCount || !isRecord(rawDist);
            if (isRecord(rawDist)) {
                let idx = 1;
                for (const [k, v] of Object.entries(rawDist)) {
                    if (typeof v === 'number' && Number.isInteger(v)) {
                        rows.push({ id: idx++, name: k, count: String(v) });
                    } else {
                        bad = true;
                    }
                }
            }
            return {
                teamCount: validCount ? String(rawCount) : '8',
                rows: rows.length > 0 ? rows : [{ id: 1, name: '', count: '1' }],
                extra: extractExtra(parsed.value, ['takim_sayisi', 'kategori_dagilimi']),
                corrupted: bad,
            };
        }
        return {
            teamCount: '8',
            rows: [{ id: 1, name: '', count: '1' }],
            extra: {} as Record<string, unknown>,
            corrupted: true,
        };
    }, [defaultValue]);

    const [teamCount, setTeamCount] = useState(initial.teamCount);
    const [rows, setRows] = useState<NamedCountRow[]>(initial.rows);
    const [nextId, setNextId] = useState(() => initial.rows.length + 1);

    const serialized = useMemo(() => {
        const count = parseIntField(teamCount);
        const dist: Record<string, number> = {};
        for (const row of rows) {
            const cat = row.name.trim();
            const n = parseIntField(row.count);
            if (cat && n !== null) {
                dist[cat] = n;
            }
        }
        if (count === null) return '';
        return JSON.stringify({
            ...initial.extra,
            takim_sayisi: count,
            kategori_dagilimi: dist,
        });
    }, [teamCount, rows, initial.extra]);

    return (
        <fieldset className="w-full space-y-3 border-0 p-0 sm:max-w-xl">
            <legend className="text-sm font-medium text-murekkep">{label}</legend>
            {initial.corrupted && <BozukDegerUyarisi />}
            <div className="max-w-xs">
                <Alan label="Takım sayısı" htmlFor={teamCountId} hint="1 ile 500 arasında.">
                    <input
                        id={teamCountId}
                        type="number"
                        className={inputClass}
                        min={1}
                        max={500}
                        value={teamCount}
                        onChange={(e) => setTeamCount(e.target.value)}
                        readOnly={readOnly}
                        disabled={readOnly}
                        required
                    />
                </Alan>
            </div>
            <div className="space-y-2">
                <p className="text-xs font-medium text-ikincil">Takım başına kategori dağılımı (1–50 kişi)</p>
                {rows.map((row, idx) => (
                    <div key={row.id} className="flex flex-wrap items-end gap-2">
                        <label className="block min-w-36 flex-1 space-y-1 text-xs text-ikincil">
                            <span>Kategori adı</span>
                            <input
                                type="text"
                                className={inputClass}
                                placeholder="programci"
                                value={row.name}
                                onChange={(e) =>
                                    setRows((prev) =>
                                        prev.map((r) => (r.id === row.id ? { ...r, name: e.target.value } : r)),
                                    )
                                }
                                readOnly={readOnly}
                                disabled={readOnly}
                                required
                            />
                        </label>
                        <label className="block w-24 space-y-1 text-xs text-ikincil">
                            <span>Kişi</span>
                            <input
                                type="number"
                                className={inputClass}
                                min={1}
                                max={50}
                                value={row.count}
                                onChange={(e) =>
                                    setRows((prev) =>
                                        prev.map((r) => (r.id === row.id ? { ...r, count: e.target.value } : r)),
                                    )
                                }
                                readOnly={readOnly}
                                disabled={readOnly}
                                required
                            />
                        </label>
                        {!readOnly && (
                            <button
                                type="button"
                                className={dugmeSiniflari('ikincil', 'sm')}
                                onClick={() => setRows((prev) => prev.filter((r) => r.id !== row.id))}
                                disabled={rows.length <= 1}
                                aria-label={`Kategori ${idx + 1} satırını kaldır`}
                            >
                                Kaldır
                            </button>
                        )}
                    </div>
                ))}
                {!readOnly && (
                    <button
                        type="button"
                        className={dugmeSiniflari('ikincil', 'sm')}
                        onClick={() => {
                            setRows((prev) => [...prev, { id: nextId, name: '', count: '1' }]);
                            setNextId((n) => n + 1);
                        }}
                    >
                        + Kategori ekle
                    </button>
                )}
            </div>
            <input type="hidden" name={inputName} value={serialized} />
        </fieldset>
    );
}

type AwardRow = {
    id: number;
    key: string;
    title: string;
    sourceKind: 'genel' | 'halk_oyu' | 'kriter';
    criterionKey: string;
    count: string;
    extra: Record<string, unknown>;
};

function OdulKategorileriAlani({
    label,
    defaultValue,
    readOnly,
    inputName,
}: {
    label: string;
    defaultValue?: string;
    readOnly?: boolean;
    inputName: string;
}) {
    const initial = useMemo(() => {
        const parsed = safeParseJson(defaultValue);
        if (!parsed.hasRaw) return { rows: [] as AwardRow[], corrupted: false };
        if (parsed.ok && Array.isArray(parsed.value)) {
            const rows: AwardRow[] = [];
            let bad = false;
            let idx = 1;
            for (const item of parsed.value) {
                if (!isRecord(item)) {
                    bad = true;
                    continue;
                }
                const key = typeof item.key === 'string' ? item.key : '';
                const title = typeof item.title === 'string' ? item.title : '';
                const kaynak = typeof item.kaynak === 'string' ? item.kaynak : 'genel';
                const adet = typeof item.adet === 'number' && Number.isInteger(item.adet) ? String(item.adet) : '1';
                let sourceKind: AwardRow['sourceKind'] = 'genel';
                let criterionKey = '';
                if (kaynak === 'halk_oyu') {
                    sourceKind = 'halk_oyu';
                } else if (kaynak.startsWith('kriter:')) {
                    sourceKind = 'kriter';
                    criterionKey = kaynak.slice('kriter:'.length);
                } else if (kaynak !== 'genel') {
                    bad = true;
                }
                rows.push({
                    id: idx++,
                    key,
                    title,
                    sourceKind,
                    criterionKey,
                    count: adet,
                    extra: extractExtra(item, ['key', 'title', 'kaynak', 'adet']),
                });
            }
            return { rows, corrupted: bad };
        }
        return { rows: [] as AwardRow[], corrupted: true };
    }, [defaultValue]);

    const [rows, setRows] = useState<AwardRow[]>(initial.rows);
    const [nextId, setNextId] = useState(() => initial.rows.length + 1);

    const serialized = useMemo(() => {
        const usedKeys = new Set<string>();
        const payload = rows.map((row, idx) => {
            const resolvedKey = row.key.trim() || basliktanAnahtar(row.title, usedKeys, idx);
            usedKeys.add(resolvedKey);
            const kaynak =
                row.sourceKind === 'kriter' ? `kriter:${row.criterionKey.trim().toLowerCase()}` : row.sourceKind;
            const adet = parseIntField(row.count) ?? 1;
            return {
                ...row.extra,
                key: resolvedKey,
                title: row.title.trim(),
                kaynak,
                adet,
            };
        });
        return JSON.stringify(payload);
    }, [rows]);

    return (
        <fieldset className="w-full space-y-3 border-0 p-0">
            <legend className="text-sm font-medium text-murekkep">{label}</legend>
            {initial.corrupted && <BozukDegerUyarisi />}
            {rows.length === 0 ? (
                <p className="text-xs text-ikincil">Tanımlı ödül kategorisi yok.</p>
            ) : (
                <div className="space-y-3">
                    {rows.map((row, idx) => (
                        <div
                            key={row.id}
                            className="grid gap-3 rounded-md border border-cizgi bg-zemin/40 p-3 sm:grid-cols-12"
                        >
                            <label className="block space-y-1 text-xs text-ikincil sm:col-span-5">
                                <span>Ödül başlığı</span>
                                <input
                                    type="text"
                                    className={inputClass}
                                    maxLength={150}
                                    placeholder="Birincilik"
                                    value={row.title}
                                    onChange={(e) =>
                                        setRows((prev) =>
                                            prev.map((r) => (r.id === row.id ? { ...r, title: e.target.value } : r)),
                                        )
                                    }
                                    readOnly={readOnly}
                                    disabled={readOnly}
                                    required
                                />
                            </label>
                            <label className="block space-y-1 text-xs text-ikincil sm:col-span-4">
                                <span>Sıralama kaynağı</span>
                                <select
                                    className={inputClass}
                                    value={row.sourceKind}
                                    onChange={(e) =>
                                        setRows((prev) =>
                                            prev.map((r) =>
                                                r.id === row.id
                                                    ? { ...r, sourceKind: e.target.value as AwardRow['sourceKind'] }
                                                    : r,
                                            ),
                                        )
                                    }
                                    disabled={readOnly}
                                >
                                    <option value="genel">Genel jüri puanı</option>
                                    <option value="halk_oyu">Halk oyu</option>
                                    <option value="kriter">Belirli jüri kriteri</option>
                                </select>
                            </label>
                            <label className="block space-y-1 text-xs text-ikincil sm:col-span-2">
                                <span>Adet</span>
                                <input
                                    type="number"
                                    className={inputClass}
                                    min={1}
                                    max={10}
                                    value={row.count}
                                    onChange={(e) =>
                                        setRows((prev) =>
                                            prev.map((r) => (r.id === row.id ? { ...r, count: e.target.value } : r)),
                                        )
                                    }
                                    readOnly={readOnly}
                                    disabled={readOnly}
                                    required
                                />
                            </label>
                            {!readOnly && (
                                <div className="flex items-end sm:col-span-1">
                                    <button
                                        type="button"
                                        className={dugmeSiniflari('ikincil', 'sm', 'w-full')}
                                        onClick={() => setRows((prev) => prev.filter((r) => r.id !== row.id))}
                                        aria-label={`Ödül ${idx + 1} satırını kaldır`}
                                    >
                                        Sil
                                    </button>
                                </div>
                            )}
                            {row.sourceKind === 'kriter' && (
                                <label className="block space-y-1 text-xs text-ikincil sm:col-span-6">
                                    <span>Kriter anahtarı (küçük harf, rakam, alt çizgi)</span>
                                    <input
                                        type="text"
                                        className={inputClass}
                                        pattern="[a-z0-9_]{1,64}"
                                        maxLength={64}
                                        placeholder="orijinalite"
                                        value={row.criterionKey}
                                        onChange={(e) =>
                                            setRows((prev) =>
                                                prev.map((r) =>
                                                    r.id === row.id ? { ...r, criterionKey: e.target.value } : r,
                                                ),
                                            )
                                        }
                                        readOnly={readOnly}
                                        disabled={readOnly}
                                        required
                                    />
                                </label>
                            )}
                        </div>
                    ))}
                </div>
            )}
            {!readOnly && (
                <button
                    type="button"
                    className={dugmeSiniflari('ikincil', 'sm')}
                    onClick={() => {
                        setRows((prev) => [
                            ...prev,
                            {
                                id: nextId,
                                key: '',
                                title: '',
                                sourceKind: 'genel',
                                criterionKey: '',
                                count: '1',
                                extra: {},
                            },
                        ]);
                        setNextId((n) => n + 1);
                    }}
                >
                    + Ödül kategorisi ekle
                </button>
            )}
            <input type="hidden" name={inputName} value={serialized} />
        </fieldset>
    );
}

function SertifikaKosullariAlani({
    label,
    defaultValue,
    readOnly,
    inputName,
}: {
    label: string;
    defaultValue?: string;
    readOnly?: boolean;
    inputName: string;
}) {
    const devamId = useId();
    const initial = useMemo(() => {
        const parsed = safeParseJson(defaultValue);
        if (!parsed.hasRaw) {
            return {
                devam: '70',
                teslim: false,
                juri: true,
                extra: {} as Record<string, unknown>,
                corrupted: false,
            };
        }
        if (parsed.ok && isRecord(parsed.value)) {
            const rawDevam = parsed.value.devam_esigi_yuzde;
            const rawTeslim = parsed.value.teslim_zorunlu;
            const rawJuri = parsed.value.juri_tum_degerlendirmeler;
            const bad =
                (rawDevam !== undefined && (typeof rawDevam !== 'number' || !Number.isInteger(rawDevam))) ||
                (rawTeslim !== undefined && typeof rawTeslim !== 'boolean') ||
                (rawJuri !== undefined && typeof rawJuri !== 'boolean');
            return {
                devam: typeof rawDevam === 'number' && Number.isInteger(rawDevam) ? String(rawDevam) : '70',
                teslim: typeof rawTeslim === 'boolean' ? rawTeslim : false,
                juri: typeof rawJuri === 'boolean' ? rawJuri : true,
                extra: extractExtra(parsed.value, [
                    'devam_esigi_yuzde',
                    'teslim_zorunlu',
                    'juri_tum_degerlendirmeler',
                ]),
                corrupted: bad,
            };
        }
        return {
            devam: '70',
            teslim: false,
            juri: true,
            extra: {} as Record<string, unknown>,
            corrupted: true,
        };
    }, [defaultValue]);

    const [devam, setDevam] = useState(initial.devam);
    const [teslim, setTeslim] = useState(initial.teslim);
    const [juri, setJuri] = useState(initial.juri);

    const devamNum = parseIntField(devam);
    const serialized =
        devamNum !== null
            ? JSON.stringify({
                  ...initial.extra,
                  devam_esigi_yuzde: devamNum,
                  teslim_zorunlu: teslim,
                  juri_tum_degerlendirmeler: juri,
              })
            : '';

    return (
        <fieldset className="w-full space-y-3 border-0 p-0 sm:max-w-lg">
            <legend className="text-sm font-medium text-murekkep">{label}</legend>
            {initial.corrupted && <BozukDegerUyarisi />}
            <div className="max-w-xs">
                <Alan label="Devam eşiği (%)" htmlFor={devamId} hint="0 ile 100 arasında.">
                    <input
                        id={devamId}
                        type="number"
                        className={inputClass}
                        min={0}
                        max={100}
                        value={devam}
                        onChange={(e) => setDevam(e.target.value)}
                        readOnly={readOnly}
                        disabled={readOnly}
                        required
                    />
                </Alan>
            </div>
            <label className="flex cursor-pointer items-center gap-2.5 text-sm text-murekkep">
                <input
                    type="checkbox"
                    className="h-4 w-4 rounded border-cizgi-koyu accent-vurgu-koyu"
                    checked={teslim}
                    onChange={(e) => setTeslim(e.target.checked)}
                    disabled={readOnly}
                />
                <span>Katılım belgesi için oyun teslimi zorunlu</span>
            </label>
            <label className="flex cursor-pointer items-center gap-2.5 text-sm text-murekkep">
                <input
                    type="checkbox"
                    className="h-4 w-4 rounded border-cizgi-koyu accent-vurgu-koyu"
                    checked={juri}
                    onChange={(e) => setJuri(e.target.checked)}
                    disabled={readOnly}
                />
                <span>Jüri belgesi için tüm atamaların onaylanmış olması gerekir</span>
            </label>
            <input type="hidden" name={inputName} value={serialized} />
        </fieldset>
    );
}

function HatirlatmaSaatleriAlani({
    label,
    defaultValue,
    readOnly,
    inputName,
}: {
    label: string;
    defaultValue?: string;
    readOnly?: boolean;
    inputName: string;
}) {
    const egitimId = useId();
    const teslimId = useId();
    const kabulId = useId();
    const basvuruId = useId();

    const initial = useMemo(() => {
        const parsed = safeParseJson(defaultValue);
        if (!parsed.hasRaw) {
            return {
                egitim: '24',
                teslim: '24',
                kabul: '24',
                basvuru: '24',
                extra: {} as Record<string, unknown>,
                corrupted: false,
            };
        }
        if (parsed.ok && isRecord(parsed.value)) {
            const readOpt = (v: unknown) =>
                typeof v === 'number' && Number.isInteger(v) ? String(v) : undefined;
            const egitim = readOpt(parsed.value.egitim);
            const teslim = readOpt(parsed.value.teslim);
            const kabul = readOpt(parsed.value.kabul);
            const basvuru = readOpt(parsed.value.basvuru);
            const bad =
                (parsed.value.egitim !== undefined && egitim === undefined) ||
                (parsed.value.teslim !== undefined && teslim === undefined) ||
                (parsed.value.kabul !== undefined && kabul === undefined) ||
                (parsed.value.basvuru !== undefined && basvuru === undefined);
            return {
                egitim: egitim ?? '24',
                teslim: teslim ?? '24',
                kabul: kabul ?? '24',
                basvuru: basvuru ?? '24',
                extra: extractExtra(parsed.value, ['egitim', 'teslim', 'kabul', 'basvuru']),
                corrupted: bad,
            };
        }
        return {
            egitim: '24',
            teslim: '24',
            kabul: '24',
            basvuru: '24',
            extra: {} as Record<string, unknown>,
            corrupted: true,
        };
    }, [defaultValue]);

    const [egitim, setEgitim] = useState(initial.egitim);
    const [teslim, setTeslim] = useState(initial.teslim);
    const [kabul, setKabul] = useState(initial.kabul);
    const [basvuru, setBasvuru] = useState(initial.basvuru);

    const serialized = useMemo(() => {
        const out: Record<string, unknown> = { ...initial.extra };
        const eVal = parseIntField(egitim);
        const tVal = parseIntField(teslim);
        const kVal = parseIntField(kabul);
        const bVal = parseIntField(basvuru);
        if (eVal === null || tVal === null || kVal === null) return '';
        out.egitim = eVal;
        out.teslim = tVal;
        out.kabul = kVal;
        if (basvuru.trim() !== '') {
            if (bVal === null) return '';
            out.basvuru = bVal;
        }
        return JSON.stringify(out);
    }, [egitim, teslim, kabul, basvuru, initial.extra]);

    return (
        <fieldset className="w-full space-y-2.5 border-0 p-0 sm:max-w-2xl">
            <legend className="text-sm font-medium text-murekkep">{label}</legend>
            <p className="text-xs text-ikincil">0 ile 168 saat arasında tam sayı girin; 0 ilgili hatırlatmayı kapatır.</p>
            {initial.corrupted && <BozukDegerUyarisi />}
            <div className="grid grid-cols-2 gap-3 sm:grid-cols-4">
                <Alan label="Eğitim (saat)" htmlFor={egitimId}>
                    <input
                        id={egitimId}
                        type="number"
                        className={inputClass}
                        min={0}
                        max={168}
                        value={egitim}
                        onChange={(e) => setEgitim(e.target.value)}
                        readOnly={readOnly}
                        disabled={readOnly}
                        required
                    />
                </Alan>
                <Alan label="Oyun teslimi (saat)" htmlFor={teslimId}>
                    <input
                        id={teslimId}
                        type="number"
                        className={inputClass}
                        min={0}
                        max={168}
                        value={teslim}
                        onChange={(e) => setTeslim(e.target.value)}
                        readOnly={readOnly}
                        disabled={readOnly}
                        required
                    />
                </Alan>
                <Alan label="Davet onayı (saat)" htmlFor={kabulId}>
                    <input
                        id={kabulId}
                        type="number"
                        className={inputClass}
                        min={0}
                        max={168}
                        value={kabul}
                        onChange={(e) => setKabul(e.target.value)}
                        readOnly={readOnly}
                        disabled={readOnly}
                        required
                    />
                </Alan>
                <Alan label="Başvuru kapanışı (saat)" htmlFor={basvuruId}>
                    <input
                        id={basvuruId}
                        type="number"
                        className={inputClass}
                        min={0}
                        max={168}
                        placeholder="İsteğe bağlı"
                        value={basvuru}
                        onChange={(e) => setBasvuru(e.target.value)}
                        readOnly={readOnly}
                        disabled={readOnly}
                    />
                </Alan>
            </div>
            <input type="hidden" name={inputName} value={serialized} />
        </fieldset>
    );
}

function HalkOyuPenceresiAlani({
    label,
    defaultValue,
    readOnly,
    timeZone,
    inputName,
}: {
    label: string;
    defaultValue?: string;
    readOnly?: boolean;
    timeZone?: string;
    inputName: string;
}) {
    const initial = useMemo(() => {
        const parsed = safeParseJson(defaultValue);
        if (!parsed.hasRaw) {
            return { baslangic: '', bitis: '', extra: {} as Record<string, unknown>, corrupted: false };
        }
        if (parsed.ok && isRecord(parsed.value)) {
            const bas = typeof parsed.value.baslangic === 'string' ? parsed.value.baslangic : '';
            const bit = typeof parsed.value.bitis === 'string' ? parsed.value.bitis : '';
            return {
                baslangic: bas,
                bitis: bit,
                extra: extractExtra(parsed.value, ['baslangic', 'bitis']),
                corrupted: !bas || !bit,
            };
        }
        return { baslangic: '', bitis: '', extra: {} as Record<string, unknown>, corrupted: true };
    }, [defaultValue]);

    const [baslangic, setBaslangic] = useState(initial.baslangic);
    const [bitis, setBitis] = useState(initial.bitis);

    const serialized =
        baslangic && bitis
            ? JSON.stringify({ ...initial.extra, baslangic, bitis })
            : '';

    return (
        <fieldset className="w-full space-y-2.5 border-0 p-0 sm:max-w-2xl">
            <legend className="text-sm font-medium text-murekkep">{label}</legend>
            {initial.corrupted && <BozukDegerUyarisi />}
            <div className="grid gap-3 sm:grid-cols-2">
                <TarihSaatAlani
                    label="Başlangıç"
                    timeZone={timeZone}
                    value={baslangic}
                    onChange={(rfc) => setBaslangic(rfc)}
                    readOnly={readOnly}
                    disabled={readOnly}
                    required
                />
                <TarihSaatAlani
                    label="Bitiş"
                    timeZone={timeZone}
                    value={bitis}
                    onChange={(rfc) => setBitis(rfc)}
                    readOnly={readOnly}
                    disabled={readOnly}
                    required
                />
            </div>
            <input type="hidden" name={inputName} value={serialized} />
        </fieldset>
    );
}

function YaraticiGirdiSonTarihiAlani({
    label,
    defaultValue,
    readOnly,
    timeZone,
    inputName,
}: {
    label: string;
    defaultValue?: string;
    readOnly?: boolean;
    timeZone?: string;
    inputName: string;
}) {
    const initial = useMemo(() => {
        const parsed = safeParseJson(defaultValue);
        if (!parsed.hasRaw) return { iso: '', corrupted: false };
        if (parsed.ok && typeof parsed.value === 'string') {
            return { iso: parsed.value, corrupted: false };
        }
        return { iso: '', corrupted: true };
    }, [defaultValue]);

    const [iso, setIso] = useState(initial.iso);

    return (
        <div className="w-full space-y-2 sm:max-w-sm">
            {initial.corrupted && <BozukDegerUyarisi />}
            <TarihSaatAlani
                label={label}
                timeZone={timeZone}
                value={iso}
                onChange={(rfc) => setIso(rfc)}
                readOnly={readOnly}
                disabled={readOnly}
                required
            />
            <input type="hidden" name={inputName} value={iso ? JSON.stringify(iso) : ''} />
        </div>
    );
}

function MaliYetkililerAlani({
    label,
    defaultValue,
    readOnly,
    members = [],
    inputName,
}: {
    label: string;
    defaultValue?: string;
    readOnly?: boolean;
    members?: AyarOrganizator[];
    inputName: string;
}) {
    const initial = useMemo(() => {
        const parsed = safeParseJson(defaultValue);
        if (!parsed.hasRaw) return { selected: [] as number[], corrupted: false };
        if (parsed.ok && Array.isArray(parsed.value)) {
            const ids: number[] = [];
            let bad = false;
            for (const item of parsed.value) {
                if (typeof item === 'number' && Number.isInteger(item) && item > 0) {
                    if (!ids.includes(item)) ids.push(item);
                } else {
                    bad = true;
                }
            }
            return { selected: ids, corrupted: bad };
        }
        return { selected: [] as number[], corrupted: true };
    }, [defaultValue]);

    const [selected, setSelected] = useState<number[]>(initial.selected);

    const organizers = useMemo(
        () =>
            members.filter(
                (m): m is AyarOrganizator & { user_id: number } =>
                    m.role === 'organizer' && !m.revoked_at && typeof m.user_id === 'number' && m.user_id > 0,
            ),
        [members],
    );

    const knownOrganizerIds = useMemo(() => new Set(organizers.map((o) => o.user_id)), [organizers]);
    const unknownIds = selected.filter((id) => !knownOrganizerIds.has(id));

    function toggle(userId: number) {
        setSelected((prev) => (prev.includes(userId) ? prev.filter((id) => id !== userId) : [...prev, userId]));
    }

    return (
        <fieldset className="w-full space-y-2.5 border-0 p-0 sm:max-w-xl">
            <legend className="text-sm font-medium text-murekkep">{label}</legend>
            {initial.corrupted && <BozukDegerUyarisi />}
            {organizers.length === 0 ? (
                <p className="text-xs text-ikincil">Aktif organizatör bulunmuyor.</p>
            ) : (
                <div className="flex flex-wrap gap-2.5">
                    {organizers.map((org) => (
                        <label
                            key={org.user_id}
                            className="inline-flex cursor-pointer items-center gap-2 rounded-md border border-cizgi bg-zemin/40 px-3 py-2 text-sm text-murekkep"
                        >
                            <input
                                type="checkbox"
                                className="h-4 w-4 rounded border-cizgi-koyu accent-vurgu-koyu"
                                checked={selected.includes(org.user_id)}
                                onChange={() => toggle(org.user_id)}
                                disabled={readOnly}
                            />
                            <span>{org.public_name}</span>
                        </label>
                    ))}
                </div>
            )}
            {unknownIds.length > 0 && (
                <div className="flex flex-wrap items-center gap-2 text-xs text-ikincil">
                    <span>Listede olmayan kayıtlı yetkililer:</span>
                    {unknownIds.map((uid) => (
                        <label key={uid} className="inline-flex items-center gap-1.5">
                            <input
                                type="checkbox"
                                checked={selected.includes(uid)}
                                onChange={() => toggle(uid)}
                                disabled={readOnly}
                            />
                            <span>Kullanıcı #{uid}</span>
                        </label>
                    ))}
                </div>
            )}
            <input type="hidden" name={inputName} value={JSON.stringify(selected)} />
        </fieldset>
    );
}

function DepolamaKotasiAlani({
    label,
    defaultValue,
    readOnly,
    inputName,
}: {
    label: string;
    defaultValue?: string;
    readOnly?: boolean;
    inputName: string;
}) {
    const etkinlikId = useId();
    const takimId = useId();
    const kisiId = useId();

    const initial = useMemo(() => {
        const parsed = safeParseJson(defaultValue);
        if (!parsed.hasRaw) {
            return {
                etkinlik: '500',
                takim: '100',
                kisi: '50',
                extra: {} as Record<string, unknown>,
                corrupted: false,
            };
        }
        if (parsed.ok && isRecord(parsed.value)) {
            const readNum = (v: unknown) => (typeof v === 'number' && Number.isInteger(v) ? String(v) : undefined);
            const etkinlik = readNum(parsed.value.etkinlik);
            const takim = readNum(parsed.value.takim);
            const kisi = readNum(parsed.value.kisi);
            const bad =
                (parsed.value.etkinlik !== undefined && etkinlik === undefined) ||
                (parsed.value.takim !== undefined && takim === undefined) ||
                (parsed.value.kisi !== undefined && kisi === undefined);
            return {
                etkinlik: etkinlik ?? '500',
                takim: takim ?? '100',
                kisi: kisi ?? '50',
                extra: extractExtra(parsed.value, ['etkinlik', 'takim', 'kisi']),
                corrupted: bad,
            };
        }
        return {
            etkinlik: '500',
            takim: '100',
            kisi: '50',
            extra: {} as Record<string, unknown>,
            corrupted: true,
        };
    }, [defaultValue]);

    const [etkinlik, setEtkinlik] = useState(initial.etkinlik);
    const [takim, setTakim] = useState(initial.takim);
    const [kisi, setKisi] = useState(initial.kisi);

    const serialized = useMemo(() => {
        const eVal = parseIntField(etkinlik);
        const tVal = parseIntField(takim);
        const kVal = parseIntField(kisi);
        if (eVal === null || tVal === null || kVal === null) return '';
        return JSON.stringify({
            ...initial.extra,
            etkinlik: eVal,
            takim: tVal,
            kisi: kVal,
        });
    }, [etkinlik, takim, kisi, initial.extra]);

    return (
        <fieldset className="w-full space-y-2.5 border-0 p-0 sm:max-w-xl">
            <legend className="text-sm font-medium text-murekkep">{label}</legend>
            {initial.corrupted && <BozukDegerUyarisi />}
            <div className="grid grid-cols-1 gap-3 sm:grid-cols-3">
                <Alan label="Etkinlik (MB)" htmlFor={etkinlikId}>
                    <input
                        id={etkinlikId}
                        type="number"
                        className={inputClass}
                        min={1}
                        max={10240}
                        value={etkinlik}
                        onChange={(e) => setEtkinlik(e.target.value)}
                        readOnly={readOnly}
                        disabled={readOnly}
                        required
                    />
                </Alan>
                <Alan label="Takım (MB)" htmlFor={takimId}>
                    <input
                        id={takimId}
                        type="number"
                        className={inputClass}
                        min={1}
                        max={10240}
                        value={takim}
                        onChange={(e) => setTakim(e.target.value)}
                        readOnly={readOnly}
                        disabled={readOnly}
                        required
                    />
                </Alan>
                <Alan label="Kişi (MB)" htmlFor={kisiId}>
                    <input
                        id={kisiId}
                        type="number"
                        className={inputClass}
                        min={1}
                        max={10240}
                        value={kisi}
                        onChange={(e) => setKisi(e.target.value)}
                        readOnly={readOnly}
                        disabled={readOnly}
                        required
                    />
                </Alan>
            </div>
            <input type="hidden" name={inputName} value={serialized} />
        </fieldset>
    );
}

export function AyarAlani({
    settingKey,
    label,
    defaultValue,
    readOnly = false,
    timeZone,
    members,
    inputName = 'value',
}: AyarAlaniProps) {
    const tz = guvenliSaatDilimi(timeZone);

    if (settingKey in NUMBER_SETTINGS) {
        return (
            <SayiAlani
                label={label}
                defaultValue={defaultValue}
                readOnly={readOnly}
                inputName={inputName}
                config={NUMBER_SETTINGS[settingKey]}
            />
        );
    }

    if (settingKey in BOOLEAN_SETTINGS) {
        const cfg = BOOLEAN_SETTINGS[settingKey];
        return (
            <EvetHayirAlani
                label={label}
                defaultValue={defaultValue}
                readOnly={readOnly}
                inputName={inputName}
                onLabel={cfg.onLabel}
                offLabel={cfg.offLabel}
            />
        );
    }

    switch (settingKey) {
        case 'saat_dilimi':
            return <SaatDilimiAlani label={label} defaultValue={defaultValue} readOnly={readOnly} inputName={inputName} />;
        case 'takim_boyutu':
            return <TakimBoyutuAlani label={label} defaultValue={defaultValue} readOnly={readOnly} inputName={inputName} />;
        case 'oncelikli_siniflar':
            return <OncelikliSiniflarAlani label={label} defaultValue={defaultValue} readOnly={readOnly} inputName={inputName} />;
        case 'oncelik_sirasi':
            return (
                <SiraliSecimAlani
                    label={label}
                    defaultValue={defaultValue}
                    readOnly={readOnly}
                    inputName={inputName}
                    options={PRIORITY_OPTIONS}
                    allowEmpty={false}
                />
            );
        case 'izinli_eposta_alanlari':
            return <EpostaAlanlariAlani label={label} defaultValue={defaultValue} readOnly={readOnly} inputName={inputName} />;
        case 'yaratici_girdi_turleri':
            return <YaraticiGirdiTurleriAlani label={label} defaultValue={defaultValue} readOnly={readOnly} inputName={inputName} />;
        case 'basvuru_sonuc_tarihi':
        case 'yaratici_girdi_son_tarihi':
            return (
                <YaraticiGirdiSonTarihiAlani
                    label={label}
                    defaultValue={defaultValue}
                    readOnly={readOnly}
                    timeZone={tz}
                    inputName={inputName}
                />
            );
        case 'takim_kurallari':
            return <TakimKurallariAlani label={label} defaultValue={defaultValue} readOnly={readOnly} inputName={inputName} />;
        case 'esitlik_kurallari':
            return (
                <SiraliSecimAlani
                    label={label}
                    defaultValue={defaultValue}
                    readOnly={readOnly}
                    inputName={inputName}
                    options={TIEBREAKER_OPTIONS}
                    allowEmpty={true}
                />
            );
        case 'odul_kategorileri':
            return <OdulKategorileriAlani label={label} defaultValue={defaultValue} readOnly={readOnly} inputName={inputName} />;
        case 'halk_oyu_penceresi':
            return (
                <HalkOyuPenceresiAlani
                    label={label}
                    defaultValue={defaultValue}
                    readOnly={readOnly}
                    timeZone={tz}
                    inputName={inputName}
                />
            );
        case 'sertifika_kosullari':
            return <SertifikaKosullariAlani label={label} defaultValue={defaultValue} readOnly={readOnly} inputName={inputName} />;
        case 'hatirlatma_saatleri':
            return <HatirlatmaSaatleriAlani label={label} defaultValue={defaultValue} readOnly={readOnly} inputName={inputName} />;
        case 'mali_yetkili_kullanicilar':
            return (
                <MaliYetkililerAlani
                    label={label}
                    defaultValue={defaultValue}
                    readOnly={readOnly}
                    members={members}
                    inputName={inputName}
                />
            );
        case 'depolama_kotasi_mb':
            return <DepolamaKotasiAlani label={label} defaultValue={defaultValue} readOnly={readOnly} inputName={inputName} />;
        default:
            return (
                <div className="w-full sm:max-w-md">
                    <Alan label={label}>
                        <input
                            className={inputClass}
                            name={inputName}
                            defaultValue={defaultValue}
                            maxLength={4096}
                            readOnly={readOnly}
                            disabled={readOnly}
                            required
                        />
                    </Alan>
                </div>
            );
    }
}
