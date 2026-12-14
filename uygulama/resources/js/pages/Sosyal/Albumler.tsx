import { Link } from '@inertiajs/react';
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
        <Shell title={`${page.event.name} — Albümler`}>
            <Link className="text-sm underline" href={`/etkinlikler/${slug}/duvar`}>Paylaşım duvarı</Link>
            {page.albums.length === 0 ? (
                <p className="text-sm text-ikincil">Henüz albüm yok.</p>
            ) : (
                <ul className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
                    {page.albums.map((album) => (
                        <li key={album.id} className="space-y-2 rounded-lg border border-cizgi bg-kart p-3">
                            <Link href={`/etkinlikler/${slug}/albumler/${album.id}`} className="block space-y-2">
                                {album.cover_url ? (
                                    <img src={album.cover_url} alt="" loading="lazy" className="aspect-[4/3] w-full rounded bg-zemin-ikincil object-cover" />
                                ) : (
                                    <div className="aspect-[4/3] w-full rounded bg-zemin-ikincil" />
                                )}
                                <span className="block font-semibold underline">{album.title}</span>
                            </Link>
                            <p className="text-xs text-ikincil">{album.item_count} paylaşım · {visibilities[album.visibility]}</p>
                        </li>
                    ))}
                </ul>
            )}
        </Shell>
    );
}
