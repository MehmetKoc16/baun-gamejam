import { Link } from '@inertiajs/react';
import type { ReactNode } from 'react';
import type { BolgeTuru } from './Arayuz';

const bolgeSirasi: BolgeTuru[] = ['kamp', 'volkan', 'liman', 'kale'];

// Büyük resimli bağlantı. Kapağı olmayan kayıt adanın bir bölgesini gösterir.
export function Afis({ href, resim, sira = 0, ust, baslik, alt, buyuk = false, seviye: Baslik = 'h3' }: {
    href: string;
    resim?: string;
    sira?: number;
    ust?: ReactNode;
    baslik: string;
    alt?: ReactNode;
    buyuk?: boolean;
    seviye?: 'h2' | 'h3';
}) {
    return (
        <Link href={href} className="afis" data-bolge={bolgeSirasi[sira % bolgeSirasi.length]}>
            {resim && <img src={resim} alt="" />}
            {ust && <span className="afis-ust">{ust}</span>}
            <Baslik className={`wrap-anywhere font-bold ${buyuk ? 'text-3xl sm:text-[2.5rem]' : 'text-2xl'}`}>{baslik}</Baslik>
            {alt && <span className="mt-1 text-sm">{alt}</span>}
        </Link>
    );
}

export type Odul = { title: string; placement: number; game_slug: string; game_title: string };
export type RafOyunu = { slug: string; title: string; takim?: string };

const siraAdlari = ['', 'birincisi', 'ikincisi', 'üçüncüsü'];

// Oyunları kapaklarıyla raf olarak dizer: en iyi derece en büyük afiştir, ödülsüz oyunlar arkadan gelir.
export function OyunRafi({ slug, oyunlar, oduller, kapaklar }: { slug: string; oyunlar: RafOyunu[]; oduller: Odul[]; kapaklar: Record<string, string> }) {
    const coklu = new Set(oduller.filter((o) => o.placement > 1).map((o) => o.title));
    const odulAdi = (o: Odul) => (!coklu.has(o.title) ? o.title : siraAdlari[o.placement] ? `${o.title} ${siraAdlari[o.placement]}` : `${o.title}, ${o.placement}. sıra`);
    const derece = (oyun: RafOyunu) => {
        const kazandiklari = oduller.filter((o) => o.game_slug === oyun.slug);
        // Tek kişilik ödülün birincisi, çok dereceli ödülün birincisinin önüne geçmez.
        return Math.min(99, ...kazandiklari.map((o) => (coklu.has(o.title) ? o.placement : o.placement + 0.5)));
    };
    const sirali = [...oyunlar].sort((a, b) => derece(a) - derece(b));
    const afis = (oyun: RafOyunu, i: number, buyuk: boolean) => (
        <li key={oyun.slug} className="min-w-0">
            <Afis
                href={`/etkinlikler/${slug}/oyunlar/${oyun.slug}`}
                resim={kapaklar[oyun.slug]}
                sira={i}
                buyuk={buyuk}
                ust={oduller.filter((o) => o.game_slug === oyun.slug).map(odulAdi).join(', ')}
                baslik={oyun.title}
                alt={oyun.takim}
            />
        </li>
    );
    return (
        <div className="space-y-5">
            <ul className="raf" data-sayi={Math.min(3, sirali.length)}>
                {sirali.slice(0, 3).map((oyun, i) => afis(oyun, i, i === 0))}
            </ul>
            {sirali.length > 3 && <ul className="grid gap-5 sm:grid-cols-2 lg:grid-cols-3">{sirali.slice(3).map((oyun, i) => afis(oyun, i + 3, false))}</ul>}
        </div>
    );
}
