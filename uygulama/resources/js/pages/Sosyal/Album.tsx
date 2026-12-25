import { Link } from '@inertiajs/react';
import { BosDurum } from '../../components/Arayuz';
import { Shell } from '../../components/Kimlik';
import { type EventRef, type MediaPost, PostCard } from '../../components/Sosyal';
import type { Album as AlbumData } from './Albumler';

export default function Album({ page }: { page: { event: EventRef; album: AlbumData; posts: MediaPost[] } }) {
    const slug = page.event.slug;
    return (
        <Shell
            variant="kamusal"
            zone="kamp"
            zoneLabel="Kamp · Albüm"
            title={`${page.event.name} — ${page.album.title}`}
            description={page.album.description ? <span className="whitespace-pre-wrap">{page.album.description}</span> : undefined}
            meta={
                <Link className="text-altin underline hover:text-gece-murekkep" href={`/etkinlikler/${slug}/albumler`}>
                    ← Tüm albümler
                </Link>
            }
        >
            {page.posts.length === 0 ? (
                <BosDurum title="Bu albümde görebileceğiniz paylaşım yok." />
            ) : (
                <div className="grid gap-5 sm:grid-cols-2 lg:grid-cols-3">
                    {page.posts.map((post) => (
                        <PostCard key={post.id} post={post} slug={slug} canInteract={false} timeZone="Europe/Istanbul" />
                    ))}
                </div>
            )}
        </Shell>
    );
}
