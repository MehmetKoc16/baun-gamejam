import { Form, Link } from '@inertiajs/react';
import { BosDurum } from '../../components/Arayuz';
import { buttonClass, Shell } from '../../components/Kimlik';
import { formatDate } from '../../components/Sosyal';

type Notification = {
    id: number; kind: 'duyuru' | 'sertifika' | 'hatirlatma'; title: string; body: string; link: string | null;
    event_name: string | null; created_at: string; read_at: string | null;
};

const kinds: Record<Notification['kind'], string> = { duyuru: 'Duyuru', sertifika: 'Sertifika', hatirlatma: 'Hatırlatma' };

export default function Liste({ page }: { page: { notifications: Notification[]; unread: number } }) {
    return (
        <Shell title="Bildirimler">
            {page.notifications.length === 0 && (
                <BosDurum title="Henüz bildiriminiz yok." description="Duyuru, hatırlatma ve sertifika haberleri burada görünür." />
            )}
            {page.unread > 0 && (
                <div className="flex flex-wrap items-center gap-4">
                    <p>{page.unread} okunmamış bildirim</p>
                    <Form action="/bildirimler/tumunu-okundu" method="post">
                        {({ processing }) => <button className={buttonClass} disabled={processing}>Tümünü okundu say</button>}
                    </Form>
                </div>
            )}
            <ul className="divide-y divide-cizgi">
                {page.notifications.map((n) => (
                    <li key={n.id} className={'space-y-1 py-3' + (n.read_at ? ' text-ikincil' : '')}>
                        <p className="text-sm">
                            {kinds[n.kind]}{n.event_name && ` · ${n.event_name}`} · {formatDate(n.created_at)}
                            {!n.read_at && <strong className="ml-2">Yeni</strong>}
                        </p>
                        <h2 className="font-semibold">{n.title}</h2>
                        <p className="whitespace-pre-line">{n.body}</p>
                        <div className="flex flex-wrap items-center gap-4 text-sm">
                            {n.link && <Link className="underline" href={n.link}>Ayrıntılar</Link>}
                            {!n.read_at && (
                                <Form action={`/bildirimler/${n.id}/okundu`} method="post">
                                    {({ processing }) => <button className="border-0 bg-transparent px-1 text-vurgu-koyu underline hover:bg-transparent hover:text-murekkep" disabled={processing}>Okundu say</button>}
                                </Form>
                            )}
                        </div>
                    </li>
                ))}
            </ul>
        </Shell>
    );
}
