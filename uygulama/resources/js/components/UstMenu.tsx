import { Form, Link, usePage } from '@inertiajs/react';
import { useEffect, useRef, useState } from 'react';
import { TemaSecici } from './TemaSecici';

export type NavItem = { href: string; label: string; match?: string[] };
export type User = { name: string; is_system_admin: boolean; can_manage_events: boolean; unread_notifications?: number; team_url?: string };

export const kapsayici = 'mx-auto w-full max-w-[72rem] px-[clamp(1rem,4vw,3rem)]';

function matchLength(path: string, item: NavItem): number {
    const hits = [item.href, ...(item.match ?? [])].filter((p) => path === p || path.startsWith(`${p}/`));
    return Math.max(0, ...hits.map((p) => p.length));
}

// Takım sayfası hem "Etkinlikler" hem "Takımım" altındadır; yalnız en özel eşleşme etkin görünür.
export function activeHref(url: string, items: NavItem[]): string | null {
    const path = url.split('?')[0];
    const best = items.map((item) => ({ item, n: matchLength(path, item) })).sort((a, b) => b.n - a.n)[0];
    return best && best.n > 0 ? best.item.href : null;
}

const ikonDugme =
    'relative inline-flex min-h-10 min-w-10 items-center justify-center rounded-md border border-transparent bg-transparent text-gece-ikincil hover:bg-gece-yuzey hover:text-gece-murekkep';
const hesapSatiri = 'flex min-h-10 w-full items-center justify-start rounded-md border-0 bg-transparent px-3 text-sm font-medium text-gece-murekkep no-underline hover:bg-gece-yuzey-acik';

function Zil({ unread, active }: { unread: number; active: boolean }) {
    return (
        <Link href="/bildirimler" aria-current={active ? 'page' : undefined} className={`${ikonDugme} ${active ? 'text-vurgu' : ''}`}
            aria-label={unread > 0 ? `Bildirimler, ${unread} okunmamış` : 'Bildirimler'} title="Bildirimler">
            <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
                <path d="M6 9a6 6 0 1 1 12 0c0 5 2 6 2 7H4c0-1 2-2 2-7M10 20a2 2 0 0 0 4 0" />
            </svg>
            {unread > 0 && (
                <span className="absolute right-0.5 top-0.5 rounded-full bg-vurgu px-1.5 font-mono text-[11px] font-semibold leading-4 text-gece">{unread}</span>
            )}
        </Link>
    );
}

function HesapBaglantilari() {
    return (
        <>
            <Link className={hesapSatiri} href="/profil">Profilim</Link>
            <Link className={hesapSatiri} href="/oturumlar">Açık oturumlar</Link>
            <Link className={hesapSatiri} href="/sertifikalarim">Sertifikalarım</Link>
            <Form action="/cikis" method="post">
                {({ processing }) => <button type="submit" className={hesapSatiri} disabled={processing}>Çıkış yap</button>}
            </Form>
        </>
    );
}

// Sitedeki tek üst menü. Maddeler sunucudan gelir (services/gezinme.go); her sayfada aynıdır.
export function UstMenu() {
    const { url, props } = usePage<{ user?: User | null; nav?: NavItem[] }>();
    const user = props.user;
    const items = props.nav ?? [];
    const active = activeHref(url, items);
    const unread = user?.unread_notifications ?? 0;
    const [open, setOpen] = useState<'menu' | 'hesap' | null>(null);
    const kok = useRef<HTMLDivElement>(null);

    useEffect(() => setOpen(null), [url]);
    useEffect(() => {
        if (!open) return;
        const kapat = (event: KeyboardEvent | PointerEvent) => {
            if (event instanceof KeyboardEvent ? event.key === 'Escape' : !kok.current?.contains(event.target as Node)) setOpen(null);
        };
        window.addEventListener('keydown', kapat);
        window.addEventListener('pointerdown', kapat);
        return () => {
            window.removeEventListener('keydown', kapat);
            window.removeEventListener('pointerdown', kapat);
        };
    }, [open]);

    return (
        <div ref={kok} className="border-b border-gece-cizgi bg-gece">
            <div className={`${kapsayici} flex min-h-16 items-center gap-4 py-2`}>
                <a href="/" className="inline-flex min-h-10 shrink-0 items-center gap-2.5 font-baslik text-base font-bold tracking-tight text-gece-murekkep no-underline">
                    <svg width="22" height="22" viewBox="0 0 24 24" fill="none" aria-hidden="true">
                        <polygon points="12,3 21,19 3,19" stroke="currentColor" strokeWidth="1.8" strokeLinejoin="round" />
                        <circle cx="12" cy="14" r="2.2" fill="var(--color-vurgu)" />
                    </svg>
                    <span>Game Jam</span>
                </a>

                <nav aria-label="Ana menü" className="hidden items-center gap-1 lg:flex">
                    {items.map((item) => (
                        <Link key={item.href} href={item.href} aria-current={active === item.href ? 'page' : undefined}
                            className={`relative inline-flex min-h-10 items-center px-2.5 text-[0.9375rem] no-underline ${
                                active === item.href
                                    ? 'font-semibold text-gece-murekkep after:absolute after:inset-x-2.5 after:bottom-0.5 after:h-0.5 after:rounded-full after:bg-vurgu'
                                    : 'font-medium text-gece-ikincil hover:text-gece-murekkep'
                            }`}>
                            {item.label}
                        </Link>
                    ))}
                </nav>

                <div className="ml-auto flex shrink-0 items-center gap-1">
                    {user && <Zil unread={unread} active={url.startsWith('/bildirimler')} />}
                    <TemaSecici className={ikonDugme} />
                    {user ? (
                        <div className="relative hidden lg:block">
                            <button type="button" aria-expanded={open === 'hesap'} aria-controls="hesap-menusu"
                                className="inline-flex min-h-10 items-center gap-1.5 rounded-md border border-gece-cizgi bg-transparent px-3 text-sm font-medium text-gece-murekkep hover:bg-gece-yuzey"
                                onClick={() => setOpen(open === 'hesap' ? null : 'hesap')}>
                                <span className="max-w-36 truncate">{user.name}</span>
                                <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.2" strokeLinecap="round" aria-hidden="true"><path d="m6 9 6 6 6-6" /></svg>
                            </button>
                            {open === 'hesap' && (
                                <div id="hesap-menusu" className="absolute right-0 top-full z-40 mt-2 w-52 rounded-lg border border-gece-cizgi bg-gece-yuzey p-1.5">
                                    <HesapBaglantilari />
                                </div>
                            )}
                        </div>
                    ) : (
                        <Link href="/giris" className="inline-flex min-h-10 items-center rounded-md px-3 text-sm font-semibold text-vurgu no-underline">Giriş yap</Link>
                    )}
                    <button type="button" aria-expanded={open === 'menu'} aria-controls="mobil-ana-menu"
                        className="inline-flex min-h-10 items-center gap-1.5 rounded-md border border-gece-cizgi bg-transparent px-3 text-sm font-medium text-gece-murekkep lg:hidden"
                        onClick={() => setOpen(open === 'menu' ? null : 'menu')}>
                        {open === 'menu' ? 'Kapat' : 'Menü'}
                    </button>
                </div>
            </div>

            {open === 'menu' && (
                <div id="mobil-ana-menu" className="border-t border-gece-cizgi bg-gece-yuzey py-2 lg:hidden">
                    <nav aria-label="Ana menü" className={`${kapsayici} flex flex-col`}>
                        {items.map((item) => (
                            <Link key={item.href} href={item.href} aria-current={active === item.href ? 'page' : undefined}
                                className={`flex min-h-11 items-center border-l-2 pl-3 text-sm no-underline ${
                                    active === item.href ? 'border-vurgu font-semibold text-gece-murekkep' : 'border-transparent font-medium text-gece-ikincil'
                                }`}>
                                {item.label}
                            </Link>
                        ))}
                        {user && (
                            <div className="mt-2 border-t border-gece-cizgi pt-2">
                                <p className="px-3 py-1 text-xs text-gece-ikincil">{user.name}</p>
                                <HesapBaglantilari />
                            </div>
                        )}
                    </nav>
                </div>
            )}
        </div>
    );
}
