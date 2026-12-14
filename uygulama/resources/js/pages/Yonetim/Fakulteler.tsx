import { Form } from '@inertiajs/react';
import { buttonClass, Errors, inputClass, Shell } from '../../components/Kimlik';

type Department = { id: number; faculty_id: number; name: string; is_active: boolean };
type Faculty = { id: number; name: string; is_active: boolean; departments: Department[] };

export default function Fakulteler({ faculties }: { faculties: Faculty[] | null }) {
    const list = faculties ?? [];
    return (
        <Shell title="Fakülte ve bölüm yönetimi">
            <Form action="/yonetim/fakulteler" method="post" resetOnSuccess className="flex max-w-md flex-wrap items-end gap-3">
                {({ errors, processing }) => (
                    <>
                        <Errors errors={errors} />
                        <label className="block flex-1 space-y-1">
                            <span>Yeni fakülte adı</span>
                            <input className={inputClass} name="name" maxLength={150} required />
                        </label>
                        <button type="submit" className={buttonClass} disabled={processing}>Fakülte ekle</button>
                    </>
                )}
            </Form>

            <ul className="space-y-4">
                {list.map((faculty) => (
                    <li key={faculty.id} className="space-y-3 rounded-lg border border-cizgi bg-kart p-4">
                        <div className="flex flex-wrap items-center justify-between gap-3">
                            <p className="font-semibold">
                                {faculty.name} · {faculty.is_active ? 'Aktif' : 'Pasif'}
                            </p>
                            <Form action={`/yonetim/fakulteler/${faculty.id}/durum`} method="post">
                                {({ processing }) => (
                                    <>
                                        <input type="hidden" name="is_active" value={faculty.is_active ? 'false' : 'true'} />
                                        <button type="submit" className={buttonClass} disabled={processing}>
                                            {faculty.is_active ? 'Pasifleştir' : 'Etkinleştir'}
                                        </button>
                                    </>
                                )}
                            </Form>
                        </div>

                        <Form action={`/yonetim/fakulteler/${faculty.id}/bolumler`} method="post" resetOnSuccess className="flex flex-wrap items-end gap-3">
                            {({ errors, processing }) => (
                                <>
                                    <Errors errors={errors} />
                                    <label className="block flex-1 space-y-1">
                                        <span>Yeni bölüm adı</span>
                                        <input className={inputClass} name="name" maxLength={150} required />
                                    </label>
                                    <button type="submit" className={buttonClass} disabled={processing}>Bölüm ekle</button>
                                </>
                            )}
                        </Form>

                        <ul className="divide-y divide-cizgi text-sm">
                            {faculty.departments.map((dept) => (
                                <li key={dept.id} className="flex flex-wrap items-center justify-between gap-3 py-2">
                                    <span>{dept.name} · {dept.is_active ? 'Aktif' : 'Pasif'}</span>
                                    <Form action={`/yonetim/bolumler/${dept.id}/durum`} method="post">
                                        {({ processing }) => (
                                            <>
                                                <input type="hidden" name="is_active" value={dept.is_active ? 'false' : 'true'} />
                                                <button type="submit" className="border-0 bg-transparent px-1 text-vurgu-koyu underline hover:bg-transparent hover:text-murekkep" disabled={processing}>
                                                    {dept.is_active ? 'Pasifleştir' : 'Etkinleştir'}
                                                </button>
                                            </>
                                        )}
                                    </Form>
                                </li>
                            ))}
                        </ul>
                    </li>
                ))}
            </ul>
        </Shell>
    );
}
