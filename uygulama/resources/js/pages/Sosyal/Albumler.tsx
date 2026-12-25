import { Link } from '@inertiajs/react';
import { BosDurum, DurumRozeti } from '../../components/Arayuz';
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
            zoneLabel="Kamp · Albümler"
            title={`${page.event.name} — Albümler`}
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
                <ul className="grid gap-6 sm:grid-cols-2 lg:grid-cols-3">
                    {page.albums.map((album) => (
                        <li key={album.id} className="min-w-0">
                            <Link
                                href={`/etkinlikler/${slug}/albumler/${album.id}`}
                                className="group flex h-full flex-col overflow-hidden rounded-2xl border border-[rgba(var(--murekkep-rgb),0.16)] bg-gece-kart text-gece-murekkep no-underline transition hover:-translate-y-0.5 hover:border-altin/60 hover:text-gece-murekkep"
                            >
                                <div className="relative aspect-[4/3] w-full overflow-hidden bg-gece-yuzey">
                                    {album.cover_url ? (
                                        <img
                                            src={album.cover_url}
                                            alt=""
                                            loading="lazy"
                                            className="h-full w-full object-cover transition duration-300 group-hover:scale-[1.03]"
                                        />
                                    ) : (
                                        <div className="flex h-full w-full items-center justify-center gece-sahne bg-gradient-to-br from-[#113946] via-[#0e1f2e] to-[#080d17]">
                                            <svg width="36" height="36" viewBox="0 0 24 24" fill="none" aria-hidden="true" className="text-[rgba(var(--murekkep-rgb),0.35)]">
                                                <rect x="3" y="5" width="18" height="14" rx="2" stroke="currentColor" strokeWidth="1.6" />
                                                <circle cx="9" cy="10" r="1.5" fill="currentColor" />
                                                <path d="M5 17l4.5-4.5 3.5 3.5 2.5-2.5L19 17" stroke="currentColor" strokeWidth="1.6" strokeLinejoin="round" />
                                            </svg>
                                        </div>
                                    )}
                                    <div className="absolute right-3 top-3">
                                        <DurumRozeti ton="altin" className="font-mono">
                                            {album.item_count} paylaşım
                                        </DurumRozeti>
                                    </div>
                                </div>

                                <div className="flex flex-1 flex-col justify-between gap-3 p-5">
                                    <div className="space-y-1">
                                        <h2 className="font-baslik text-xl font-bold text-gece-murekkep group-hover:text-gece-murekkep">
                                            {album.title}
                                        </h2>
                                        {album.description && (
                                            <p className="line-clamp-2 text-sm text-[rgba(var(--murekkep-rgb),0.74)]">{album.description}</p>
                                        )}
                                    </div>
                                    <div className="flex items-center justify-between border-t border-[rgba(var(--murekkep-rgb),0.12)] pt-3 text-xs text-[rgba(var(--murekkep-rgb),0.74)]">
                                        <span>{visibilities[album.visibility]}</span>
                                        <span className="font-semibold text-altin group-hover:text-vurgu">Albümü aç →</span>
                                    </div>
                                </div>
                            </Link>
                        </li>
                    ))}
                </ul>
            )}
        </Shell>
    );
}
