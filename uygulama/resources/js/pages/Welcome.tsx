import { Link } from '@inertiajs/react';
import { buttonClass, Shell } from '../components/Kimlik';

export default function Welcome() {
    return (
        <Shell title="Game Jam">
            <p>Oyun Geliştirme Kampı ve Game Jam Yönetim Platformu</p>
            <Link href="/oturumlar" className={buttonClass}>Hesabıma git</Link>
        </Shell>
    );
}
