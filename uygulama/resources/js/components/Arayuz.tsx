import { Link } from '@inertiajs/react';
import { createContext, useContext, type ButtonHTMLAttributes, type ReactNode } from 'react';

const KamusalContext = createContext(false);

export function KamusalProvider({ value, children }: { value: boolean; children: ReactNode }) {
    return <KamusalContext.Provider value={value}>{children}</KamusalContext.Provider>;
}

export function useKamusal(): boolean {
    return useContext(KamusalContext);
}

export type BolgeTuru = 'liman' | 'kamp' | 'volkan' | 'kale';

export function BolgeRozeti({ zone, label }: { zone: BolgeTuru; label: string }) {
    return (
        <span className="bolge-rozet">
            {zone === 'liman' && (
                <svg width="14" height="14" viewBox="0 0 24 24" fill="none" aria-hidden="true">
                    <path d="M12 3v4M9 21h6M10 10h4l1 11H9l1-11Z" stroke="currentColor" strokeWidth="1.8" strokeLinejoin="round" />
                    <circle cx="12" cy="7" r="2" fill="var(--color-altin)" />
                </svg>
            )}
            {zone === 'kamp' && (
                <svg width="14" height="14" viewBox="0 0 24 24" fill="none" aria-hidden="true">
                    <path
                        d="M12 3c2.5 3.5 5 6 5 10a5 5 0 0 1-10 0c0-2.5 1.4-4.8 3-6.5 0 1.8.8 3 2 3.5-.5-2.2-.8-4.5 0-7Z"
                        stroke="currentColor"
                        strokeWidth="1.7"
                        strokeLinejoin="round"
                    />
                </svg>
            )}
            {zone === 'volkan' && (
                <svg width="14" height="14" viewBox="0 0 24 24" fill="none" aria-hidden="true">
                    <path d="M4 19 10 7h4l6 12H4Z" stroke="currentColor" strokeWidth="1.8" strokeLinejoin="round" />
                    <path d="M10 7c1-2 3-2 4 0" stroke="var(--color-vurgu)" strokeWidth="1.8" strokeLinecap="round" />
                </svg>
            )}
            {zone === 'kale' && (
                <svg width="14" height="14" viewBox="0 0 24 24" fill="none" aria-hidden="true">
                    <path d="M5 20V8h3v3h2V8h4v3h2V8h3v12H5Z" stroke="currentColor" strokeWidth="1.8" strokeLinejoin="round" />
                </svg>
            )}
            <span>{label}</span>
        </span>
    );
}

export type DugmeVaryant = 'birincil' | 'ikincil' | 'tehlike' | 'baglanti';
export type DugmeBoyut = 'sm' | 'md';

const dugmeVaryantSinif: Record<DugmeVaryant, string> = {
    birincil: 'border-vurgu-koyu bg-vurgu-koyu text-white hover:opacity-90',
    ikincil: 'border-cizgi-koyu bg-kart text-murekkep hover:bg-zemin-ikincil',
    tehlike: 'border-hata bg-hata text-white hover:opacity-90',
    baglanti: 'border-transparent bg-transparent px-1 text-vurgu-koyu underline hover:bg-transparent hover:text-murekkep',
};

const dugmeKamusalVaryantSinif: Record<DugmeVaryant, string> = {
    birincil: 'border-vurgu bg-vurgu text-gece hover:brightness-110',
    ikincil:
        'border-[rgba(240,236,227,0.2)] bg-gece-yuzey text-gece-murekkep hover:border-altin/60 hover:bg-gece-yuzey-acik hover:text-white',
    tehlike: 'border-red-500/70 bg-red-600 text-white hover:bg-red-500',
    baglanti: 'border-transparent bg-transparent px-1 text-altin underline hover:bg-transparent hover:text-gece-murekkep',
};

const dugmeBoyutSinif: Record<DugmeBoyut, string> = {
    sm: 'min-h-10 px-3.5 py-1.5 text-xs',
    md: 'min-h-10 px-4 py-2 text-sm',
};

export function dugmeSiniflari(variant: DugmeVaryant = 'ikincil', size: DugmeBoyut = 'md', extra = '', kamusal = false): string {
    return [
        'inline-flex items-center justify-center gap-1.5 rounded-md border font-semibold transition disabled:cursor-not-allowed disabled:opacity-55',
        kamusal ? dugmeKamusalVaryantSinif[variant] : dugmeVaryantSinif[variant],
        dugmeBoyutSinif[size],
        extra,
    ]
        .filter(Boolean)
        .join(' ');
}

export function Dugme({
    variant = 'ikincil',
    size = 'md',
    className = '',
    type = 'button',
    ...rest
}: ButtonHTMLAttributes<HTMLButtonElement> & {
    variant?: DugmeVaryant;
    size?: DugmeBoyut;
}) {
    const kamusal = useKamusal();
    return <button type={type} className={dugmeSiniflari(variant, size, className, kamusal)} {...rest} />;
}

export function SayfaBasligi({
    title,
    description,
    actions,
    meta,
    zone,
    zoneLabel,
    onDark = false,
    kamusal = false,
}: {
    title: string;
    description?: ReactNode;
    actions?: ReactNode;
    meta?: ReactNode;
    zone?: BolgeTuru;
    zoneLabel?: string;
    onDark?: boolean;
    kamusal?: boolean;
}) {
    if (kamusal) {
        return (
            <div className="flex flex-col gap-5 sm:flex-row sm:items-end sm:justify-between">
                <div className="min-w-0 space-y-3">
                    {(zone && zoneLabel) || meta ? (
                        <div className="flex flex-wrap items-center gap-3 text-xs font-medium text-[rgba(240,236,227,0.78)]">
                            {zone && zoneLabel && <BolgeRozeti zone={zone} label={zoneLabel} />}
                            {meta && <div className="flex flex-wrap items-center gap-2">{meta}</div>}
                        </div>
                    ) : null}
                    <h1 className="font-baslik text-[clamp(1.9rem,4vw,3.15rem)] font-extrabold leading-[1.08] tracking-[-0.025em] text-gece-murekkep">
                        {title}
                    </h1>
                    {description && (
                        <div className="max-w-2xl text-base leading-relaxed text-[rgba(240,236,227,0.78)] sm:text-[1.05rem]">
                            {description}
                        </div>
                    )}
                </div>
                {actions && <div className="flex shrink-0 flex-wrap items-center gap-2.5">{actions}</div>}
            </div>
        );
    }

    return (
        <div className="flex flex-col gap-3 sm:flex-row sm:items-end sm:justify-between">
            <div className="min-w-0 space-y-1.5">
                {meta && (
                    <div className={`flex flex-wrap items-center gap-2 text-xs font-medium ${onDark ? 'text-gece-ikincil' : 'text-ikincil'}`}>
                        {meta}
                    </div>
                )}
                <h1 className={`font-baslik text-2xl font-bold tracking-tight sm:text-3xl ${onDark ? 'text-gece-murekkep' : 'text-murekkep'}`}>
                    {title}
                </h1>
                {description && (
                    <div className={`max-w-3xl text-sm ${onDark ? 'text-gece-ikincil' : 'text-ikincil'}`}>
                        {description}
                    </div>
                )}
            </div>
            {actions && <div className="flex shrink-0 flex-wrap items-center gap-2">{actions}</div>}
        </div>
    );
}

const kartDolgu = {
    none: '',
    sm: 'p-4',
    md: 'p-5',
    lg: 'p-6',
};

export function Kart({
    children,
    className = '',
    padding = 'md',
    as = 'section',
}: {
    children: ReactNode;
    className?: string;
    padding?: keyof typeof kartDolgu;
    as?: 'section' | 'article' | 'div';
}) {
    const kamusal = useKamusal();
    const Etiket = as;
    const base = kamusal
        ? 'rounded-xl border border-[rgba(240,236,227,0.16)] bg-gece-kart text-gece-murekkep'
        : 'rounded-lg border border-cizgi bg-kart';
    return <Etiket className={`${base} ${kartDolgu[padding]} ${className}`.trim()}>{children}</Etiket>;
}

export function Alan({
    label,
    htmlFor,
    hint,
    error,
    required,
    children,
    className = '',
}: {
    label: string;
    htmlFor?: string;
    hint?: ReactNode;
    error?: string | string[];
    required?: boolean;
    children: ReactNode;
    className?: string;
}) {
    const kamusal = useKamusal();
    const errorText = Array.isArray(error) ? error.filter(Boolean).join(' ') : error;
    return (
        <div className={`space-y-1.5 ${className}`.trim()}>
            <label htmlFor={htmlFor} className={`block text-sm font-medium ${kamusal ? 'text-gece-murekkep' : 'text-murekkep'}`}>
                {label}
                {required && <span className={`ml-0.5 ${kamusal ? 'text-vurgu' : 'text-vurgu-koyu'}`} aria-hidden="true">*</span>}
            </label>
            {children}
            {hint && <p className={`text-xs ${kamusal ? 'text-[rgba(240,236,227,0.72)]' : 'text-ikincil'}`}>{hint}</p>}
            {errorText && (
                <p role="alert" className={`text-xs font-medium ${kamusal ? 'text-red-300' : 'text-hata'}`}>
                    {errorText}
                </p>
            )}
        </div>
    );
}

export function Tablo({ children, className = '' }: { children: ReactNode; className?: string }) {
    return <div className={`tablo-kapsayici ${className}`.trim()}>{children}</div>;
}

export function BosDurum({
    title,
    description,
    action,
    className = '',
}: {
    title: string;
    description?: ReactNode;
    action?: ReactNode;
    className?: string;
}) {
    const kamusal = useKamusal();
    return (
        <div
            className={
                kamusal
                    ? `rounded-xl border border-dashed border-[rgba(240,236,227,0.22)] bg-gece-kart/80 px-6 py-12 text-center ${className}`.trim()
                    : `rounded-lg border border-dashed border-cizgi-koyu bg-kart/70 px-6 py-8 text-center ${className}`.trim()
            }
        >
            <p className={`font-baslik text-lg font-semibold ${kamusal ? 'text-gece-murekkep' : 'text-base text-murekkep'}`}>{title}</p>
            {description && (
                <p className={`mx-auto mt-1.5 max-w-md text-sm ${kamusal ? 'text-[rgba(240,236,227,0.74)]' : 'text-ikincil'}`}>
                    {description}
                </p>
            )}
            {action && <div className="mt-5 flex justify-center">{action}</div>}
        </div>
    );
}

export type RozetTon = 'notr' | 'basari' | 'uyari' | 'hata' | 'bilgi' | 'altin' | 'vurgu';

const rozetSinif: Record<RozetTon, string> = {
    notr: 'border-cizgi-koyu bg-zemin-ikincil text-murekkep',
    basari: 'border-basari-cizgi bg-basari-zemin text-basari',
    uyari: 'border-uyari-cizgi bg-uyari-zemin text-uyari',
    hata: 'border-hata-cizgi bg-hata-zemin text-hata',
    bilgi: 'border-bilgi-cizgi bg-bilgi-zemin text-bilgi',
    altin: 'border-uyari-cizgi bg-altin/25 text-altin-koyu',
    vurgu: 'border-vurgu/40 bg-vurgu-acik text-vurgu-koyu',
};

const rozetKamusalSinif: Record<RozetTon, string> = {
    notr: 'border-[rgba(240,236,227,0.2)] bg-gece-yuzey text-[rgba(240,236,227,0.88)]',
    basari: 'border-emerald-400/35 bg-emerald-500/15 text-emerald-200',
    uyari: 'border-altin/40 bg-altin/15 text-altin',
    hata: 'border-red-400/40 bg-red-500/15 text-red-200',
    bilgi: 'border-cyan-300/30 bg-gece-su/60 text-cyan-100',
    altin: 'border-altin/40 bg-altin/15 text-altin',
    vurgu: 'border-vurgu/45 bg-vurgu/18 text-[#ffb294]',
};

export function durumTonu(status: string): RozetTon {
    switch (status.toLowerCase()) {
        case 'published':
        case 'approved':
        case 'accepted':
        case 'paid':
        case 'resolved':
        case 'active':
        case 'valid':
        case 'submitted':
            return 'basari';
        case 'archived':
        case 'info':
            return 'bilgi';
        case 'pending':
        case 'waitlist':
        case 'in_review':
        case 'open':
            return 'altin';
        case 'rejected':
        case 'removed':
        case 'revoked':
        case 'cancelled':
        case 'failed':
        case 'overdue':
            return 'hata';
        case 'draft':
        default:
            return 'notr';
    }
}

export function DurumRozeti({
    children,
    ton = 'notr',
    className = '',
}: {
    children: ReactNode;
    ton?: RozetTon;
    className?: string;
}) {
    const kamusal = useKamusal();
    return (
        <span
            className={`inline-flex items-center rounded-full border px-2.5 py-0.5 text-xs font-semibold leading-5 ${
                kamusal ? rozetKamusalSinif[ton] : rozetSinif[ton]
            } ${className}`.trim()}
        >
            {children}
        </span>
    );
}

export type UyariTon = 'bilgi' | 'basari' | 'uyari' | 'hata';

const uyariSinif: Record<UyariTon, string> = {
    bilgi: 'border-bilgi-cizgi border-l-bilgi bg-bilgi-zemin text-bilgi',
    basari: 'border-basari-cizgi border-l-basari bg-basari-zemin text-basari',
    uyari: 'border-uyari-cizgi border-l-uyari bg-uyari-zemin text-uyari',
    hata: 'border-hata-cizgi border-l-hata bg-hata-zemin text-hata',
};

const uyariKamusalSinif: Record<UyariTon, string> = {
    bilgi: 'border-cyan-300/25 border-l-cyan-300 bg-gece-su/40 text-gece-murekkep',
    basari: 'border-emerald-400/30 border-l-emerald-400 bg-emerald-950/50 text-emerald-100',
    uyari: 'border-altin/35 border-l-altin bg-amber-950/40 text-amber-100',
    hata: 'border-red-400/35 border-l-red-400 bg-red-950/45 text-red-100',
};

export function Uyari({
    children,
    ton = 'bilgi',
    title,
    role,
    className = '',
}: {
    children: ReactNode;
    ton?: UyariTon;
    title?: string;
    role?: 'status' | 'alert';
    className?: string;
}) {
    const kamusal = useKamusal();
    const resolvedRole = role ?? (ton === 'hata' ? 'alert' : 'status');
    return (
        <div
            role={resolvedRole}
            className={`rounded-lg border border-l-4 px-4 py-3 text-sm ${
                kamusal ? uyariKamusalSinif[ton] : uyariSinif[ton]
            } ${className}`.trim()}
        >
            {title && <p className="font-semibold">{title}</p>}
            <div>{children}</div>
        </div>
    );
}

export type SekmeOgesi = {
    key: string;
    label: string;
    href?: string;
    active?: boolean;
    onClick?: () => void;
    count?: number;
};

export function Sekmeler({
    items,
    label = 'Görünüm sekmeleri',
    className = '',
}: {
    items: SekmeOgesi[];
    label?: string;
    className?: string;
}) {
    const kamusal = useKamusal();
    return (
        <nav
            aria-label={label}
            className={`flex flex-wrap gap-1.5 border-b pb-2 ${kamusal ? 'border-[rgba(240,236,227,0.16)]' : 'border-cizgi'} ${className}`.trim()}
        >
            {items.map((item) => {
                const cls = kamusal
                    ? item.active
                        ? 'inline-flex min-h-10 items-center gap-1.5 rounded-md border border-vurgu bg-vurgu px-3.5 py-2 text-sm font-semibold text-gece'
                        : 'inline-flex min-h-10 items-center gap-1.5 rounded-md border border-[rgba(240,236,227,0.16)] bg-gece-yuzey px-3.5 py-2 text-sm font-medium text-gece-murekkep hover:border-altin/50'
                    : item.active
                      ? 'inline-flex min-h-10 items-center gap-1.5 rounded-md border border-vurgu-koyu bg-vurgu-koyu px-3.5 py-2 text-sm font-semibold text-white'
                      : 'inline-flex min-h-10 items-center gap-1.5 rounded-md border border-cizgi bg-kart px-3.5 py-2 text-sm font-medium text-murekkep hover:bg-zemin-ikincil';
                const icerik = (
                    <>
                        <span>{item.label}</span>
                        {typeof item.count === 'number' && (
                            <span
                                className={`font-mono text-xs ${
                                    item.active
                                        ? kamusal
                                            ? 'text-gece/80'
                                            : 'text-white/85'
                                        : kamusal
                                          ? 'text-[rgba(240,236,227,0.72)]'
                                          : 'text-ikincil'
                                }`}
                            >
                                ({item.count})
                            </span>
                        )}
                    </>
                );
                if (item.href) {
                    return (
                        <Link key={item.key} href={item.href} aria-current={item.active ? 'page' : undefined} className={cls}>
                            {icerik}
                        </Link>
                    );
                }
                return (
                    <button key={item.key} type="button" onClick={item.onClick} aria-pressed={item.active} className={cls}>
                        {icerik}
                    </button>
                );
            })}
        </nav>
    );
}
