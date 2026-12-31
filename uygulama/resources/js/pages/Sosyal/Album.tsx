import { Link } from '@inertiajs/react';
import { BosDurum } from '../../components/Arayuz';
import { Shell } from '../../components/Kimlik';
import { type EventRef, type MediaPost, PostGrid } from '../../components/Sosyal';
import type { Album as AlbumData } from './Albumler';

export default function Album({ page }: { page: { event: EventRef; album: AlbumData; posts: MediaPost[] } }) {
    const slug = page.event.slug;
    return (
        <Shell
            variant="kamusal"
            zone="kamp"
            title={page.album.title}
            sekme={`${page.event.name} — ${page.album.title}`}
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
                <PostGrid posts={page.posts} slug={slug} canInteract={false} timeZone="Europe/Istanbul" />
            )}
        </Shell>
    );
}
