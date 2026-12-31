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

export type DugmeVaryant = 'birincil' | 'ikincil' | 'tehlike' | 'baglanti';
export type DugmeBoyut = 'sm' | 'md' | 'lg';

const dugmeVaryantSinif: Record<DugmeVaryant, string> = {
    birincil: 'border-vurgu-koyu bg-vurgu-koyu text-white hover:opacity-90',
    ikincil: 'border-cizgi-koyu bg-kart text-murekkep hover:bg-zemin-ikincil',
    tehlike: 'border-hata bg-hata text-white hover:opacity-90',
    baglanti: 'border-transparent bg-transparent px-1 text-vurgu-koyu underline hover:bg-transparent hover:text-murekkep',
};

const dugmeKamusalVaryantSinif: Record<DugmeVaryant, string> = {
    birincil: 'border-vurgu bg-vurgu text-gece hover:brightness-110',
    ikincil:
        'border-[rgba(var(--murekkep-rgb),0.2)] bg-gece-yuzey text-gece-murekkep hover:border-altin/60 hover:bg-gece-yuzey-acik hover:text-gece-murekkep',
    tehlike: 'border-red-500/70 bg-red-600 text-white hover:bg-red-500',
    baglanti: 'border-transparent bg-transparent px-1 text-altin underline hover:bg-transparent hover:text-gece-murekkep',
};

const dugmeBoyutSinif: Record<DugmeBoyut, string> = {
    sm: 'min-h-10 px-3.5 py-1.5 text-xs',
    md: 'min-h-10 px-4 py-2 text-sm',
    lg: 'min-h-12 px-6 py-2.5 text-base',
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
        ? 'rounded-xl border border-[rgba(var(--murekkep-rgb),0.16)] bg-gece-kart text-gece-murekkep'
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
            {hint && <p className={`text-xs ${kamusal ? 'text-[rgba(var(--murekkep-rgb),0.72)]' : 'text-ikincil'}`}>{hint}</p>}
            {errorText && (
                <p role="alert" className={`text-xs font-medium text-hata`}>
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
                    ? `rounded-xl border border-dashed border-[rgba(var(--murekkep-rgb),0.22)] bg-gece-kart/80 px-6 py-12 text-center ${className}`.trim()
                    : `rounded-lg border border-dashed border-cizgi-koyu bg-kart/70 px-6 py-8 text-center ${className}`.trim()
            }
        >
            <p className={`font-baslik text-lg font-semibold ${kamusal ? 'text-gece-murekkep' : 'text-base text-murekkep'}`}>{title}</p>
            {description && (
                <p className={`mx-auto mt-1.5 max-w-md text-sm ${kamusal ? 'text-[rgba(var(--murekkep-rgb),0.74)]' : 'text-ikincil'}`}>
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
    ...rozetSinif,
    altin: 'border-altin/40 bg-altin/15 text-altin',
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
    const resolvedRole = role ?? (ton === 'hata' ? 'alert' : 'status');
    return (
        <div
            role={resolvedRole}
            className={`rounded-lg border border-l-4 px-4 py-3 text-sm ${
                uyariSinif[ton]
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
            className={`flex flex-wrap gap-1.5 border-b pb-2 ${kamusal ? 'border-[rgba(var(--murekkep-rgb),0.16)]' : 'border-cizgi'} ${className}`.trim()}
        >
            {items.map((item) => {
                const cls = kamusal
                    ? item.active
                        ? 'inline-flex min-h-10 items-center gap-1.5 rounded-md border border-vurgu bg-vurgu px-3.5 py-2 text-sm font-semibold text-gece'
                        : 'inline-flex min-h-10 items-center gap-1.5 rounded-md border border-[rgba(var(--murekkep-rgb),0.16)] bg-gece-yuzey px-3.5 py-2 text-sm font-medium text-gece-murekkep hover:border-altin/50'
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
                                          ? 'text-[rgba(var(--murekkep-rgb),0.72)]'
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
