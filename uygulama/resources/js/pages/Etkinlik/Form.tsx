import { Form, Link } from '@inertiajs/react';
import { DateFields, EventErrors, EventFields, IdentityFields, management, Submit, type EventSummary } from '../../components/Etkinlik';
import { Shell } from '../../components/Kimlik';

type Props = { mode: 'create' } | { mode: 'copy'; source: EventSummary };

export default function EventForm(props: Props) {
    const back = props.mode === 'copy' ? management + '/' + props.source.id : management;
    return (
        <Shell title={props.mode === 'copy' ? 'Etkinliği kopyala' : 'Etkinlik oluştur'}>
            <Link className="underline" href={back}>Geri dön</Link>
            {props.mode === 'copy' && <p>Kaynak etkinlik · {props.source.name} ({props.source.event_year})</p>}
            <EventErrors />
            <Form action={props.mode === 'copy' ? back + '/kopyala' : management} method="post" className="max-w-3xl space-y-4">
                {({ processing }) => (
                    <>
                        {props.mode === 'copy' ? <><IdentityFields /><DateFields /></> : <EventFields />}
                        <Submit processing={processing}>{props.mode === 'copy' ? 'Taslak kopya oluştur' : 'Taslak oluştur'}</Submit>
                    </>
                )}
            </Form>
        </Shell>
    );
}
