import { Form, Link } from '@inertiajs/react';
import { dugmeSiniflari, Uyari } from '../../components/Arayuz';
import { buttonClass, Shell } from '../../components/Kimlik';

type Session = {
    reference: string;
    ip_address: string | null;
    user_agent: string | null;
    last_activity: string;
    current: boolean;
};

export default function Oturumlar({ sessions, shared }: { sessions: Session[] | null; shared: boolean }) {
    const rows = sessions ?? [];
    return (
        <Shell
            title="Hesabım"
            description="Hesabınızın açık olduğu cihazlar."
            actions={!shared && <Link className={dugmeSiniflari('ikincil', 'md')} href="/parola-degistir">Parola değiştir</Link>}
        >
            {shared && (
                <Uyari ton="bilgi">
                    Bu örnek hesabı aynı anda başka ziyaretçiler de kullanabilir. Onların oturumu kapatılamaz, IP adresleri kısaltılarak gösterilir.
                </Uyari>
            )}
            {!shared && rows.some((row) => !row.current) && (
                <Form method="post" action="/oturumlar/digerlerini-kapat">
                    {({ processing }) => (
                        <button className={buttonClass} type="submit" disabled={processing}>Diğer oturumları kapat</button>
                    )}
                </Form>
            )}
            {rows.length === 0 && <p>Aktif oturum bulunamadı.</p>}
            <ul className="divide-y divide-cizgi">
                {rows.map((row) => (
                    <li key={row.reference} className="flex flex-wrap items-start justify-between gap-4 py-4">
                        <div className="min-w-0 space-y-1 break-words">
                            <h2 className="font-medium">{row.current ? 'Bu oturum' : 'Diğer oturum'}</h2>
                            <p>Cihaz veya tarayıcı · {row.user_agent || 'Bilinmiyor'}</p>
                            <p>IP adresi · {row.ip_address || 'Bilinmiyor'}</p>
                            <p>Son etkinlik · <time dateTime={row.last_activity}>{new Date(row.last_activity).toLocaleString('tr-TR')}</time></p>
                        </div>
                        {(!shared || row.current) && <Form method="delete" action={`/oturumlar/${row.reference}`}>
                            {({ processing }) => (
                                <button className={buttonClass} type="submit" disabled={processing}>Oturumu kapat</button>
                            )}
                        </Form>}
                    </li>
                ))}
            </ul>
        </Shell>
    );
}
