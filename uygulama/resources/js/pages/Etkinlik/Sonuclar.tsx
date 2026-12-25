import { Form, Link } from '@inertiajs/react';
import { Uyari } from '../../components/Arayuz';
import { buttonClass, Errors, Shell } from '../../components/Kimlik';

type Rank = { game_id: number; title: string; placement: number | null; final_score: string | null;
    median: string | null; assigned: number; approved: number };
type Award = { award_key: string; title: string; placement: number; game_title: string; result_score?: string };

export default function Sonuclar({ page, can_manage }: { can_manage: boolean; page: {
    event: { id: number; name: string; slug: string }; results_publish_at: string; calculated_at: string | null;
    published: boolean; finalizing: boolean; ranking: Rank[]; awards: Award[];
} }) {
    const base = `/yonetim/etkinlikler/${page.event.id}`;
    const time = (value: string) => new Intl.DateTimeFormat('tr-TR', { dateStyle: 'medium', timeStyle: 'short' }).format(new Date(value));

    return <Shell title={`Sonuç yönetimi · ${page.event.name}`}>
        <div className="flex flex-wrap gap-4">
            {page.published && <Link className="underline" href={`/etkinlikler/${page.event.slug}/sonuclar`}>Kamuya açık sonuçlar</Link>}
        </div>
        <p>Planlanan açıklama · {time(page.results_publish_at)}</p>
        {page.finalizing && <Uyari ton="uyari">Yayın saati geldi. Son oy ve puanlarla kesin hesap yapılınca (genelde bir dakika içinde) sonuçlar yayınlanır. Beklemek istemezseniz yeniden hesaplayın.</Uyari>}
        {can_manage && !page.published && <Form method="post" action={base + '/sonuclar'}>
            {({ errors, processing }) => <><Errors errors={errors} /><button className={buttonClass} disabled={processing}>Sonuçları hesapla</button></>}
        </Form>}
        {page.calculated_at ? <>
            <p>Son hesaplama · {time(page.calculated_at)}</p>
            <section className="space-y-2">
                <h2 className="font-semibold">Sıralama ve eksik değerlendirmeler</h2>
                <div className="tablo-kapsayici"><table className="w-full text-left text-sm">
                    <thead><tr><th>Sıra</th><th>Oyun</th><th>Puan</th><th>Medyan</th><th>Onay / Atama</th></tr></thead>
                    <tbody>{page.ranking.map((row) => <tr key={row.game_id} className="border-t border-cizgi">
                        <td className="py-2">{row.placement ?? 'Eksik'}</td><td>{row.title}</td><td>{row.final_score ?? '—'}</td>
                        <td>{row.median ?? '—'}</td><td>{row.approved} / {row.assigned}</td>
                    </tr>)}</tbody>
                </table></div>
            </section>
            <section className="space-y-2">
                <h2 className="font-semibold">Ödül önizlemesi</h2>
                {page.awards.length ? <ul className="divide-y divide-cizgi">
                    {page.awards.map((a) => <li className="py-2" key={`${a.award_key}:${a.placement}`}>{a.title} · {a.placement}. sıra · {a.game_title} · {a.result_score}</li>)}
                </ul> : <p>Hesaplanan ödül bulunmuyor.</p>}
            </section>
        </> : <p>Henüz sonuç hesaplanmadı.</p>}
    </Shell>;
}
