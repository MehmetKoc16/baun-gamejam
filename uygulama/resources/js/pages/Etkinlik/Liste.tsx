import { Link } from '@inertiajs/react';
import { Afis } from '../../components/Afis';
import { BosDurum, dugmeSiniflari } from '../../components/Arayuz';
import type { PublicSummary, StageDates } from '../../components/Etkinlik';
import { kisaSureMetni, useSunucuSaati } from '../../components/GeriSayim';
import { Shell } from '../../components/Kimlik';
import { asamayaKalan, siradakiAsama } from '../../components/Rota';

type PublicListItem = PublicSummary & StageDates & { location: string; server_now: string };

function basvuruAcik(event: PublicListItem, an: number): boolean {
    return Date.parse(event.application_opens_at) <= an && an < Date.parse(event.application_closes_at);
}

function durum(event: PublicListItem, an: number): string {
    const siradaki = siradakiAsama(event, an);
    if (!siradaki) return 'Sonuçlar açıklandı';
    const kalan = `${asamayaKalan[siradaki.key]} ${kisaSureMetni(siradaki.at - an)}`;
    return basvuruAcik(event, an) ? `Başvurular açık, ${kalan}` : kalan.charAt(0).toLocaleUpperCase('tr') + kalan.slice(1);
}

export default function Liste({ events }: { events: PublicListItem[] | null }) {
    const liste = events ?? [];
    const an = useSunucuSaati(liste[0]?.server_now ?? '1970-01-01T00:00:00Z');
    // Başvurusu açık etkinlik ziyaretçinin asıl aradığıdır; en büyük afiş odur.
    const sirali = [...liste].sort((a, b) => Number(basvuruAcik(b, an)) - Number(basvuruAcik(a, an)));

    return (
        <Shell
            variant="kamusal"
            zone="liman"
            title="Etkinlikler"
            description="Yayındaki oyun geliştirme kampları ve Game Jam'ler."
            tasan={sirali.length > 0}
        >
            {sirali.length ? (
                <ul className="raf" data-sayi={Math.min(3, sirali.length)}>
                    {sirali.map((event, i) => (
                        <li key={event.slug} className="min-w-0">
                            <Afis
                                href={`/etkinlikler/${event.slug}`}
                                sira={i}
                                buyuk={i === 0}
                                seviye="h2"
                                ust={durum(event, an)}
                                baslik={event.name}
                                alt={event.location || event.event_year}
                            />
                        </li>
                    ))}
                </ul>
            ) : (
                <BosDurum
                    title="Yayında etkinlik bulunmuyor."
                    description="Yeni etkinlikler yayınlandığında burada listelenecektir. Önceki dönemleri arşivden inceleyebilirsiniz."
                    action={<Link href="/arsiv" className={dugmeSiniflari('ikincil', 'md', '', true)}>Etkinlik arşivine git →</Link>}
                />
            )}
        </Shell>
    );
}
