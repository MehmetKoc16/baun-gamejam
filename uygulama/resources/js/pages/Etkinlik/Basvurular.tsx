import { Link } from '@inertiajs/react';
import { management, type ManagedEvent } from '../../components/Etkinlik';
import { buttonClass, inputClass, Shell } from '../../components/Kimlik';

type ApplicationRow = {
    rank: number;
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
    has_score: boolean;
    total_score: string;
    scorer_count: number;
    previously_rejected: boolean;
    priority_class: boolean;
    current_outcome: string;
    waitlist_position: number | null;
    github_status: string;
    github_repos: number | null;
};

type Props = {
    event: ManagedEvent;
    applications: ApplicationRow[] | null;
    categories: string[] | null;
    isOrganizer: boolean;
    categoryFilter: string;
    statusFilter: string;
    classFilter: number;
    decisionFilter: string;
    minScoreFilter: string;
    maxScoreFilter: string;
};

const statusLabels: Record<string, string> = {
    draft: 'Taslak',
    submitted: 'Gönderildi',
    withdrawn: 'Geri çekildi',
};

function outcomeLabel(outcome: string, waitlistPosition: number | null): string {
    switch (outcome) {
        case 'selected':
            return 'Asil';
        case 'waitlisted':
            return waitlistPosition ? `Yedek #${waitlistPosition}` : 'Yedek';
        case 'rejected':
            return 'Reddedildi';
        default:
            return 'Kararsız';
    }
}

export default function Basvurular({
    event,
    applications,
    categories,
    isOrganizer,
    categoryFilter,
    statusFilter,
    classFilter,
    decisionFilter,
    minScoreFilter,
    maxScoreFilter,
}: Props) {
    const base = `${management}/${event.id}`;
    const list = applications ?? [];

    return (
        <Shell title={`${event.name} — Başvurular`}>
            <div className="flex flex-wrap items-center gap-4">
                <Link className="underline" href={base}>Etkinlik paneli</Link>
                <Link className="underline" href={`${base}/form`}>Başvuru formu</Link>
                {isOrganizer && (
                    <>
                        <Link className="underline" href={`${base}/kriterler`}>Değerlendirme kriterleri</Link>
                        <Link className="underline" href={`${base}/secim`}>Seçim önerisi</Link>
                        <a
                            className="rounded bg-slate-900 px-3 py-1.5 text-sm font-medium text-white"
                            href={`${base}/basvurular/disa-aktar`}
                        >
                            CSV indir
                        </a>
                    </>
                )}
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
                <label className="block space-y-1">
                    <span>Sınıf</span>
                    <select className={inputClass} name="sinif" defaultValue={classFilter > 0 ? String(classFilter) : ''}>
                        <option value="">Tümü</option>
                        {[1, 2, 3, 4, 5, 6].map((y) => (
                            <option key={y} value={y}>{y}. sınıf</option>
                        ))}
                    </select>
                </label>
                <label className="block space-y-1">
                    <span>Karar</span>
                    <select className={inputClass} name="karar" defaultValue={decisionFilter}>
                        <option value="">Tümü</option>
                        <option value="selected">Asil</option>
                        <option value="waitlisted">Yedek</option>
                        <option value="rejected">Reddedildi</option>
                        <option value="kararsiz">Kararsız</option>
                    </select>
                </label>
                <label className="block w-28 space-y-1">
                    <span>En az puan</span>
                    <input className={inputClass} name="min_puan" defaultValue={minScoreFilter} placeholder="0" />
                </label>
                <label className="block w-28 space-y-1">
                    <span>En çok puan</span>
                    <input className={inputClass} name="max_puan" defaultValue={maxScoreFilter} placeholder="100" />
                </label>
                <button type="submit" className={buttonClass}>Filtrele</button>
            </form>

            {list.length === 0 ? (
                <p>Eşleşen başvuru bulunmuyor.</p>
            ) : (
                <ul className="divide-y divide-slate-200">
                    {list.map((row) => (
                        <li key={row.id} className="flex flex-wrap items-center justify-between gap-3 py-3">
                            <div className="space-y-1">
                                <p className="font-medium">
                                    {row.rank}. · #{row.id} · {row.full_name} ({row.student_number})
                                </p>
                                <p className="text-sm text-slate-600">
                                    {row.category} · {statusLabels[row.status] ?? row.status} · {row.faculty_name} / {row.department_name} · {row.class_year}. sınıf · GNO {row.grade_average}
                                </p>
                                <p className="text-sm text-slate-700">
                                    Puan: <strong>{row.has_score ? `${row.total_score} (${row.scorer_count} değerlendirici)` : 'Puanlanmadı'}</strong>
                                    {' · '}Karar: <strong>{outcomeLabel(row.current_outcome, row.waitlist_position)}</strong>
                                    {row.previously_rejected && ' · [Önceki ret önceliği]'}
                                    {row.priority_class && ' · [Öncelikli sınıf]'}
                                    {row.github_status === 'ok' && row.github_repos !== null && ` · GitHub: ${row.github_repos} depo`}
                                    {row.github_status === 'unavailable' && ' · GitHub: erişilemiyor'}
                                </p>
                            </div>
                            <Link className="underline" href={`${base}/basvurular/${row.id}`}>
                                İncele
                            </Link>
                        </li>
                    ))}
                </ul>
            )}
        </Shell>
    );
}
