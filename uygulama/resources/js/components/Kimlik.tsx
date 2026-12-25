import { Head, Link, usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';
import { type BolgeTuru, KamusalProvider, SayfaBasligi, Sekmeler, useKamusal, Uyari } from './Arayuz';
import { EtkinlikMenusu, type EventNav } from './EtkinlikMenusu';
import { kapsayici, type User, UstMenu } from './UstMenu';

export const buttonClass =
    'inline-flex min-h-10 items-center justify-center rounded-md border border-vurgu-koyu bg-vurgu-koyu px-4 py-2 text-sm font-semibold text-white transition hover:opacity-90 disabled:cursor-not-allowed disabled:opacity-55';
export const inputClass =
    'block min-h-10 w-full rounded-md border border-cizgi-koyu bg-kart px-3 py-2 text-murekkep placeholder:text-ikincil/75 focus:border-vurgu-koyu';

export const kamusalButtonClass =
    'inline-flex min-h-10 items-center justify-center rounded-md border border-vurgu bg-vurgu px-5 py-2 text-sm font-semibold text-gece transition hover:brightness-110 disabled:cursor-not-allowed disabled:opacity-55';
export const kamusalInputClass =
    'block min-h-10 w-full rounded-md border border-[rgba(var(--murekkep-rgb),0.2)] bg-gece-yuzey px-3.5 py-2 text-gece-murekkep placeholder:text-[rgba(var(--murekkep-rgb),0.52)] focus:border-vurgu';

const sistemSayfalari = [
    { href: '/yonetim/kullanicilar', label: 'Kullanıcılar' },
    { href: '/yonetim/fakulteler', label: 'Fakülteler' },
    { href: '/yonetim/denetim', label: 'Denetim kaydı' },
];

// Bütün sayfaların kabuğu. variant yalnız kart ve düğme ayrıntılarını etkiler; menü, genişlik,
// başlık ve tema her sayfada aynıdır.
export function Shell({
    title,
    description,
    actions,
    meta,
    variant = 'panel',
    zone,
    zoneLabel,
    children,
}: {
    title: string;
    description?: ReactNode;
    actions?: ReactNode;
    meta?: ReactNode;
    wide?: boolean;
    variant?: 'panel' | 'kamusal';
    zone?: BolgeTuru;
    zoneLabel?: string;
    children: ReactNode;
}) {
    const { url, props, flash } = usePage<{ user?: User | null; event_nav?: EventNav | null }>();
    const path = url.split('?')[0];
    const sistem = sistemSayfalari.some((s) => path.startsWith(s.href));
    const eventNav = props.event_nav;
    // Etkinlik adı yönetim sayfalarında üst satırda durur; başlıkta yalnız sayfanın adı kalır.
    const baslik = eventNav && title !== eventNav.name ? title.replace(`${eventNav.name} — `, '').replace(` · ${eventNav.name}`, '') : title;
    const ustBilgi = meta ?? (eventNav ? <span>{eventNav.name}</span> : undefined);
    const icerik = (
        <>
            {typeof flash.notice === 'string' && (
                <Uyari ton="basari" role="status">
                    {flash.notice}
                </Uyari>
            )}
            {children}
        </>
    );

    return (
        <KamusalProvider value={variant === 'kamusal'}>
            <div className={`site ${variant} flex min-h-screen flex-col bg-zemin text-murekkep`}>
                <Head title={title} />
                <a
                    href="#icerik"
                    className="sr-only focus:not-sr-only focus:fixed focus:left-4 focus:top-4 focus:z-50 focus:rounded-md focus:bg-vurgu focus:px-4 focus:py-2 focus:text-sm focus:font-semibold focus:text-gece"
                >
                    İçeriğe geç
                </a>
                <header>
                    <UstMenu />
                    <div className={`${kapsayici} pb-2 pt-8 sm:pt-10`}>
                        <SayfaBasligi title={baslik} description={description} actions={actions} meta={ustBilgi} zone={zone} zoneLabel={zoneLabel} />
                        {sistem && (
                            <Sekmeler className="mt-6" label="Sistem sayfaları"
                                items={sistemSayfalari.map((s) => ({ key: s.href, label: s.label, href: s.href, active: path.startsWith(s.href) }))} />
                        )}
                    </div>
                </header>
                {eventNav ? (
                    <div className={`${kapsayici} flex flex-1 flex-col gap-6 py-6 md:flex-row md:gap-8 sm:py-8`}>
                        <EtkinlikMenusu event={eventNav} url={url} />
                        <main id="icerik" className="min-w-0 flex-1 space-y-6">{icerik}</main>
                    </div>
                ) : (
                    <main id="icerik" className={`${kapsayici} flex-1 space-y-6 py-6 sm:py-8`}>{icerik}</main>
                )}
                <footer className="mt-8 border-t border-cizgi">
                    <div className={`${kapsayici} flex flex-wrap items-center justify-between gap-x-6 gap-y-2 py-6 text-xs text-ikincil`}>
                        <p>Balıkesir Üniversitesi Oyun Geliştirme Topluluğu</p>
                        <Link href="/sertifika-dogrula" className="text-ikincil hover:text-murekkep">Sertifika doğrula</Link>
                    </div>
                </footer>
            </div>
        </KamusalProvider>
    );
}

export function Errors({ errors }: { errors: Partial<Record<string, string | string[]>> }) {
    const messages = Object.values(errors)
        .flat()
        .filter((message): message is string => Boolean(message));
    return (
        messages.length > 0 && (
            <Uyari ton="hata" role="alert">
                <ul className="list-disc space-y-1 pl-4">
                    {messages.map((message) => (
                        <li key={message}>{message}</li>
                    ))}
                </ul>
            </Uyari>
        )
    );
}

export function PasswordInput({ current = false, login = false }: { current?: boolean; login?: boolean }) {
    const kamusal = useKamusal();
    return (
        <label className="block space-y-1.5">
            <span>{current ? 'Mevcut parola' : login ? 'Parola' : 'Yeni parola'}</span>
            <input
                className={kamusal ? kamusalInputClass : inputClass}
                name={current ? 'current_password' : 'password'}
                type="password"
                autoComplete={current || login ? 'current-password' : 'new-password'}
                minLength={current || login ? undefined : 10}
                maxLength={72}
                required
            />
        </label>
    );
}

export function EmailInput() {
    const kamusal = useKamusal();
    return (
        <label className="block space-y-1.5">
            <span>E-posta</span>
            <input className={kamusal ? kamusalInputClass : inputClass} name="email" type="email" autoComplete="email" maxLength={254} required />
        </label>
    );
}
