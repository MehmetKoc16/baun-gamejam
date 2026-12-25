import { Link, useForm } from '@inertiajs/react';
import { buttonClass, Errors, inputClass, Shell } from '../../components/Kimlik';
import { OnayDugmesi } from '../../components/OnayDugmesi';

type Criterion = { id: number; label: string; min_score: string; max_score: string; weight: string; rubric_version: number };
type Score = { id: number; criterion_id: number; score: string; feedback: string };
type Version = {
    title: string; version_no: number; description: string; play_instructions: string;
    html5_play_url: string; download_url: string; assets: { id: number; url: string; original_filename: string; asset_type: string }[];
};

export default function Degerlendir({ slug, review }: { slug: string; review: {
    game_id: number; version: Version; criteria: Criterion[]; scores: Score[]; locked: boolean;
} }) {
    const base = `/etkinlikler/${slug}/juri/oyunlar`;
    const version = review.version;
    const form = useForm({ scores: review.criteria.map((c) => review.scores.find((s) => s.criterion_id === c.id) ??
        { id: 0, criterion_id: c.id, score: '', feedback: '' }), approve: false });
    const update = (id: number, key: 'score' | 'feedback', value: string) => {
        form.setData('scores', form.data.scores.map((s) => s.criterion_id === id ? { ...s, [key]: value } : s));
    };
    const submit = (approve: boolean) => {
        form.transform((data) => ({ ...data, approve, scores: data.scores.filter((item) => item.score.trim() !== '') }));
        form.post(`${base}/${review.game_id}`, { preserveScroll: true });
    };

    return <Shell title={`Jüri değerlendirmesi · ${version.title}`}>
        <Link className="underline" href={base}>Atandığım oyunlar</Link>
        <p className="text-sm">Oyun sürümü {version.version_no} · Kriter sürümü {review.criteria[0]?.rubric_version}</p>
        {version.description && <p className="whitespace-pre-wrap">{version.description}</p>}
        {version.play_instructions && <p className="whitespace-pre-wrap">{version.play_instructions}</p>}
        {version.html5_play_url && <iframe src={version.html5_play_url} title={version.title} sandbox="allow-scripts allow-pointer-lock"
            referrerPolicy="no-referrer" className="h-[540px] w-full rounded border border-cizgi bg-black" />}
        <ul className="space-y-1">
            {version.download_url && <li><a className="underline" href={version.download_url}>Oyun bağlantısı</a></li>}
            {version.assets.filter((asset) => asset.asset_type !== 'html5').map((asset) =>
                <li key={asset.id}><a className="underline" href={asset.url}>{asset.original_filename}</a></li>)}
        </ul>
        {review.locked && <p>Değerlendirme değişikliğe kapalı.</p>}
        <form className="space-y-4" onSubmit={(e) => { e.preventDefault(); submit(false); }}>
            <Errors errors={form.errors} />
            {review.criteria.map((criterion, i) => <fieldset className="space-y-2 rounded-lg border border-cizgi bg-kart p-3"
                key={criterion.id} disabled={review.locked}>
                <legend className="font-semibold">{criterion.label} · %{criterion.weight}</legend>
                <label className="block space-y-1">Puan ({criterion.min_score}–{criterion.max_score})
                    <input className={inputClass} inputMode="decimal" value={form.data.scores[i]?.score ?? ''}
                        onChange={(e) => update(criterion.id, 'score', e.target.value)} />
                </label>
                <label className="block space-y-1">Geri bildirim
                    <textarea className={inputClass} maxLength={4000} rows={3} value={form.data.scores[i]?.feedback ?? ''}
                        onChange={(e) => update(criterion.id, 'feedback', e.target.value)} />
                </label>
            </fieldset>)}
            {!review.locked && <div className="flex flex-wrap gap-3">
                <button className={buttonClass} disabled={form.processing}>Taslağı kaydet</button>
                <OnayDugmesi disabled={form.processing} tehlike={false} onOnay={() => submit(true)} baslik="Değerlendirme onaylansın mı?" aciklama="Onaydan sonra puanlarınızı ve geri bildirimlerinizi değiştiremezsiniz." onayMetni="Onayla">Onayla</OnayDugmesi>
            </div>}
        </form>
    </Shell>;
}
