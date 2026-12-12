import { Link } from '@inertiajs/react';
import { Shell } from '../../components/Kimlik';
import { formatDate } from '../../components/Sosyal';

type Certificate = {
    id: number; number: string; kind: string; kind_label: string; title: string; event_name: string; event_year: number;
    achievement: string; issued_at: string; revoked_at: string | null;
};

export default function Listem({ certificates }: { certificates: Certificate[] }) {
    return (
        <Shell title="Sertifikalarım">
            {certificates.length === 0 && <p>Size düzenlenmiş bir belge bulunmuyor.</p>}
            <ul className="divide-y divide-slate-200">
                {certificates.map((c) => (
                    <li key={c.id} className="space-y-1 py-3">
                        <h2 className="font-semibold">{c.title}</h2>
                        <p className="text-sm">{c.kind_label} · {c.event_name} ({c.event_year}) · {formatDate(c.issued_at)}</p>
                        {c.achievement && <p className="text-sm">{c.achievement}</p>}
                        <p className="font-mono text-sm">{c.number}</p>
                        <div className="flex flex-wrap gap-4 text-sm">
                            {c.revoked_at ? (
                                <strong className="text-red-800">Bu belge {formatDate(c.revoked_at)} tarihinde iptal edildi ve geçersizdir.</strong>
                            ) : (
                                <a className="underline" href={`/sertifikalarim/${c.id}/pdf`}>PDF indir</a>
                            )}
                            <Link className="underline" href={`/sertifika-dogrula/${c.number}`}>Doğrulama sayfası</Link>
                        </div>
                    </li>
                ))}
            </ul>
        </Shell>
    );
}
