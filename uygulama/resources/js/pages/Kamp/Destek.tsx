import { Form, Link, usePage } from '@inertiajs/react';
import { buttonClass, Errors, Shell } from '../../components/Kimlik';

type SupportItem = {
    id: number;
    team_id: number;
    team_name: string;
    opened_by_name: string;
    assigned_to: number | null;
    assigned_name: string;
    title: string;
    body: string;
    status: 'open' | 'assigned' | 'resolved' | 'closed';
    created_at: string;
    resolved_at: string | null;
};

type QueueData = {
    event: { id: number; slug: string; name: string; status: string };
    time_zone: string;
    current_user_id: number;
    is_organizer: boolean;
    requests: SupportItem[];
};

const statusLabels: Record<SupportItem['status'], string> = {
    open: 'Açık',
    assigned: 'Üstlenildi',
    resolved: 'Çözüldü',
    closed: 'Kapalı',
};

function formatDate(iso: string, timeZone: string): string {
    try {
        return new Intl.DateTimeFormat('tr-TR', { dateStyle: 'short', timeStyle: 'short', timeZone }).format(new Date(iso));
    } catch {
        return iso;
    }
}

export default function Destek({ queue }: { queue: QueueData }) {
    const { errors } = usePage<{ errors: Partial<Record<string, string | string[]>> }>().props;
    const base = `/etkinlikler/${queue.event.slug}/destek`;
    const readOnly = queue.event.status === 'archived';

    return (
        <Shell title="Eğitmen Destek Talepleri" sekme={`${queue.event.name} — Eğitmen Destek Talepleri`} meta={<Link href={`/etkinlikler/${queue.event.slug}`}>← {queue.event.name}</Link>}>
            <div className="flex flex-wrap items-center gap-4 text-sm">
                <Link className="underline" href={`/etkinlikler/${queue.event.slug}/kamp`}>Eğitim kampı</Link>
                {queue.is_organizer && (
                    <Link className="underline" href={`/yonetim/etkinlikler/${queue.event.id}/izleme`}>Jam izleme</Link>
                )}
            </div>

            <Errors errors={errors} />

            {queue.requests.length === 0 ? (
                <p className="text-sm text-ikincil">Henüz açılmış destek talebi bulunmuyor.</p>
            ) : (
                <ul className="space-y-3">
                    {queue.requests.map((req) => (
                        <li key={req.id} className="rounded-lg border border-cizgi bg-kart p-4 space-y-2">
                            <div className="flex flex-wrap items-center justify-between gap-2">
                                <div>
                                    <span className="font-semibold">{req.title}</span>
                                    <span className="ml-2 text-xs text-ikincil">({req.team_name})</span>
                                </div>
                                <span className="rounded bg-zemin-ikincil px-2 py-0.5 text-xs">{statusLabels[req.status]}</span>
                            </div>
                            <p className="whitespace-pre-wrap text-sm">{req.body}</p>
                            <p className="text-xs text-ikincil">
                                Açan: {req.opened_by_name} · {formatDate(req.created_at, queue.time_zone)}
                                {req.assigned_name ? ` · Üstlenen: ${req.assigned_name}` : ''}
                                {req.resolved_at ? ` · Çözüldü: ${formatDate(req.resolved_at, queue.time_zone)}` : ''}
                            </p>
                            {!readOnly && req.status !== 'resolved' && req.status !== 'closed' && (
                                <div className="flex flex-wrap gap-2 pt-1">
                                    {req.assigned_to !== queue.current_user_id && (
                                        <Form action={`${base}/${req.id}/ustlen`} method="post">
                                            {({ processing }) => (
                                                <button type="submit" className={buttonClass} disabled={processing}>Üstlen</button>
                                            )}
                                        </Form>
                                    )}
                                    <Form action={`${base}/${req.id}/coz`} method="post">
                                        {({ processing }) => (
                                            <button type="submit" className="rounded bg-basari px-3 py-1.5 text-sm font-medium text-white disabled:opacity-50" disabled={processing}>
                                                Çözüldü işaretle
                                            </button>
                                        )}
                                    </Form>
                                </div>
                            )}
                        </li>
                    ))}
                </ul>
            )}
        </Shell>
    );
}
