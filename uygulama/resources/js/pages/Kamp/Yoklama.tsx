import { Form, Link } from '@inertiajs/react';
import { EventErrors, Submit } from '../../components/Etkinlik';
import { Shell } from '../../components/Kimlik';

type QRPreview = {
    token: string;
    valid: boolean;
    can_check_in: boolean;
    already_recorded: boolean;
    existing_status: string;
    event_slug: string;
    event_name: string;
    training_title: string;
    session_opens_at: string | null;
    session_closes_at: string | null;
    message: string;
};

const statusLabels: Record<string, string> = {
    present: 'Katıldı',
    late: 'Geç katıldı',
    excused_absence: 'Mazeretli devamsızlık',
    unexcused_absence: 'Mazeretsiz devamsızlık',
};

export default function Yoklama({ preview }: { preview: QRPreview }) {
    return (
        <Shell title="QR Yoklama">
            <EventErrors />

            {preview.event_name && (
                <section className="rounded-lg border border-cizgi bg-kart p-4 text-sm space-y-1">
                    <p className="font-semibold">{preview.event_name}</p>
                    <p>Eğitim: <strong>{preview.training_title}</strong></p>
                </section>
            )}

            {preview.message && (
                <p
                    role={preview.already_recorded ? 'status' : 'alert'}
                    className={`rounded-lg p-4 text-sm ${preview.already_recorded ? 'bg-zemin-ikincil text-murekkep' : 'bg-hata-zemin text-hata'}`}
                >
                    {preview.message}
                    {preview.existing_status && ` (Durumunuz: ${statusLabels[preview.existing_status] ?? preview.existing_status})`}
                </p>
            )}

            {preview.can_check_in && (
                <Form action={`/yoklama/${preview.token}`} method="post" className="space-y-3">
                    {({ processing }) => (
                        <>
                            <p className="text-sm text-ikincil">
                                Yoklamanızı onaylamak için aşağıdaki düğmeye tıklayın.
                            </p>
                            <Submit processing={processing}>Yoklamaya katıl</Submit>
                        </>
                    )}
                </Form>
            )}

            {preview.event_slug && (
                <div className="flex flex-wrap gap-4 text-sm">
                    <Link className="underline" href={`/etkinlikler/${preview.event_slug}/kamp/devam`}>
                        Devam durumuma git
                    </Link>
                    <Link className="underline" href={`/etkinlikler/${preview.event_slug}/kamp`}>
                        Kamp takvimi
                    </Link>
                </div>
            )}
        </Shell>
    );
}
