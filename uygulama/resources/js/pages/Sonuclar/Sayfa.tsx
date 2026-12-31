import { Link } from '@inertiajs/react';
import { type Odul, OyunRafi } from '../../components/Afis';
import { BosDurum } from '../../components/Arayuz';
import { Shell } from '../../components/Kimlik';

type Props = {
    page: {
        event: { slug: string; name: string };
        awards: (Odul & { award_key: string })[];
        games: { slug: string; title: string }[];
        covers: Record<string, string>;
    };
};

export default function Sayfa({ page }: Props) {
    return (
        <Shell
            variant="kamusal"
            zone="kale"
            title="Sonuçlar"
            sekme={`Sonuçlar · ${page.event.name}`}
            description={page.awards.length ? 'Ödül kazanan yapımlar ve yayınlanan bütün oyunlar.' : 'Açıklanan ödül bulunmuyor.'}
            meta={<Link href={`/etkinlikler/${page.event.slug}`}>← {page.event.name}</Link>}
            tasan={page.games.length > 0}
        >
            {page.games.length ? (
                <OyunRafi slug={page.event.slug} oyunlar={page.games} oduller={page.awards} kapaklar={page.covers} />
            ) : (
                <BosDurum title="Yayınlanan oyun bulunmuyor." />
            )}
        </Shell>
    );
}
