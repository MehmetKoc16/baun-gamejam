import { Form, Link } from '@inertiajs/react';
import { useState } from 'react';
import { management, type EventSummary } from '../../components/Etkinlik';
import { instructorRoles, localDate, localDateToISO, type TrainingOption } from '../../components/Hakedis';
import { buttonClass, Errors, inputClass, Shell } from '../../components/Kimlik';

type Rate = {
    id: number;
    email: string;
    role: string;
    training_title: string | null;
    hourly_amount: string;
    currency: string;
    valid_from: string;
    valid_until: string | null;
};

type RatePage = {
    event: EventSummary;
    rates: Rate[] | null;
    people: { user_id: number; public_name: string; email: string; role: string }[] | null;
    trainings: TrainingOption[] | null;
};

export default function Tarifeler({ page }: { page: RatePage }) {
    const { event } = page;
    const base = `${management}/${event.id}`;
    const people = page.people ?? [];
    const [member, setMember] = useState('');
    const [userID, role] = member.split(':');

    return (
        <Shell title={`${event.name} — Ücret tarifeleri`}>
            <nav className="flex flex-wrap gap-4 text-sm">
                <Link className="underline" href={base}>Etkinlik paneli</Link>
                <Link className="underline" href={`${base}/hakedisler`}>Hakedişler</Link>
            </nav>
            <section className="space-y-3">
                <h2 className="text-lg font-semibold">Tarife ekle</h2>
                <Form
                    action={`${base}/tarifeler`}
                    method="post"
                    className="space-y-3 rounded-lg border border-cizgi bg-kart p-4"
                    transform={(data) => ({
                        ...data,
                        valid_from: localDateToISO(data.valid_from),
                        valid_until: localDateToISO(data.valid_until),
                    })}
                    resetOnSuccess
                    onSuccess={() => setMember('')}
                >
                    {({ errors, processing }) => (
                        <>
                            <Errors errors={errors} />
                            <input name="user_id" type="hidden" value={userID || '0'} />
                            <input name="role" type="hidden" value={role ?? ''} />
                            <div className="grid gap-3 sm:grid-cols-2">
                                <label className="space-y-1">Kişi ve rol
                                    <select className={inputClass} required value={member} onChange={(e) => setMember(e.target.value)}>
                                        <option value="">Seçin</option>
                                        {people.map((person) => (
                                            <option key={`${person.user_id}:${person.role}`} value={`${person.user_id}:${person.role}`}>
                                                {person.public_name} · {person.email} · {instructorRoles[person.role]}
                                            </option>
                                        ))}
                                    </select>
                                </label>
                                <label className="space-y-1">Eğitim
                                    <select name="training_id" className={inputClass}>
                                        <option value="0">Genel tarife</option>
                                        {(page.trainings ?? []).map((training) => <option key={training.id} value={training.id}>{training.title}</option>)}
                                    </select>
                                </label>
                                <label className="space-y-1">Saatlik ücret
                                    <input name="hourly_amount" className={inputClass} inputMode="decimal" required maxLength={13} />
                                </label>
                                <label className="space-y-1">Para birimi
                                    <input name="currency" className={inputClass} defaultValue="TRY" maxLength={3} />
                                </label>
                                <label className="space-y-1">Geçerlilik başlangıcı
                                    <input name="valid_from" className={inputClass} type="datetime-local" required />
                                </label>
                                <label className="space-y-1">Geçerlilik bitişi (isteğe bağlı)
                                    <input name="valid_until" className={inputClass} type="datetime-local" />
                                </label>
                            </div>
                            <button type="submit" className={buttonClass} disabled={processing || !people.length}>Tarife ekle</button>
                        </>
                    )}
                </Form>
            </section>
            <section className="space-y-3">
                <h2 className="text-lg font-semibold">Tarife geçmişi</h2>
                {!(page.rates ?? []).length && <p className="text-sm text-ikincil">Henüz tarife eklenmedi.</p>}
                <ul className="space-y-2">
                    {(page.rates ?? []).map((rate) => (
                        <li key={rate.id} className="space-y-1 rounded-lg border border-cizgi bg-kart p-3 text-sm">
                            <p className="font-semibold">{rate.email} · {instructorRoles[rate.role]} · {rate.training_title ?? 'Genel tarife'}</p>
                            <p>Saatlik {rate.hourly_amount} {rate.currency} · {localDate(rate.valid_from)} — {rate.valid_until ? localDate(rate.valid_until) : 'Süresiz'}</p>
                        </li>
                    ))}
                </ul>
            </section>
        </Shell>
    );
}
