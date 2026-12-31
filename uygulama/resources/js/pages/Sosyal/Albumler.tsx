import { Link } from '@inertiajs/react';
import { Afis } from '../../components/Afis';
import { BosDurum } from '../../components/Arayuz';
import { Shell } from '../../components/Kimlik';
import { type EventRef, visibilities } from '../../components/Sosyal';

export type Album = {
    id: number;
    title: string;
    description: string;
    visibility: 'public' | 'event';
    item_count: number;
    cover_url: string;
    created_at: string;
    post_ids: number[];
};

export default function Albumler({ page }: { page: { event: EventRef; albums: Album[] } }) {
    const slug = page.event.slug;
    return (
        <Shell
            variant="kamusal"
            zone="kamp"
            tasan={page.albums.length > 0}
            title="Albümler"
            sekme={`${page.event.name} — Albümler`}
            description="Etkinlikten derlenen fotoğraf ve paylaşım albümleri."
            meta={
                <Link className="text-altin underline hover:text-gece-murekkep" href={`/etkinlikler/${slug}/duvar`}>
                    ← Paylaşım duvarı
                </Link>
            }
        >
            {page.albums.length === 0 ? (
                <BosDurum title="Henüz albüm yok." description="Etkinlik albümleri oluşturulduğunda burada görünecektir." />
            ) : (
                <ul className="raf" data-sayi={Math.min(3, page.albums.length)}>
                    {page.albums.map((album, i) => (
                        <li key={album.id} className="min-w-0">
                            <Afis
                                href={`/etkinlikler/${slug}/albumler/${album.id}`}
                                resim={album.cover_url || undefined}
                                sira={i}
                                buyuk={i === 0}
                                seviye="h2"
                                ust={`${album.item_count} paylaşım`}
                                baslik={album.title}
                                alt={<span className="line-clamp-2">{album.description || visibilities[album.visibility]}</span>}
                            />
                        </li>
                    ))}
                </ul>
            )}
        </Shell>
    );
}
