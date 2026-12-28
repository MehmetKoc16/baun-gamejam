export const VARSAYILAN_SAAT_DILIMI = 'Europe/Istanbul';

type ZonedParts = {
    year: number;
    month: number;
    day: number;
    hour: number;
    minute: number;
    second: number;
};

const pad2 = (n: number): string => String(n).padStart(2, '0');
const pad4 = (n: number): string => String(n).padStart(4, '0');

export function guvenliSaatDilimi(timeZone?: string | null): string {
    const candidate = (timeZone ?? '').trim();
    if (!candidate) return VARSAYILAN_SAAT_DILIMI;
    try {
        new Intl.DateTimeFormat('en-US', { timeZone: candidate });
        return candidate;
    } catch {
        return VARSAYILAN_SAAT_DILIMI;
    }
}

export function saatDilimiAyariniOku(settings?: { key: string; value: string }[] | null): string {
    const raw = settings?.find((item) => item.key === 'saat_dilimi')?.value;
    if (!raw) return VARSAYILAN_SAAT_DILIMI;
    try {
        const parsed: unknown = JSON.parse(raw);
        if (typeof parsed === 'string') return guvenliSaatDilimi(parsed);
    } catch {
        // Eski veya bozuk ayar değeri sayfayı çökertmesin.
    }
    return VARSAYILAN_SAAT_DILIMI;
}

function getZonedParts(ms: number, timeZone: string): ZonedParts {
    const parts = new Intl.DateTimeFormat('en-US', {
        timeZone,
        year: 'numeric',
        month: '2-digit',
        day: '2-digit',
        hour: '2-digit',
        minute: '2-digit',
        second: '2-digit',
        hourCycle: 'h23',
    }).formatToParts(new Date(ms));

    const read = (type: Intl.DateTimeFormatPartTypes): number => {
        const found = parts.find((p) => p.type === type)?.value ?? '0';
        return Number.parseInt(found, 10);
    };

    const rawHour = read('hour');
    return {
        year: read('year'),
        month: read('month'),
        day: read('day'),
        hour: rawHour === 24 ? 0 : rawHour,
        minute: read('minute'),
        second: read('second'),
    };
}

function offsetMinutesAt(ms: number, timeZone: string): number {
    const truncatedMs = Math.floor(ms / 1000) * 1000;
    const p = getZonedParts(truncatedMs, timeZone);
    const asUtc = Date.UTC(p.year, p.month - 1, p.day, p.hour, p.minute, p.second);
    return Math.round((asUtc - truncatedMs) / 60000);
}

function formatOffset(offsetMinutes: number): string {
    const sign = offsetMinutes >= 0 ? '+' : '-';
    const abs = Math.abs(offsetMinutes);
    const hh = Math.floor(abs / 60);
    const mm = abs % 60;
    return `${sign}${pad2(hh)}:${pad2(mm)}`;
}

export function rfc3339ToLocalInput(iso?: string | null, timeZone?: string | null): string {
    if (!iso || !iso.trim()) return '';
    const date = new Date(iso);
    if (Number.isNaN(date.getTime())) return '';
    const tz = guvenliSaatDilimi(timeZone);
    const p = getZonedParts(date.getTime(), tz);
    return `${pad4(p.year)}-${pad2(p.month)}-${pad2(p.day)}T${pad2(p.hour)}:${pad2(p.minute)}`;
}

export function dateToRfc3339(date: Date, timeZone?: string | null): string {
    const tz = guvenliSaatDilimi(timeZone);
    const ms = Math.floor(date.getTime() / 60000) * 60000;
    const p = getZonedParts(ms, tz);
    const offset = offsetMinutesAt(ms, tz);
    return `${pad4(p.year)}-${pad2(p.month)}-${pad2(p.day)}T${pad2(p.hour)}:${pad2(p.minute)}:00${formatOffset(offset)}`;
}

export function localInputToRfc3339(
    localValue: string,
    timeZone?: string | null,
): { value: string; error?: string } {
    const trimmed = localValue.trim();
    if (!trimmed) return { value: '' };

    const match = /^(\d{4})-(\d{2})-(\d{2})T(\d{2}):(\d{2})(?::(\d{2}))?$/.exec(trimmed);
    if (!match) {
        return { value: '', error: 'Geçerli bir tarih ve saat seçin.' };
    }

    const year = Number.parseInt(match[1], 10);
    const month = Number.parseInt(match[2], 10);
    const day = Number.parseInt(match[3], 10);
    const hour = Number.parseInt(match[4], 10);
    const minute = Number.parseInt(match[5], 10);

    if (
        year < 1 ||
        year > 9999 ||
        month < 1 ||
        month > 12 ||
        day < 1 ||
        day > 31 ||
        hour < 0 ||
        hour > 23 ||
        minute < 0 ||
        minute > 59
    ) {
        return { value: '', error: 'Geçerli bir tarih ve saat seçin.' };
    }

    const tz = guvenliSaatDilimi(timeZone);
    const wallAsUtc = Date.UTC(year, month - 1, day, hour, minute, 0);

    const matchesWall = (candidateMs: number): boolean => {
        const p = getZonedParts(candidateMs, tz);
        return p.year === year && p.month === month && p.day === day && p.hour === hour && p.minute === minute;
    };

    const off1 = offsetMinutesAt(wallAsUtc, tz);
    const guess1 = wallAsUtc - off1 * 60000;
    const off2 = offsetMinutesAt(guess1, tz);
    const candidate = wallAsUtc - off2 * 60000;

    if (matchesWall(candidate)) {
        const finalOffset = offsetMinutesAt(candidate, tz);
        return {
            value: `${pad4(year)}-${pad2(month)}-${pad2(day)}T${pad2(hour)}:${pad2(minute)}:00${formatOffset(finalOffset)}`,
        };
    }

    const earlierCandidate = wallAsUtc - offsetMinutesAt(wallAsUtc - 3600000, tz) * 60000;
    if (matchesWall(earlierCandidate)) {
        const finalOffset = offsetMinutesAt(earlierCandidate, tz);
        return {
            value: `${pad4(year)}-${pad2(month)}-${pad2(day)}T${pad2(hour)}:${pad2(minute)}:00${formatOffset(finalOffset)}`,
        };
    }

    return {
        value: '',
        error: `Bu saat (${tz}) yaz saati geçişinde bulunmuyor. Lütfen farklı bir saat seçin.`,
    };
}
