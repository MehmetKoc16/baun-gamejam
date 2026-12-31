import { usePage } from '@inertiajs/react';
import { buttonClass, Errors, inputClass } from './Kimlik';
import { TarihSaatAlani } from './TarihSaatAlani';

export const management = '/yonetim/etkinlikler';
export const statuses = { draft: 'Taslak', published: 'Yayında', archived: 'Arşivlendi' };
export const kategoriAdlari: Record<string, string> = { programci: 'Programcı', tasarimci: 'Tasarımcı', ses: 'Ses' };
// Kategoriler etkinlik ayarından gelir; listede olmayan ad yazıldığı gibi görünür.
export const kategoriAdi = (anahtar: string) => kategoriAdlari[anahtar] ?? anahtar;

export const dates = {
    application_opens_at: 'Başvuru açılışı',
    application_closes_at: 'Başvuru kapanışı',
    training_starts_at: 'Eğitim başlangıcı',
    training_ends_at: 'Eğitim bitişi',
    jam_starts_at: 'Game Jam başlangıcı',
    submission_closes_at: 'Oyun teslim kapanışı',
    results_publish_at: 'Sonuçların açıklanması',
} as const;

export type StageDates = Record<keyof typeof dates, string>;
export type PublicSummary = { slug: string; name: string; event_year: number };
export type EventSummary = PublicSummary & { id: number; status: keyof typeof statuses };
export type PublicEvent = PublicSummary & StageDates & { description: string; location: string; contact_details: string; rules: string };
export type ManagedEvent = PublicEvent & EventSummary & {
    visibility: 'private' | 'public';
    copied_from_event_id: number | null;
};

export function EventErrors() {
    const { errors } = usePage<{ errors?: Record<string, string | string[]> }>().props;
    return <Errors errors={errors ?? {}} />;
}

export function Submit({ processing, children }: { processing: boolean; children: string }) {
    return <button type="submit" className={buttonClass} disabled={processing}>{children}</button>;
}

export function IdentityFields({ event }: { event?: ManagedEvent }) {
    return (
        <div className="grid gap-3 sm:grid-cols-2">
            <label className="block space-y-1">
                <span>Adres adı</span>
                <input className={inputClass} name="slug" defaultValue={event?.slug} pattern="[a-z0-9]+(-[a-z0-9]+)*" maxLength={100} placeholder="game-jam-2027" required />
            </label>
            <label className="block space-y-1">
                <span>Etkinlik yılı</span>
                <input className={inputClass} name="event_year" type="number" min="1900" max="9999" defaultValue={event?.event_year} required />
            </label>
        </div>
    );
}

export function DateFields({ event, timeZone }: { event?: ManagedEvent; timeZone?: string }) {
    return (
        <fieldset className="space-y-3 border-0 p-0">
            <legend className="font-medium">Aşama tarihleri</legend>
            <div className="grid gap-3 sm:grid-cols-2">
                {Object.entries(dates).map(([key, label]) => (
                    <TarihSaatAlani
                        key={key}
                        name={key}
                        label={label}
                        timeZone={timeZone}
                        defaultValue={event?.[key as keyof StageDates]}
                        required
                    />
                ))}
            </div>
        </fieldset>
    );
}

export function EventFields({ event, timeZone }: { event?: ManagedEvent; timeZone?: string }) {
    return (
        <>
            <IdentityFields event={event} />
            <label className="block space-y-1">
                <span>Etkinlik adı</span>
                <input className={inputClass} name="name" maxLength={150} defaultValue={event?.name} required />
            </label>
            <label className="block space-y-1">
                <span>Görünürlük</span>
                <select className={inputClass} name="visibility" defaultValue={event?.visibility ?? 'private'}>
                    <option value="private">Özel</option>
                    <option value="public">Herkese açık</option>
                </select>
            </label>
            <label className="block space-y-1">
                <span>Açıklama</span>
                <textarea className={inputClass} name="description" maxLength={10000} defaultValue={event?.description} />
            </label>
            <label className="block space-y-1">
                <span>Konum</span>
                <input className={inputClass} name="location" maxLength={250} defaultValue={event?.location} />
            </label>
            <label className="block space-y-1">
                <span>İletişim bilgisi (etkinlik sayfasında herkese görünür)</span>
                <textarea className={inputClass} name="contact_details" maxLength={1000} defaultValue={event?.contact_details} />
            </label>
            <label className="block space-y-1">
                <span>Kurallar</span>
                <textarea className={inputClass} name="rules" maxLength={10000} defaultValue={event?.rules} />
            </label>
            <DateFields event={event} timeZone={timeZone} />
        </>
    );
}
