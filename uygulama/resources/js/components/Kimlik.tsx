import { Form, Head, Link, usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';

type User = { name: string; is_system_admin: boolean; can_manage_events: boolean; unread_notifications?: number };
export const buttonClass = 'rounded bg-slate-900 px-4 py-2 text-sm font-medium text-white disabled:opacity-50';
export const inputClass = 'block w-full rounded border border-slate-400 bg-white px-3 py-2';

export function Shell({ title, children }: { title: string; children: ReactNode }) {
    const { props, flash } = usePage<{ user?: User | null }>();
    const user = props.user;
    return (
        <main className="mx-auto min-h-screen max-w-5xl space-y-6 px-5 py-8 text-slate-900">
            <Head title={title} />
            <nav aria-label="Ana menü" className="flex flex-wrap items-center gap-4 border-b border-slate-300 pb-4 text-sm">
                <Link href="/" className="font-semibold">Game Jam</Link>
                <Link href="/etkinlikler">Etkinlikler</Link>
                <Link href="/arsiv">Arşiv</Link>
                {user ? (
                    <>
                        <Link href="/bildirimler">
                            Bildirimler{user.unread_notifications ? ` (${user.unread_notifications})` : ''}
                        </Link>
                        <Link href="/sertifikalarim">Sertifikalarım</Link>
                        <Link href="/oturumlar">Oturumlar</Link>
                        {user.can_manage_events && <Link href="/yonetim/etkinlikler">Etkinlik yönetimi</Link>}
                        {user.can_manage_events && <Link href="/yonetim/istatistik">İstatistik</Link>}
                        <Link href="/parola-degistir">Parola değiştir</Link>
                        {user.is_system_admin && (
                            <>
                                <Link href="/yonetim/kullanicilar">Kullanıcılar</Link>
                                <Link href="/yonetim/fakulteler">Fakülteler</Link>
                                <Link href="/yonetim/denetim">Denetim kaydı</Link>
                            </>
                        )}
                        <Form action="/cikis" method="post" className="ml-auto">
                            {({ processing }) => (
                                <button className={buttonClass} type="submit" disabled={processing}>Çıkış yap</button>
                            )}
                        </Form>
                    </>
                ) : (
                    <>
                        <Link href="/sertifika-dogrula">Sertifika doğrula</Link>
                        <Link href="/giris">Giriş yap</Link>
                    </>
                )}
            </nav>
            <h1 className="text-2xl font-semibold">{title}</h1>
            {typeof flash.notice === 'string' && <p role="status" className="rounded bg-slate-100 p-3">{flash.notice}</p>}
            {children}
        </main>
    );
}

export function Errors({ errors }: { errors: Partial<Record<string, string | string[]>> }) {
    const messages = Object.values(errors).flat().filter((message): message is string => Boolean(message));
    return messages.length > 0 && (
        <ul role="alert" className="space-y-1 text-sm text-red-800">
            {messages.map((message) => <li key={message}>{message}</li>)}
        </ul>
    );
}

export function PasswordInput({ current = false, login = false }: { current?: boolean; login?: boolean }) {
    return (
        <label className="block space-y-1">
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
        <label className="block space-y-1">
            <span>E-posta</span>
            <input className={inputClass} name="email" type="email" autoComplete="email" maxLength={254} required />
        </label>
    );
}
