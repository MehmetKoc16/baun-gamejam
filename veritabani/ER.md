# Veritabanı ER diyagramları (gerçek şema)

PostgreSQL 18. Kaynak: `uygulama/database/migrations/` (`migrations.go` içindeki `All` listesi ve `tamamla_*.go` ekleri, 000001–000026). `veritabani/sql/` klasörü tasarım aşamasının eski taslağıdır; uygulama onu kullanmaz.

- Diyagramlarda yalnız önemli sütunlar var.
- Bir tablo başka diyagramda ayrıntılı çiziliyorsa burada yalnız adı görünür.
- Çerçeve tabloları çizilmedi: `sessions`, `cache`, `cache_locks`, `jobs` ve kuyruk yardımcı tabloları.

## Migrasyon sırası

| No | Ne ekler |
|---|---|
| 000000–000002 | `users`, `sessions`, önbellek ve kuyruk tabloları |
| deneme 000001–000003 | Faz 0 deneme tabloları (sonra silinir) |
| 000004–000005 | Kimlik, denetim; etkinlik, rol, ayar, kontenjan |
| 000006–000008 | Başvuru, değerlendirme, davet ve e-posta outbox |
| 000009–000011 | Kamp, yoklama, hakediş |
| 000012–000014 | Takım, oyun teslimi, jüri ve oy |
| 000015–000017 | Sosyal, belge/bildirim, bütçe/envanter/arşiv |
| 000018–000020 | `skipped`/`sending` durumları, arşivden kaldırma, kuyruk kurtarma |
| 000021–000022 | Profil alanları, SSS |
| 000023 | Başvuru hatırlatması |
| 000024 | Yemek planı ve çalışma alanı |
| 000025 | Depolama kotası |
| 000026 | Kişisel veri saklama süresi ve silme |

## 1. Kimlik ve etkinlik

```mermaid
erDiagram
    users {
        bigint id PK
        string email UK
        string password
        boolean is_active
        boolean is_system_admin
        timestamptz activated_at
        string phone
        string github_url
        boolean archive_name_consent
    }
    auth_tokens {
        bigint id PK
        bigint user_id FK
        bytea token_digest UK
        text purpose
        timestamptz expires_at
        timestamptz used_at
    }
    login_attempts {
        bigint id PK
        bytea principal_digest
        bytea source_digest
        boolean succeeded
    }
    audit_logs {
        bigint id PK
        bigint actor_user_id FK
        bigint event_id FK
        text action
        jsonb before_state
        jsonb after_state
    }
    events {
        bigint id PK
        text slug UK
        integer event_year
        text status
        text visibility
        timestamptz submission_closes_at
        timestamptz results_publish_at
        bigint copied_from_event_id FK
    }
    event_memberships {
        bigint id PK
        bigint event_id FK
        bigint user_id FK
        text role
        text public_name
        timestamptz revoked_at
    }
    event_settings {
        bigint event_id FK
        text setting_key
        jsonb value
    }
    event_quotas {
        bigint event_id FK
        text category
        integer capacity
        integer accepted_count
    }
    event_faqs {
        bigint id PK
        bigint event_id FK
        text question
        text answer
        integer position
    }
    users ||--o{ auth_tokens : "aktivasyon, sıfırlama"
    users |o--o{ audit_logs : "yapan"
    events |o--o{ audit_logs : "kapsam"
    events ||--o{ event_memberships : "rol"
    users ||--o{ event_memberships : "üye"
    events ||--o{ event_settings : ""
    events ||--o{ event_quotas : ""
    events ||--o{ event_faqs : ""
    events |o--o{ events : "kopyalandı"
```

## 2. Başvuru, seçim, kabul

```mermaid
erDiagram
    faculties ||--o{ departments : ""
    users |o--o| students : "hesap (kabulden sonra)"
    events ||--o{ application_form_versions : "sürümlü form"
    application_form_versions ||--o{ application_form_fields : ""
    students ||--o{ applications : ""
    events ||--o{ applications : ""
    application_form_versions ||--o{ applications : ""
    applications ||--o| application_private_details : "kişisel veri"
    applications ||--o{ application_answers : ""
    application_form_fields ||--o{ application_answers : ""
    events ||--o{ applicant_access_tokens : "e-posta bağlantısı"
    files |o--o{ application_private_details : "transkript"
    events ||--o{ evaluation_criteria : "sürümlü"
    applications ||--o{ application_scores : ""
    evaluation_criteria ||--o{ application_scores : ""
    applications ||--o{ application_notes : ""
    applications ||--o{ selection_decisions : "karar geçmişi"
    applications ||--o| github_profiles : ""
    selection_decisions ||--o{ invitations : "asil"
    applications ||--o{ invitations : ""
    invitations |o--o{ mail_deliveries : "e-posta"

    students {
        bigint id PK
        bigint user_id FK
        text student_number UK
        text university_email UK
        timestamptz email_verified_at
    }
    applications {
        bigint id PK
        bigint event_id FK
        bigint student_id FK
        text category
        text status
    }
    application_private_details {
        bigint application_id FK
        text full_name
        text phone
        numeric grade_average
        bigint transcript_file_id FK
        timestamptz purged_at
    }
    selection_decisions {
        bigint application_id FK
        text outcome
        text reason
        integer waitlist_position
    }
    invitations {
        bigint id PK
        bigint user_id FK
        text status
        timestamptz expires_at
    }
    mail_deliveries {
        bigint id PK
        text kind
        text status
        integer attempts
        bigint recipient_user_id FK
        bigint recipient_student_id FK
        timestamptz lease_until
    }
```

`mail_deliveries` tüm etkinlik e-postalarının ortak kuyruk (outbox) tablosudur; davet dışında eğitim ve duyuru kayıtlarına da bağlanır.

## 3. Eğitim kampı, yoklama, hakediş

```mermaid
erDiagram
    events ||--o{ trainings : ""
    trainings ||--o{ training_instructors : ""
    users ||--o{ training_instructors : ""
    trainings ||--o{ training_materials : ""
    files |o--o{ training_materials : "dosya"
    trainings ||--o{ training_questions : ""
    training_questions ||--o{ training_answers : ""
    trainings ||--o{ training_feedback : ""
    trainings ||--o{ attendance_sessions : ""
    attendance_sessions ||--o{ attendance_qr_tokens : "dönen QR"
    attendance_sessions ||--o{ attendance_records : ""
    attendance_qr_tokens |o--o{ attendance_records : ""
    attendance_records ||--o{ attendance_changes : "geçmiş"
    events ||--o{ rate_cards : "ücret tarifesi"
    training_instructors ||--o| payouts : "hakediş"
    rate_cards |o--o{ payouts : ""
    payouts ||--o{ payout_adjustments : "düzeltme"
    payouts ||--o{ payout_payments : "ödeme"
    payout_adjustments |o--o| payout_payments : ""

    trainings {
        bigint id PK
        text title
        timestamptz starts_at
        integer planned_minutes
        text status
        integer schedule_version
    }
    attendance_records {
        bigint participant_user_id FK
        text source
        text status
        bigint changed_by FK
    }
    payouts {
        bigint id PK
        integer actual_minutes
        integer approved_minutes
        numeric hourly_amount
        numeric amount "hesaplanan sütun"
        text status
    }
```

`payout_statuses` bir görünümdür (VIEW): ödeme kaydı varsa durumu `paid` gösterir.

## 4. Game Jam ve jüri

```mermaid
erDiagram
    events ||--o{ creative_inputs : ""
    events ||--o{ team_generation_runs : "önizleme"
    team_generation_runs |o--o{ teams : ""
    events ||--o{ teams : ""
    teams ||--o{ team_members : ""
    users ||--o{ team_members : ""
    events ||--o| jam_themes : ""
    events ||--o{ jam_extensions : "süre uzatma"
    teams ||--o{ team_tasks : ""
    teams ||--o{ devlogs : ""
    teams ||--o{ support_requests : ""
    teams ||--o| games : ""
    games ||--o{ game_versions : ""
    game_versions ||--o{ game_version_assets : ""
    files ||--o{ game_version_assets : ""
    events ||--o{ judging_criteria : "sürümlü"
    games ||--o{ judge_assignments : ""
    users ||--o{ judge_assignments : "jüri"
    judge_assignments ||--o{ evaluations : ""
    judging_criteria ||--o{ evaluations : ""
    game_versions ||--o{ evaluations : "jüri sürümü"
    games ||--o{ awards : ""
    events ||--o| jam_result_snapshots : ""
    games ||--o{ public_votes : ""
    users ||--o{ public_votes : ""

    teams {
        bigint id PK
        text slug
        text name
        timestamptz archived_at
    }
    team_members {
        bigint team_id FK
        bigint user_id FK
        timestamptz joined_at
        timestamptz left_at
        text departure_reason
    }
    game_versions {
        bigint id PK
        integer version_no
        timestamptz submitted_at
        boolean is_jury_submission
        text html5_bundle_key UK
    }
    evaluations {
        bigint judge_user_id FK
        numeric score
        text status
    }
```

## 5. Sosyal alan, belge, bildirim

```mermaid
erDiagram
    events ||--o{ media_posts : ""
    users ||--o{ media_posts : "paylaşan"
    files |o--o{ media_posts : "görsel, küçük resim"
    media_posts ||--o{ media_moderation_events : "geçmiş"
    media_posts ||--o{ media_person_tags : ""
    media_posts ||--o{ media_likes : ""
    media_posts ||--o{ media_comments : ""
    media_posts ||--o{ media_reports : ""
    events ||--o{ media_albums : ""
    media_albums ||--o{ media_album_items : ""
    media_posts ||--o{ media_album_items : ""
    events ||--o{ certificate_templates : "sürümlü"
    events ||--o{ certificate_batches : "üretim işi"
    certificate_batches ||--o{ certificates : ""
    certificate_templates |o--o{ certificates : ""
    users ||--o{ certificates : "alıcı"
    certificates ||--o{ certificate_events : "geçmiş"
    events ||--o{ announcements : ""
    announcements |o--o{ notifications : ""
    users ||--o{ notifications : ""
    announcements |o--o{ mail_deliveries : ""
    events ||--o{ mail_templates : "sürümlü"

    media_posts {
        bigint id PK
        text kind
        text visibility
        text status
        text status_reason
    }
    certificates {
        bigint id PK
        text certificate_no UK
        text kind
        text recipient_name
        timestamptz revoked_at
    }
    notifications {
        bigint user_id FK
        text dedupe_key
        timestamptz read_at
    }
```

## 6. Dosya, mali, arşiv, lojistik

```mermaid
erDiagram
    events ||--o{ files : ""
    teams |o--o{ files : "takım kotası"
    events ||--o{ event_visual_themes : "sürümlü tema"
    events ||--o| event_archives : "anlık görüntü"
    event_visual_themes |o--o{ event_archives : ""
    event_archives ||--o{ archive_removals : "gizlenen öğe"
    events ||--o{ sponsors : ""
    events ||--o{ budget_lines : ""
    budget_lines ||--o{ finance_entries : ""
    sponsors |o--o{ finance_entries : "gelir"
    finance_entries ||--o{ finance_entry_corrections : ""
    finance_entries ||--o{ finance_entry_receipts : ""
    files ||--o| finance_entry_receipts : "makbuz"
    events ||--o{ inventory_items : ""
    inventory_items ||--o{ inventory_assignments : "zimmet"
    inventory_items ||--o{ inventory_movements : ""
    inventory_assignments |o--o{ inventory_movements : ""
    events ||--o{ organizer_tasks : ""
    organizer_tasks ||--o{ organizer_task_events : ""
    events ||--o{ event_meals : "yemek planı"
    events ||--o{ event_workspaces : ""
    event_workspaces ||--o{ workspace_allocations : ""
    teams ||--o{ workspace_allocations : ""

    files {
        bigint id PK
        bigint event_id FK
        text storage_key UK
        text visibility
        bigint size_bytes
        bytea sha256
        text quota_scope
        bigint expanded_bytes
    }
    file_deletions {
        bigint id PK
        text storage_key UK
        integer attempts
        timestamptz next_attempt_at
    }
    finance_entries {
        bigint id PK
        text kind
        numeric amount
        date occurred_on
    }
    inventory_items {
        bigint id PK
        integer total_quantity
        integer available_quantity
    }
    workspace_allocations {
        bigint workspace_id FK
        bigint team_id FK
        timestamptz starts_at
        timestamptz ends_at
    }
```

`finance_entry_totals` bir görünümdür: tutar + düzeltmeler. `file_deletions` bağımsız tablodur: kaydı silinen dosyanın diskten de silinmesini bekleyen kuyruk.

## Önemli kısıt ve tetikleyiciler

| Kural | Nasıl korunuyor |
|---|---|
| Kontenjan aşılamaz | `apply_invitation_status` onayda `accepted_count`'ı koşullu artırır; `event_quotas_capacity_check` |
| Etkinlik tarihleri sıralı | `events_stage_order` CHECK |
| Aynı rol iki kez verilmez | `event_memberships_active_unique` (kısmi unique) |
| Etkinlikte öğrenci başına tek başvuru | `applications_event_student_key` |
| Başvuru başına tek etkin davet | `invitations_active_idx` (kısmi unique) |
| Belirteçler düz metin saklanmaz, değiştirilemez | 32 baytlık özet; `guard_auth_token_change`, `guard_applicant_token_change` |
| Denetim ve geçmiş kayıtları değişmez | `reject_audit_log_change`, `reject_history_change` |
| QR yoklama yalnız açık pencerede | `guard_attendance_record`; düzeltme gerekçe ister ve geçmişe yazılır |
| Onaylı hakediş değişmez, tarife geçerli olmalı | `guard_payout` |
| Takımda tek aktif üyelik | `team_members_active_idx`, `guard_team_member` |
| Teslim süresi ve teslim edilen sürüm | `guard_game_version`, `guard_game_version_asset` |
| Onaylı jüri puanı değişmez | `evaluations_approved_guard` |
| Kişi başı tek halk oyu | `public_votes_event_voter_key` |
| Moderasyon durum akışı, geçmişi | `guard_media_post`, `log_media_moderation` |
| Belge silinmez, yalnız iptal edilir | `guard_certificate`, `certificates_no_format`, `certificates_recipient_unique` |
| Aynı hatırlatma iki kez gitmez | `mail_deliveries` üzerindeki kısmi unique indeksler |
| Gelir/gider silinmez, net tutar eksiye düşmez | `finance_entries_append_only`, `guard_finance_correction` |
| Eğitmen kalemine elle gider yazılmaz | `guard_instructor_budget_line`, `guard_instructor_finance_entry` |
| Stok yalnız hareketle değişir, eksiye düşmez | `guard_inventory_item`, `apply_inventory_movement`, `inventory_items_stock_check` |
| Arşivlenmiş etkinlik salt okunur | `events_archived_guard`, `guard_event_not_archived` (`*_archived_guard`) |
| Arşiv görüntüsünde kişisel veri anahtarı olmaz | `event_archives_personal_data_check` |
| Alan tahsisi çakışmaz, kapasite aşılmaz | `guard_workspace_allocation`, `guard_workspace_capacity` |
| Yemek sorumlusu aktif organizatör | `guard_meal_responsible` |
| Depolama kotası (varsayılan 500 / 100 / 50 MB) | `guard_file_quota` (etkinlik / takım / kişi) |
| Silinen kişisel veri yarım kalmaz | `application_private_details_purged_check` (ya hepsi dolu ya hepsi boş) |
| Saklama süresi 1–3650 gün | `event_settings_data_retention_check` |
