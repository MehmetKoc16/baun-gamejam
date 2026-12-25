import { Link } from '@inertiajs/react';
import { BosDurum, DurumRozeti, dugmeSiniflari } from '../../components/Arayuz';
import { type PublicSummary } from '../../components/Etkinlik';
import { Shell } from '../../components/Kimlik';

function eventInitials(name: string): string {
    const parts = name
        .trim()
        .split(/\s+/)
        .filter((part) => /[A-Za-zÇĞİÖŞÜçğıöşü0-9]/.test(part));
    if (!parts.length) return 'GJ';
    return parts
        .slice(0, 2)
        .map((part) => part[0]?.toUpperCase() ?? '')
        .join('');
}

const posterPalettes = [
    { bg: 'from-[#113946] via-[#0c2334] to-[#080d17]', glow: 'rgba(255, 107, 53, 0.28)', line: 'rgba(244, 201, 93, 0.22)' },
    { bg: 'from-[#1d362c] via-[#112420] to-[#080d17]', glow: 'rgba(244, 201, 93, 0.24)', line: 'rgba(240, 236, 227, 0.16)' },
    { bg: 'from-[#172b3d] via-[#101c2e] to-[#080d17]', glow: 'rgba(255, 107, 53, 0.22)', line: 'rgba(244, 201, 93, 0.18)' },
];

export default function Liste({ events }: { events: PublicSummary[] | null }) {
    return (
        <Shell
            variant="kamusal"
            zone="liman"
            zoneLabel="Liman · Etkinlikler"
            title="Etkinlikler"
            description="Yayındaki Game Jam etkinlikleri, başvuru takvimleri, paylaşım duvarları ve oyun sayfaları."
        >
            {events?.length ? (
                <ul className="grid gap-6 sm:grid-cols-2 lg:grid-cols-3">
                    {events.map((event, index) => {
                        const palette = posterPalettes[index % posterPalettes.length];
                        return (
                            <li key={event.slug} className="min-w-0">
                                <Link
                                    href={'/etkinlikler/' + event.slug}
                                    className="group flex h-full flex-col overflow-hidden rounded-2xl border border-[rgba(var(--murekkep-rgb),0.16)] bg-gece-kart text-gece-murekkep no-underline transition duration-200 hover:-translate-y-0.5 hover:border-vurgu/60 hover:text-gece-murekkep"
                                >
                                    <div
                                        className={`gece-sahne relative flex h-44 flex-col justify-between overflow-hidden bg-gradient-to-br ${palette.bg} p-5`}
                                    >
                                        <div
                                            aria-hidden="true"
                                            className="pointer-events-none absolute -right-10 -top-10 h-40 w-40 rounded-full blur-2xl"
                                            style={{ background: palette.glow }}
                                        />
                                        <svg
                                            aria-hidden="true"
                                            viewBox="0 0 320 140"
                                            preserveAspectRatio="none"
                                            className="pointer-events-none absolute inset-x-0 bottom-0 h-20 w-full opacity-55"
                                        >
                                            <polygon
                                                points="0,140 55,95 125,112 195,62 255,92 320,76 320,140"
                                                fill="rgba(8, 13, 23, 0.62)"
                                            />
                                            <path
                                                d="M0 112 Q80 98 160 112 T320 108"
                                                fill="none"
                                                stroke={palette.line}
                                                strokeWidth="1.5"
                                            />
                                        </svg>

                                        <div className="relative flex items-center justify-between gap-2">
                                            <DurumRozeti ton="basari">Yayında</DurumRozeti>
                                            <DurumRozeti ton="altin" className="font-mono">
                                                {event.event_year}
                                            </DurumRozeti>
                                        </div>

                                        <div className="relative flex items-end justify-between gap-3">
                                            <span className="inline-flex h-11 w-11 items-center justify-center rounded-lg border border-[rgba(var(--murekkep-rgb),0.2)] bg-gece/65 font-baslik text-base font-extrabold tracking-tight text-altin backdrop-blur-sm">
                                                {eventInitials(event.name)}
                                            </span>
                                            <span
                                                aria-hidden="true"
                                                className="font-baslik text-4xl font-extrabold leading-none tracking-tighter text-[rgba(var(--murekkep-rgb),0.14)]"
                                            >
                                                {event.event_year}
                                            </span>
                                        </div>
                                    </div>

                                    <div className="flex flex-1 flex-col justify-between gap-5 p-5">
                                        <div className="space-y-1.5">
                                            <p className="font-mono text-xs uppercase tracking-wider text-altin">
                                                {event.event_year} Dönemi
                                            </p>
                                            <h2 className="font-baslik text-xl font-bold leading-snug text-gece-murekkep transition group-hover:text-gece-murekkep">
                                                {event.name}
                                            </h2>
                                        </div>

                                        <div className="flex items-center justify-between border-t border-[rgba(var(--murekkep-rgb),0.12)] pt-3.5 text-sm font-semibold text-vurgu">
                                            <span>Etkinliğe git</span>
                                            <span
                                                aria-hidden="true"
                                                className="transition-transform duration-200 group-hover:translate-x-1"
                                            >
                                                →
                                            </span>
                                        </div>
                                    </div>
                                </Link>
                            </li>
                        );
                    })}
                </ul>
            ) : (
                <BosDurum
                    title="Yayında etkinlik bulunmuyor."
                    description="Yeni etkinlikler yayınlandığında burada listelenecektir. Önceki dönemleri arşivden inceleyebilirsiniz."
                    action={
                        <Link href="/arsiv" className={dugmeSiniflari('ikincil', 'md', '', true)}>
                            Etkinlik arşivine git →
                        </Link>
                    }
                />
            )}
        </Shell>
    );
}
