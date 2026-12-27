import BasvuruMasasi, { type CandidateFile, type QueueRow, type Quota } from '../../components/BasvuruMasasi';
import type { ManagedEvent } from '../../components/Etkinlik';

type Props = CandidateFile & {
    event: ManagedEvent;
    quotas: Quota[] | null;
    queue: QueueRow[] | null;
};

export default function BasvuruDetay({ event, quotas, queue, ...file }: Props) {
    return <BasvuruMasasi event={event} isOrganizer={file.evaluation.is_organizer} selectedCategory={file.application.category}
        quotas={quotas} queue={queue} current={file} filters={{ categoryFilter: file.application.category }} />;
}
