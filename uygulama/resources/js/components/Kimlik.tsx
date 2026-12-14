import { Form, Head, Link, usePage } from '@inertiajs/react';
import { useEffect, useState, type ReactNode } from 'react';
import { SayfaBasligi, Uyari } from './Arayuz';

type User = { name: string; is_system_admin: boolean; can_manage_events: boolean; unread_notifications?: number };

export const buttonClass =
    'inline-flex min-h-10 items-center justify-center rounded-md border border-vurgu-koyu bg-vurgu-koyu px-4 py-2 text-sm font-semibold text-white transition hover:opacity-90 disabled:cursor-not-allowed disabled:opacity-55';
export const inputClass =
    'block min-h-10 w-full rounded-md border border-cizgi-koyu bg-kart px-3 py-2 text-murekkep placeholder:text-ikincil/75 focus:border-vurgu-koyu';

type NavItem = { href: string; label: string; badge?: number };

function isNavActive(currentUrl: string, href: string): boolean {
    const clean = currentUrl.split('?')[0];
    if (clean === href) return true;
    return href !== '/' && clean.startsWith(`${href}/`);
}

export function Shell({
    title,
    description,
    actions,
    meta,
    wide = false,
    children,
}: {
    title: string;
    description?: ReactNode;
    actions?: ReactNode;
    meta?: ReactNode;
    wide?: boolean;
    children: ReactNode;
}) {
    const { url, props, flash } = usePage<{ user?: User | null }>();
    const user = props.user;
    const [menuOpen, setMenuOpen] = useState(false);

    useEffect(() => {
        setMenuOpen(false);
    }, [url]);

    useEffect(() => {
        if (!menuOpen) return;
        const onKeyDown = (event: KeyboardEvent) => {
            if (event.key === 'Escape') setMenuOpen(false);
        };
        window.addEventListener('keydown', onKeyDown);
        return () => window.removeEventListener('keydown', onKeyDown);
    }, [menuOpen]);

    const navItems: NavItem[] = [
        { href: '/etkinlikler', label: 'Etkinlikler' },
        { href: '/arsiv', label: 'Arşiv' },
    ];

    if (user) {
        navItems.push(
            { href: '/bildirimler', label: 'Bildirimler', badge: user.unread_notifications || undefined },
            { href: '/sertifikalarim', label: 'Sertifikalarım' },
            { href: '/oturumlar', label: 'Oturumlar' },
        );
        if (user.can_manage_events) {
            navItems.push(
                { href: '/yonetim/etkinlikler', label: 'Etkinlik yönetimi' },
                { href: '/yonetim/istatistik', label: 'İstatistik' },
            );
        }
        navItems.push({ href: '/parola-degistir', label: 'Parola değiştir' });
        if (user.is_system_admin) {
            navItems.push(
                { href: '/yonetim/kullanicilar', label: 'Kullanıcılar' },
                { href: '/yonetim/fakulteler', label: 'Fakülteler' },
                { href: '/yonetim/denetim', label: 'Denetim kaydı' },
            );
        }
    } else {
        navItems.push(
            { href: '/sertifika-dogrula', label: 'Sertifika doğrula' },
            { href: '/giris', label: 'Giriş yap' },
        );
    }

    const containerClass = wide ? 'mx-auto w-full max-w-6xl px-4 sm:px-6' : 'mx-auto w-full max-w-5xl px-4 sm:px-6';

    return (
        <div className="min-h-screen bg-zemin text-murekkep">
            <Head title={title} />
            <a
                href="#icerik"
                className="sr-only focus:not-sr-only focus:fixed focus:left-4 focus:top-4 focus:z-50 focus:rounded-md focus:bg-vurgu focus:px-4 focus:py-2 focus:text-sm focus:font-semibold focus:text-gece"
            >
                İçeriğe geç
            </a>

            <header className="bg-gece text-gece-murekkep">
                <div className="border-b border-gece-cizgi">
                    <div className={`${containerClass} flex min-h-16 items-center justify-between gap-4 py-2.5`}>
                        <a
                            href="/"
                            className="inline-flex min-h-10 shrink-0 items-center gap-2.5 font-baslik text-base font-bold tracking-tight text-gece-murekkep hover:text-white"
                        >
                            <svg width="22" height="22" viewBox="0 0 24 24" fill="none" aria-hidden="true">
                                <polygon
                                    points="12,3 21,19 3,19"
                                    stroke="currentColor"
                                    strokeWidth="1.8"
                                    strokeLinejoin="round"
                                />
                                <circle cx="12" cy="14" r="2.2" fill="var(--color-vurgu)" />
                            </svg>
                            <span>Game Jam</span>
                        </a>

                        <nav aria-label="Ana menü" className="hidden flex-1 flex-wrap items-center gap-x-1 gap-y-1 md:flex">
                            {navItems.map((item) => {
                                const active = isNavActive(url, item.href);
                                return (
                                    <Link
                                        key={item.href}
                                        href={item.href}
                                        aria-current={active ? 'page' : undefined}
                                        className={`inline-flex min-h-9 items-center gap-1.5 rounded-md px-2.5 py-1.5 text-sm font-medium transition ${
                                            active
                                                ? 'bg-gece-yuzey text-white ring-1 ring-vurgu/70'
                                                : 'text-gece-ikincil hover:bg-gece-yuzey hover:text-gece-murekkep'
                                        }`}
                                    >
                                        <span>{item.label}</span>
                                        {item.badge ? (
                                            <span className="rounded-full bg-vurgu px-1.5 py-0.5 font-mono text-[11px] font-semibold text-gece">
                                                {item.badge}
                                            </span>
                                        ) : null}
                                    </Link>
                                );
                            })}
                        </nav>

                        <div className="hidden shrink-0 items-center gap-3 md:flex">
                            {user && (
                                <>
                                    <span className="max-w-36 truncate text-xs text-gece-ikincil" title={user.name}>
                                        {user.name}
                                    </span>
                                    <Form action="/cikis" method="post">
                                        {({ processing }) => (
                                            <button
                                                type="submit"
                                                disabled={processing}
                                                className="inline-flex min-h-10 items-center rounded-md border border-gece-cizgi bg-gece-yuzey px-3 py-1.5 text-xs font-semibold text-gece-murekkep hover:border-vurgu/70 hover:text-white"
                                            >
                                                Çıkış yap
                                            </button>
                                        )}
                                    </Form>
                                </>
                            )}
                        </div>

                        <button
                            type="button"
                            className="inline-flex min-h-10 min-w-10 items-center justify-center rounded-md border border-gece-cizgi bg-gece-yuzey text-gece-murekkep hover:border-vurgu/70 hover:text-white md:hidden"
                            aria-expanded={menuOpen}
                            aria-controls="mobil-ana-menu"
                            aria-label={menuOpen ? 'Menüyü kapat' : 'Menüyü aç'}
                            onClick={() => setMenuOpen((prev) => !prev)}
                        >
                            {menuOpen ? (
                                <svg width="20" height="20" viewBox="0 0 24 24" fill="none" aria-hidden="true">
                                    <line x1="5" y1="5" x2="19" y2="19" stroke="currentColor" strokeWidth="2" strokeLinecap="round" />
                                    <line x1="19" y1="5" x2="5" y2="19" stroke="currentColor" strokeWidth="2" strokeLinecap="round" />
                                </svg>
                            ) : (
                                <svg width="20" height="20" viewBox="0 0 24 24" fill="none" aria-hidden="true">
                                    <line x1="4" y1="7" x2="20" y2="7" stroke="currentColor" strokeWidth="2" strokeLinecap="round" />
                                    <line x1="4" y1="12" x2="20" y2="12" stroke="currentColor" strokeWidth="2" strokeLinecap="round" />
                                    <line x1="4" y1="17" x2="20" y2="17" stroke="currentColor" strokeWidth="2" strokeLinecap="round" />
                                </svg>
                            )}
                        </button>
                    </div>

                    {menuOpen && (
                        <nav
                            id="mobil-ana-menu"
                            aria-label="Mobil ana menü"
                            className="border-t border-gece-cizgi bg-gece-yuzey px-4 py-3 md:hidden"
                        >
                            <div className="flex flex-col gap-1">
                                {navItems.map((item) => {
                                    const active = isNavActive(url, item.href);
                                    return (
                                        <Link
                                            key={item.href}
                                            href={item.href}
                                            aria-current={active ? 'page' : undefined}
                                            className={`flex min-h-10 items-center justify-between rounded-md px-3 py-2 text-sm font-medium ${
                                                active
                                                    ? 'bg-gece text-white ring-1 ring-vurgu/70'
                                                    : 'text-gece-murekkep hover:bg-gece/60'
                                            }`}
                                        >
                                            <span>{item.label}</span>
                                            {item.badge ? (
                                                <span className="rounded-full bg-vurgu px-2 py-0.5 font-mono text-xs font-semibold text-gece">
                                                    {item.badge}
                                                </span>
                                            ) : null}
                                        </Link>
                                    );
                                })}
                                {user && (
                                    <div className="mt-2 flex items-center justify-between gap-3 border-t border-gece-cizgi pt-3">
                                        <span className="truncate text-xs text-gece-ikincil">{user.name}</span>
                                        <Form action="/cikis" method="post">
                                            {({ processing }) => (
                                                <button
                                                    type="submit"
                                                    disabled={processing}
                                                    className="inline-flex min-h-10 items-center rounded-md border border-gece-cizgi bg-gece px-3.5 py-2 text-xs font-semibold text-gece-murekkep hover:border-vurgu/70 hover:text-white"
                                                >
                                                    Çıkış yap
                                                </button>
                                            )}
                                        </Form>
                                    </div>
                                )}
                            </div>
                        </nav>
                    )}
                </div>

                <div className={`${containerClass} py-6 sm:py-7`}>
                    <SayfaBasligi title={title} description={description} actions={actions} meta={meta} onDark />
                </div>
            </header>

            <main id="icerik" className={`${containerClass} space-y-6 py-6 sm:py-8`}>
                {typeof flash.notice === 'string' && (
                    <Uyari ton="basari" role="status">
                        {flash.notice}
                    </Uyari>
                )}
                {children}
            </main>
        </div>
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
    return (
        <label className="block space-y-1.5">
            <span>{current ? 'Mevcut parola' : login ? 'Parola' : 'Yeni parola'}</span>
            <input
                className={inputClass}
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
    return (
        <label className="block space-y-1.5">
            <span>E-posta</span>
            <input className={inputClass} name="email" type="email" autoComplete="email" maxLength={254} required />
        </label>
    );
}
