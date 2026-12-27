import BasvuruMasasi, { type ApplicationFilters, type CandidateFile, type CandidateRow, type QueueRow, type Quota } from '../../components/BasvuruMasasi';
import type { ManagedEvent } from '../../components/Etkinlik';

type Props = ApplicationFilters & {
    event: ManagedEvent;
    applications: CandidateRow[] | null;
    isOrganizer: boolean;
    quotas: Quota[] | null;
    selectedCategory: string;
    queue: QueueRow[] | null;
    current: CandidateFile | null;
};

export default function Basvurular({ event, applications, isOrganizer, quotas, selectedCategory, queue, current, ...filters }: Props) {
    return <BasvuruMasasi event={event} applications={applications} isOrganizer={isOrganizer} quotas={quotas}
        selectedCategory={selectedCategory} queue={queue} current={current} filters={filters} />;
}
