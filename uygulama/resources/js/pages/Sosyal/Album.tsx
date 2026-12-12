import { Link } from '@inertiajs/react';
import { Shell } from '../../components/Kimlik';
import { type EventRef, type MediaPost, PostCard } from '../../components/Sosyal';
import type { Album as AlbumData } from './Albumler';

export default function Album({ page }: { page: { event: EventRef; album: AlbumData; posts: MediaPost[] } }) {
    const slug = page.event.slug;
    return (
        <Shell title={`${page.event.name} — ${page.album.title}`}>
            <Link className="text-sm underline" href={`/etkinlikler/${slug}/albumler`}>Tüm albümler</Link>
            {page.album.description && <p className="whitespace-pre-wrap">{page.album.description}</p>}
            {page.posts.length === 0 ? (
                <p className="text-sm text-slate-600">Bu albümde görebileceğiniz paylaşım yok.</p>
            ) : (
                <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
                    {page.posts.map((post) => <PostCard key={post.id} post={post} slug={slug} canInteract={false} timeZone="Europe/Istanbul" />)}
                </div>
            )}
        </Shell>
    );
}
