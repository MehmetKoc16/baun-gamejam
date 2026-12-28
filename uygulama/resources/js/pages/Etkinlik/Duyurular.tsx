import { Form } from '@inertiajs/react';
import { EventErrors, management, Submit } from '../../components/Etkinlik';
import { inputClass, Shell } from '../../components/Kimlik';
import { formatDate } from '../../components/Sosyal';
import { TarihSaatAlani } from '../../components/TarihSaatAlani';

type Announcement = {
    id: number; title: string; body: string; target_roles: string[]; send_email: boolean; publish_at: string;
    published_at: string | null; recipient_count: number | null; read_count: number; mail_sent: number; author_name: string;
};
type Page = { event: { id: number; name: string; status: string }; time_zone: string; roles: string[]; announcements: Announcement[] };

const roleLabels: Record<string, string> = {
    organizer: 'Organizatör', instructor: 'Eğitmen', assistant_instructor: 'Yardımcı eğitmen', judge: 'Jüri', participant: 'Katılımcı',
};

export default function Duyurular({ page }: { page: Page }) {
    const base = `${management}/${page.event.id}`;
    const canPost = page.event.status === 'published';
    return (
        <Shell title={`Duyurular · ${page.event.name}`}>
            <EventErrors />
            {canPost ? (
                <Form action={base + '/duyurular'} method="post" className="max-w-3xl space-y-3" resetOnSuccess>
                    {({ processing }) => (
                        <>
                            <label className="block space-y-1"><span>Başlık</span>
                                <input className={inputClass} name="title" maxLength={150} required />
                            </label>
                            <label className="block space-y-1"><span>Metin</span>
                                <textarea className={inputClass} name="body" rows={5} maxLength={5000} required />
                            </label>
                            <fieldset className="flex flex-wrap gap-4">
                                <legend className="mb-1">Hedef roller</legend>
                                {page.roles.map((role) => (
                                    <label key={role} className="flex items-center gap-2">
                                        <input type="checkbox" name="roles[]" value={role} defaultChecked={role === 'participant'} />
                                        {roleLabels[role] ?? role}
                                    </label>
                                ))}
                            </fieldset>
                            <label className="flex items-center gap-2">
                                <input type="checkbox" name="send_email" value="1" /> E-posta olarak da gönder
                            </label>
                            <TarihSaatAlani
                                name="publish_at"
                                label="Planlı yayın zamanı"
                                timeZone={page.time_zone}
                                hint="Boş bırakırsanız duyuru hemen yayınlanır."
                                className="sm:w-96"
                            />
                            <Submit processing={processing}>Duyuruyu kaydet</Submit>
                        </>
                    )}
                </Form>
            ) : <p>Duyuru yalnız yayındaki etkinlikte yapılabilir.</p>}
            <section className="space-y-2 border-t border-cizgi pt-5">
                <h2 className="text-lg font-semibold">Duyuru geçmişi</h2>
                {page.announcements.length === 0 && <p>Henüz duyuru yok.</p>}
                <ul className="divide-y divide-cizgi">
                    {page.announcements.map((a) => (
                        <li key={a.id} className="space-y-1 py-3">
                            <h3 className="font-semibold">{a.title}</h3>
                            <p className="whitespace-pre-line">{a.body}</p>
                            <p className="text-sm">
                                {a.target_roles.map((r) => roleLabels[r] ?? r).join(', ')} · {a.author_name} ·{' '}
                                {a.published_at
                                    ? `yayınlandı ${formatDate(a.published_at, page.time_zone)} · ${a.recipient_count ?? 0} alıcı · ${a.read_count} okundu`
                                    : `planlandı ${formatDate(a.publish_at, page.time_zone)}`}
                                {a.send_email && ` · ${a.mail_sent} e-posta gönderildi`}
                            </p>
                        </li>
                    ))}
                </ul>
            </section>
        </Shell>
    );
}
