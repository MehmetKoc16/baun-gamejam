import { Form, Link } from '@inertiajs/react';
import type { ReactNode } from 'react';
import { management, type EventSummary } from '../../components/Etkinlik';
import { localDate, localDateToISO } from '../../components/Hakedis';
import { buttonClass, Errors, inputClass, Shell } from '../../components/Kimlik';

type History = { from_status: string | null; to_status: string; assignee_name: string | null; actor_name: string; occurred_at: string };
type Task = {
    id: number; title: string; description: string; assignee_id: number | null; assignee_name: string | null;
    due_at: string | null; status: string; is_overdue: boolean; created_at: string; completed_at: string | null; history: History[] | null;
};
type TaskPage = { event: EventSummary; time_zone: string; tasks: Task[]; organizers: { id: number; name: string }[]; statuses: string[]; read_only: boolean };

const statuses: Record<string, string> = { acik: 'Açık', devam: 'Devam ediyor', tamamlandi: 'Tamamlandı', iptal: 'İptal' };

function toLocalInput(value: string | null): string {
    if (!value) return '';
    const date = new Date(value);
    const offset = date.getTimezoneOffset() * 60000;
    return new Date(date.getTime() - offset).toISOString().slice(0, 16);
}

function TaskForm({ action, method = 'post', label, children }: { action: string; method?: 'post' | 'put'; label: string; children: ReactNode }) {
    return (
        <Form action={action} method={method} className="space-y-2" options={{ preserveScroll: true }}
            transform={(data) => ({ ...data, due_at: localDateToISO(data.due_at) })}>
            {({ processing, errors }) => (
                <>
                    <Errors errors={errors} />
                    <div className="flex flex-wrap items-end gap-3">
                        {children}
                        <button className={buttonClass} type="submit" disabled={processing}>{label}</button>
                    </div>
                </>
            )}
        </Form>
    );
}

function TaskFields({ page, task }: { page: TaskPage; task?: Task }) {
    return (
        <>
            <label className="space-y-1">Başlık<input className={inputClass} name="title" maxLength={150} defaultValue={task?.title} required /></label>
            <label className="space-y-1">Açıklama<input className={inputClass} name="description" maxLength={2000} defaultValue={task?.description} /></label>
            <label className="space-y-1">Sorumlu organizatör
                <select className={inputClass} name="assignee_id" defaultValue={task?.assignee_id ?? ''}>
                    <option value="">—</option>
                    {page.organizers.map((o) => <option key={o.id} value={o.id}>{o.name}</option>)}
                </select>
            </label>
            <label className="space-y-1">Son tarih<input className={inputClass} name="due_at" type="datetime-local" defaultValue={toLocalInput(task?.due_at ?? null)} /></label>
            <label className="space-y-1">Durum
                <select className={inputClass} name="status" defaultValue={task?.status ?? 'acik'}>
                    {page.statuses.map((s) => <option key={s} value={s}>{statuses[s] ?? s}</option>)}
                </select>
            </label>
        </>
    );
}

export default function Gorevler({ page }: { page: TaskPage }) {
    const base = `${management}/${page.event.id}`;
    const writable = !page.read_only;
    return (
        <Shell title={`${page.event.name} — Organizatör görevleri`}>
            <nav className="flex flex-wrap gap-4 text-sm"><Link className="underline" href={base}>Etkinlik paneli</Link></nav>
            {writable && (
                <section className="space-y-3">
                    <h2 className="text-lg font-semibold">Yeni görev</h2>
                    <TaskForm action={`${base}/gorevler`} label="Görevi ekle"><TaskFields page={page} /></TaskForm>
                </section>
            )}
            <div className="grid gap-4 md:grid-cols-4">
                {page.statuses.map((status) => (
                    <section key={status} className="space-y-2" aria-labelledby={`durum-${status}`}>
                        <h2 id={`durum-${status}`} className="font-semibold">{statuses[status] ?? status}</h2>
                        {page.tasks.filter((t) => t.status === status).map((task) => (
                            <details key={task.id} className="rounded-lg border border-cizgi bg-kart p-3 text-sm">
                                <summary className="cursor-pointer">
                                    {task.title}{task.assignee_name && <> · {task.assignee_name}</>}
                                    {task.due_at && <> · {localDate(task.due_at)}</>}
                                    {task.is_overdue && <strong className="ml-1 text-hata">(gecikti)</strong>}
                                </summary>
                                {task.description && <p className="pt-2">{task.description}</p>}
                                {writable && (
                                    <TaskForm action={`${base}/gorevler/${task.id}`} method="put" label="Kaydet"><TaskFields page={page} task={task} /></TaskForm>
                                )}
                                <ol className="space-y-1 pt-2 text-ikincil">
                                    {task.history?.map((h, i) => (
                                        <li key={i}>{localDate(h.occurred_at)} · {h.actor_name}: {h.from_status ? `${statuses[h.from_status]} → ` : ''}{statuses[h.to_status]}
                                            {h.assignee_name && <> · {h.assignee_name}</>}</li>
                                    ))}
                                </ol>
                            </details>
                        ))}
                    </section>
                ))}
            </div>
        </Shell>
    );
}
