import { Link } from '@inertiajs/react';
import { management, type ManagedEvent } from '../../components/Etkinlik';
import { buttonClass, inputClass, Shell } from '../../components/Kimlik';

type ApplicationRow = {
    id: number;
    full_name: string;
    student_number: string;
    category: string;
    status: string;
    faculty_name: string;
    department_name: string;
    class_year: number;
    grade_average: string;
    submitted_at: string | null;
};

type Props = {
    event: ManagedEvent;
    applications: ApplicationRow[] | null;
    categories: string[] | null;
    next: number;
    categoryFilter: string;
    statusFilter: string;
};

const statusLabels: Record<string, string> = {
    draft: 'Taslak',
    submitted: 'Gönderildi',
    withdrawn: 'Geri çekildi',
};

export default function Basvurular({ event, applications, categories, next, categoryFilter, statusFilter }: Props) {
    const base = `${management}/${event.id}`;
    const list = applications ?? [];
    const nextParams = new URLSearchParams();
    if (categoryFilter) nextParams.set('kategori', categoryFilter);
    if (statusFilter) nextParams.set('durum', statusFilter);
    if (next > 0) nextParams.set('once', String(next));

    return (
        <Shell title={`${event.name} — Başvurular`}>
            <div className="flex flex-wrap items-center gap-4">
                <Link className="underline" href={base}>Etkinlik paneli</Link>
                <Link className="underline" href={`${base}/form`}>Başvuru formu</Link>
            </div>

            <form method="get" action={`${base}/basvurular`} className="flex flex-wrap items-end gap-3">
                <label className="block space-y-1">
                    <span>Kategori</span>
                    <select className={inputClass} name="kategori" defaultValue={categoryFilter}>
                        <option value="">Tümü</option>
                        {(categories ?? []).map((cat) => (
                            <option key={cat} value={cat}>{cat}</option>
                        ))}
                    </select>
                </label>
                <label className="block space-y-1">
                    <span>Durum</span>
                    <select className={inputClass} name="durum" defaultValue={statusFilter}>
                        <option value="">Tümü</option>
                        <option value="submitted">Gönderildi</option>
                        <option value="withdrawn">Geri çekildi</option>
                        <option value="draft">Taslak</option>
                    </select>
                </label>
                <button type="submit" className={buttonClass}>Filtrele</button>
            </form>

            {list.length === 0 ? (
                <p>Eşleşen başvuru bulunmuyor.</p>
            ) : (
                <ul className="divide-y divide-slate-200">
                    {list.map((row) => (
                        <li key={row.id} className="flex flex-wrap items-center justify-between gap-3 py-3">
                            <div>
                                <p className="font-medium">
                                    #{row.id} · {row.full_name} ({row.student_number})
                                </p>
                                <p className="text-sm text-slate-600">
                                    {row.category} · {statusLabels[row.status] ?? row.status} · {row.faculty_name} / {row.department_name} · {row.class_year}. sınıf · GNO {row.grade_average}
                                </p>
                            </div>
                            <Link className="underline" href={`${base}/basvurular/${row.id}`}>
                                İncele
                            </Link>
                        </li>
                    ))}
                </ul>
            )}

            {next > 0 && (
                <Link className="underline" href={`${base}/basvurular?${nextParams.toString()}`}>
                    Sonraki sayfa
                </Link>
            )}
        </Shell>
    );
}
