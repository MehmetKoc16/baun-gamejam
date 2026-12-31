import { Head, Link } from '@inertiajs/react';
import { useEffect, useState } from 'react';
import { dugmeSiniflari } from './Arayuz';
import type { EventRef, MediaPost } from './Sosyal';

const gecis = 8000;

// Salondaki perde için: tek büyük kare ve sıradakiler. Yalnız herkese açık fotoğraflar yansıtılır;
// ekranı açan üye olsa da etkinliğe özel paylaşımlar perdeye çıkmaz.
export function BuyukEkran({ event, posts, geri }: { event: EventRef; posts: MediaPost[]; geri: string }) {
    const kareler = posts.filter((post) => post.kind === 'image' && post.visibility === 'public');
    const enYeni = kareler[0]?.id;
    const [sira, setSira] = useState(0);
    const [duraklat, setDuraklat] = useState(false);

    // Yeni onaylanan fotoğraf sırasını beklemeden öne gelir.
    useEffect(() => setSira(0), [enYeni]);
    useEffect(() => {
        if (duraklat || kareler.length < 2) return;
        const timer = window.setInterval(() => setSira((n) => n + 1), gecis);
        return () => window.clearInterval(timer);
    }, [duraklat, kareler.length, enYeni]);

    const kare = kareler[sira % Math.max(kareler.length, 1)];
    const siradakiler = [1, 2, 3].slice(0, kareler.length - 1).map((n) => kareler[(sira + n) % kareler.length]);
    const dugme = dugmeSiniflari('ikincil', 'sm', '', true);

    return (
        <div className="site kamusal flex min-h-screen flex-col gap-5 bg-zemin p-5 text-murekkep lg:h-screen lg:p-8">
            <Head title={`${event.name} — Büyük ekran`} />
            <header className="flex flex-wrap items-center justify-between gap-4">
                <h1 className="font-baslik text-[clamp(1.5rem,2.6vw,3rem)] font-extrabold leading-tight wrap-anywhere">{event.name}</h1>
                <div className="flex flex-wrap gap-2">
                    {kareler.length > 1 && (
                        <button type="button" className={dugme} aria-pressed={duraklat} onClick={() => setDuraklat(!duraklat)}>
                            {duraklat ? 'Devam et' : 'Duraklat'}
                        </button>
                    )}
                    <button
                        type="button"
                        className={dugme}
                        onClick={() => void (document.fullscreenElement ? document.exitFullscreen() : document.documentElement.requestFullscreen?.())}
                    >
                        Tam ekran
                    </button>
                    <Link className={dugme} href={geri}>Duvara dön</Link>
                </div>
            </header>
            {kare ? (
                <main id="icerik" className={`grid min-h-0 flex-1 gap-5 ${siradakiler.length ? 'lg:grid-cols-[1fr_minmax(14rem,22vw)]' : ''}`}>
                    <figure className="flex min-h-0 flex-col gap-4">
                        <div className="relative min-h-[50vh] flex-1 overflow-hidden rounded-2xl bg-black lg:min-h-0">
                            <img key={kare.id} src={kare.image_url} alt={kare.caption || 'Etkinlik fotoğrafı'} className="absolute inset-0 h-full w-full object-contain" />
                        </div>
                        <figcaption className="flex flex-wrap items-baseline justify-between gap-x-8 gap-y-1">
                            <p className="line-clamp-2 max-w-5xl text-[clamp(1.25rem,2vw,2.25rem)] font-semibold leading-snug wrap-anywhere">{kare.caption}</p>
                            <p className="text-[clamp(1rem,1.3vw,1.5rem)] text-altin">{[kare.author_name, kare.team_name].filter(Boolean).join(' · ')}</p>
                        </figcaption>
                    </figure>
                    {siradakiler.length > 0 && (
                        <ul aria-label="Sıradaki fotoğraflar" className="grid min-h-0 grid-cols-3 gap-4 lg:grid-cols-1 lg:grid-rows-3">
                            {siradakiler.map((post) => (
                                <li key={post.id} className="min-h-0 overflow-hidden rounded-xl">
                                    <img src={post.thumb_url} alt={post.caption || 'Etkinlik fotoğrafı'} className="h-full w-full object-cover" />
                                </li>
                            ))}
                        </ul>
                    )}
                </main>
            ) : (
                <main id="icerik" className="grid flex-1 place-items-center text-center">
                    <p className="text-[clamp(1.5rem,3vw,3rem)] font-semibold">Henüz herkese açık fotoğraf yok.</p>
                </main>
            )}
        </div>
    );
}
