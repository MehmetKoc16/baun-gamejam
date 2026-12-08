# Veritabanı ER diyagramları

Altı modül dosya sırasıyla yüklenir. Modül çizimleri kendi içlerindeki yabancı anahtarları gösterir. Bir sütundaki `FK` etiketi başka bir modüldeki tabloya da işaret edebilir. Birden fazla `FK` sütunu tek bir bileşik yabancı anahtar oluşturabilir. Sütunların, anahtarların ve koşullu benzersizliğin tam tanımı SQL dosyalarındadır.

## Modüller arası genel bakış

Ok yerine kullanılan kardinaliteler modüller arasındaki seçili tablo ilişkilerini gösterir. Etkinlik ve yayınlanan tema sürümü arasındaki karşılıklı bağlantı Etkinlik çizimindedir.

```mermaid
erDiagram
    USERS ||--o{ EVENT_MEMBERSHIPS : "etkinlik rolü"
    USERS o|--o| STUDENTS : "öğrenci hesabı"
    EVENTS |o--o{ AUDIT_LOGS : "etkinlik denetimi"
    EVENTS ||--o{ APPLICATIONS : "başvurular"
    EVENT_QUOTAS ||--o{ INVITATIONS : "katılım onayı"
    FILES ||--o{ APPLICATION_PRIVATE_DETAILS : "özel transkript"
    EMAIL_TEMPLATES ||--o{ EMAIL_MESSAGES : "ileti şablonu sürümü"
    EVENTS ||--o{ TRAININGS : "kamp takvimi"
    EVENT_MEMBERSHIPS ||--o{ TRAINING_INSTRUCTORS : "eğitmen rolü"
    EVENT_MEMBERSHIPS ||--o{ ATTENDANCE_RECORDS : "katılımcı rolü"
    EVENTS ||--o{ TEAMS : "yarışma takımları"
    EVENT_MEMBERSHIPS ||--o{ TEAM_MEMBERS : "takım katılımı"
    EVENT_MEMBERSHIPS ||--o{ JUDGE_ASSIGNMENTS : "jüri rolü"
    FILES ||--o{ GAME_VERSION_ASSETS : "oyun dosyaları"
    FILES ||--o{ MEDIA_ITEMS : "medya dosyaları"
    EVENTS ||--o{ CERTIFICATES : "katılım ve ödül belgeleri"
    PAYOUT_PAYMENTS |o--o| BUDGET_ENTRIES : "ödeme muhasebesi"
    TEAMS ||--o{ INVENTORY_ALLOCATIONS : "ekipman ve çalışma alanı"
```

## 01 Kimlik

```mermaid
erDiagram
    USERS {
        bigint id PK
        text display_name
        boolean is_system_admin
        boolean is_active
    }
    AUTH_TOKENS {
        bigint id PK
        bigint user_id FK
        text purpose
        timestamptz expires_at
        timestamptz used_at
        timestamptz revoked_at
    }
    SESSIONS {
        bigint id PK
        bigint user_id FK
        timestamptz expires_at
        timestamptz revoked_at
    }
    LOGIN_ATTEMPTS {
        bigint id PK
        boolean succeeded
        timestamptz attempted_at
    }
    AUDIT_LOGS {
        bigint id PK
        bigint actor_user_id FK
        bigint event_id FK
        text action
        text resource_type
        timestamptz occurred_at
    }
    AUTH_TOKENS }o--|| USERS : "user_id"
    SESSIONS }o--|| USERS : "user_id"
    AUDIT_LOGS }o--o| USERS : "actor_user_id"
```

## 02 Etkinlik

```mermaid
erDiagram
    EVENTS {
        bigint id PK, FK
        text slug
        integer event_year
        text status
        text visibility
        timestamptz submission_closes_at
        timestamptz results_publish_at
        bigint published_theme_version_id FK
        bigint copied_from_event_id FK
    }
    EVENT_MEMBERSHIPS {
        bigint id PK
        bigint event_id FK
        bigint user_id FK
        timestamptz revoked_at
        text public_name
    }
    FILES {
        bigint id PK
        bigint event_id FK
        bigint owner_user_id FK
        text storage_key
        text visibility
        text mime_type
        bigint size_bytes
        bytea sha256
        text scan_status
    }
    EVENT_THEME_VERSIONS {
        bigint id PK
        bigint event_id FK
        integer version_no
        bigint created_by FK
        bigint logo_file_id FK
        bigint cover_file_id FK
        bigint background_file_id FK
        jsonb design
    }
    EVENT_SETTINGS {
        bigint id PK
        bigint event_id FK
        text setting_key
        jsonb value
    }
    EVENT_QUOTAS {
        bigint id PK
        bigint event_id FK
        integer capacity
        integer accepted_count
    }
    SPONSORS {
        bigint id PK
        bigint event_id FK
        text name
        bigint logo_file_id FK
    }
    FAQS {
        bigint id PK
        bigint event_id FK
        integer sort_order
        boolean is_visible
    }
    EVENTS }o--o| EVENTS : "copied_from_event_id"
    EVENT_MEMBERSHIPS }o--|| EVENTS : "event_id"
    FILES }o--|| EVENTS : "event_id"
    EVENT_THEME_VERSIONS }o--|| EVENTS : "event_id"
    EVENT_THEME_VERSIONS }o--o| FILES : "event_id, logo_file_id"
    EVENT_THEME_VERSIONS }o--o| FILES : "event_id, cover_file_id"
    EVENT_THEME_VERSIONS }o--o| FILES : "event_id, background_file_id"
    EVENTS |o--o| EVENT_THEME_VERSIONS : "id, published_theme_version_id"
    EVENT_SETTINGS }o--|| EVENTS : "event_id"
    EVENT_QUOTAS }o--|| EVENTS : "event_id"
    SPONSORS }o--|| EVENTS : "event_id"
    SPONSORS }o--o| FILES : "event_id, logo_file_id"
    FAQS }o--|| EVENTS : "event_id"
```

## 03 Başvuru

```mermaid
erDiagram
    FACULTIES {
        bigint id PK
        text name
    }
    DEPARTMENTS {
        bigint id PK
        bigint faculty_id FK
        text name
    }
    STUDENTS {
        bigint id PK
        bigint user_id FK
        text student_number
        text university_email
        timestamptz email_verified_at
    }
    APPLICATION_FORM_VERSIONS {
        bigint id PK
        bigint event_id FK
        integer version_no
    }
    APPLICATION_FORM_FIELDS {
        bigint id PK
        bigint form_version_id FK
        text field_key
        text field_type
        boolean is_required
    }
    APPLICATIONS {
        bigint id PK
        bigint event_id FK
        bigint student_id FK
        bigint form_version_id FK
        text category FK
        text status
        timestamptz submitted_at
    }
    APPLICATION_PRIVATE_DETAILS {
        bigint id PK
        bigint event_id FK
        bigint application_id FK
        bigint faculty_id FK
        bigint department_id FK
        smallint class_year
        numeric grade_average
        bigint transcript_file_id FK
        text transcript_visibility FK
        text transcript_mime FK
        bigint transcript_size_bytes FK
    }
    APPLICATION_ANSWERS {
        bigint id PK
        bigint application_id FK
        bigint form_version_id FK
        bigint field_id FK
        jsonb value
    }
    EVALUATION_CRITERIA {
        bigint id PK
        bigint event_id FK
        integer rubric_version
        numeric weight
    }
    APPLICATION_SCORES {
        bigint id PK
        bigint event_id FK
        bigint application_id FK
        bigint organizer_user_id FK
        text organizer_role FK
        bigint criterion_id FK
        numeric max_score FK
        numeric score
    }
    APPLICATION_NOTES {
        bigint id PK
        bigint event_id FK
        bigint application_id FK
        bigint organizer_user_id FK
        text organizer_role FK
    }
    SELECTION_DECISIONS {
        bigint id PK
        bigint event_id FK
        bigint application_id FK
        bigint organizer_user_id FK
        text organizer_role FK
        text outcome
        timestamptz decided_at
    }
    INVITATIONS {
        bigint id PK
        bigint event_id FK
        bigint application_id FK
        text category FK
        bigint decision_id FK
        text decision_outcome FK
        text status
        timestamptz expires_at
    }
    EMAIL_MESSAGES {
        bigint id PK
        bigint event_id FK
        bigint recipient_user_id FK
        bigint application_id FK
        text template_key FK
        integer template_version_no FK
        text status
        integer attempt_count
        timestamptz next_attempt_at
    }
    DEPARTMENTS }o--|| FACULTIES : "faculty_id"
    APPLICATION_FORM_FIELDS }o--|| APPLICATION_FORM_VERSIONS : "form_version_id"
    APPLICATIONS }o--|| STUDENTS : "student_id"
    APPLICATIONS }o--|| APPLICATION_FORM_VERSIONS : "event_id, form_version_id"
    APPLICATION_PRIVATE_DETAILS }o--|| FACULTIES : "faculty_id"
    APPLICATION_PRIVATE_DETAILS |o--|| APPLICATIONS : "event_id, application_id"
    APPLICATION_PRIVATE_DETAILS }o--|| DEPARTMENTS : "faculty_id, department_id"
    APPLICATION_ANSWERS }o--|| APPLICATIONS : "application_id, form_version_id"
    APPLICATION_ANSWERS }o--|| APPLICATION_FORM_FIELDS : "form_version_id, field_id"
    APPLICATION_SCORES }o--|| APPLICATIONS : "event_id, application_id"
    APPLICATION_SCORES }o--|| EVALUATION_CRITERIA : "event_id, criterion_id, max_score"
    APPLICATION_NOTES }o--|| APPLICATIONS : "event_id, application_id"
    SELECTION_DECISIONS }o--|| APPLICATIONS : "event_id, application_id"
    INVITATIONS }o--|| APPLICATIONS : "event_id, application_id, category"
    INVITATIONS }o--|| SELECTION_DECISIONS : "event_id, application_id, decision_id, decision_outcome"
    EMAIL_MESSAGES }o--o| APPLICATIONS : "event_id, application_id"
```

## 04 Kamp

```mermaid
erDiagram
    TRAININGS {
        bigint id PK
        bigint event_id FK
        timestamptz starts_at
        timestamptz ends_at
        text status
    }
    TRAINING_INSTRUCTORS {
        bigint id PK
        bigint event_id FK
        bigint training_id FK
        bigint user_id FK
        text role FK
    }
    TRAINING_MATERIALS {
        bigint id PK
        bigint event_id FK
        bigint training_id FK
        bigint file_id FK
    }
    TRAINING_QUESTIONS {
        bigint id PK
        bigint event_id FK
        bigint training_id FK
        bigint author_user_id FK
    }
    TRAINING_ANSWERS {
        bigint id PK
        bigint event_id FK
        bigint question_id FK
        bigint author_user_id FK
    }
    TRAINING_FEEDBACK {
        bigint id PK
        bigint event_id FK
        bigint training_id FK
        bigint user_id FK
        text participant_role FK
        smallint rating
    }
    ATTENDANCE_SESSIONS {
        bigint id PK
        bigint event_id FK
        bigint training_id FK
        timestamptz opens_at
        timestamptz closes_at
        text status
    }
    ATTENDANCE_QR_TOKENS {
        bigint id PK
        bigint event_id FK
        bigint attendance_session_id FK
        timestamptz expires_at
        timestamptz revoked_at
    }
    ATTENDANCE_RECORDS {
        bigint id PK
        bigint event_id FK
        bigint attendance_session_id FK
        bigint participant_user_id FK
        text participant_role FK
        bigint qr_token_id FK
        text source
        text status
        bigint changed_by FK
    }
    ATTENDANCE_CHANGES {
        bigint id PK
        bigint attendance_record_id FK
        bigint changed_by FK
        text old_status
        text new_status
        timestamptz changed_at
    }
    RATE_CARDS {
        bigint id PK
        bigint event_id FK
        bigint training_id FK
        bigint user_id FK
        text role FK
        timestamptz valid_from
        timestamptz valid_until
        numeric hourly_amount
    }
    PAYOUTS {
        bigint id PK
        bigint event_id FK
        bigint training_instructor_id FK
        bigint user_id FK
        text role FK
        bigint rate_card_id FK
        integer approved_minutes
        numeric amount
        text status
        bigint approved_by FK
    }
    PAYOUT_ADJUSTMENTS {
        bigint id PK
        bigint event_id FK
        bigint payout_id FK
        integer minutes_delta
        numeric hourly_amount FK
        text currency FK
        numeric amount_delta
        bigint approved_by FK
        timestamptz approved_at
    }
    PAYOUT_PAYMENTS {
        bigint id PK
        bigint event_id FK
        bigint payout_id FK
        bigint adjustment_id FK
        numeric hourly_amount FK
        text currency FK
        bigint recorded_by FK
        timestamptz paid_at
    }
    TRAINING_INSTRUCTORS }o--|| TRAININGS : "event_id, training_id"
    TRAINING_MATERIALS }o--|| TRAININGS : "event_id, training_id"
    TRAINING_QUESTIONS }o--|| TRAININGS : "event_id, training_id"
    TRAINING_ANSWERS }o--|| TRAINING_QUESTIONS : "event_id, question_id"
    TRAINING_FEEDBACK }o--|| TRAININGS : "event_id, training_id"
    ATTENDANCE_SESSIONS }o--|| TRAININGS : "event_id, training_id"
    ATTENDANCE_QR_TOKENS }o--|| ATTENDANCE_SESSIONS : "event_id, attendance_session_id"
    ATTENDANCE_RECORDS }o--|| ATTENDANCE_SESSIONS : "event_id, attendance_session_id"
    ATTENDANCE_RECORDS }o--o| ATTENDANCE_QR_TOKENS : "event_id, attendance_session_id, qr_token_id"
    ATTENDANCE_CHANGES }o--|| ATTENDANCE_RECORDS : "attendance_record_id"
    RATE_CARDS }o--o| TRAININGS : "event_id, training_id"
    PAYOUTS }o--o| RATE_CARDS : "rate_card_id"
    PAYOUTS |o--|| TRAINING_INSTRUCTORS : "event_id, training_instructor_id, user_id, role"
    PAYOUT_ADJUSTMENTS }o--|| PAYOUTS : "event_id, payout_id, hourly_amount, currency"
    PAYOUT_PAYMENTS }o--|| PAYOUTS : "event_id, payout_id, hourly_amount, currency"
    PAYOUT_PAYMENTS |o--o| PAYOUT_ADJUSTMENTS : "payout_id, adjustment_id"
```

## 05 Game Jam

```mermaid
erDiagram
    CREATIVE_INPUTS {
        bigint id PK
        bigint event_id FK
        bigint user_id FK
        text participant_role FK
        text input_type
        integer position
    }
    TEAM_GENERATION_RUNS {
        bigint id PK
        bigint event_id FK
        bigint created_by FK
        text status
        jsonb rules_snapshot
        jsonb result_snapshot
    }
    TEAMS {
        bigint id PK
        bigint event_id FK
        bigint generation_run_id FK
        text slug
        bigint logo_file_id FK
        timestamptz archived_at
    }
    TEAM_MEMBERS {
        bigint id PK
        bigint event_id FK
        bigint team_id FK
        bigint user_id FK
        text participant_role FK
        text category FK
        timestamptz joined_at
        timestamptz left_at
        bigint changed_by FK
    }
    JAM_THEMES {
        bigint id PK
        bigint event_id FK
        timestamptz reveal_at
    }
    TEAM_TASKS {
        bigint id PK
        bigint event_id FK
        bigint team_id FK
        bigint assignee_user_id FK
        text status
    }
    DEVLOGS {
        bigint id PK
        bigint event_id FK
        bigint team_id FK
        bigint author_user_id FK
        timestamptz created_at
    }
    SUPPORT_REQUESTS {
        bigint id PK
        bigint event_id FK
        bigint team_id FK
        bigint opened_by FK
        bigint assigned_to FK
        text status
    }
    GAMES {
        bigint id PK
        bigint event_id FK
        bigint team_id FK
        text slug
        text status
    }
    GAME_VERSIONS {
        bigint id PK
        bigint event_id FK
        bigint game_id FK
        integer version_no
        bigint submitted_by FK
        timestamptz submitted_at
        boolean is_jury_submission
    }
    GAME_VERSION_ASSETS {
        bigint id PK
        bigint event_id FK
        bigint game_version_id FK
        bigint file_id FK
        text asset_type
        integer position
    }
    JUDGING_CRITERIA {
        bigint id PK
        bigint event_id FK
        numeric weight
    }
    JUDGE_ASSIGNMENTS {
        bigint id PK
        bigint event_id FK
        bigint game_id FK
        bigint judge_user_id FK
        text judge_role FK
        timestamptz revoked_at
    }
    EVALUATIONS {
        bigint id PK
        bigint event_id FK
        bigint game_id FK
        bigint game_version_id FK
        boolean requires_jury_submission FK
        bigint judge_user_id FK
        integer rubric_version FK
        bigint criterion_id FK
        numeric min_score FK
        numeric max_score FK
        numeric score
        text status
    }
    AWARDS {
        bigint id PK
        bigint event_id FK
        bigint game_id FK
        text award_key
        integer placement
    }
    PUBLIC_VOTES {
        bigint id PK
        bigint event_id FK
        bigint game_id FK
        bigint voter_user_id FK
        timestamptz created_at
    }
    TEAMS }o--o| TEAM_GENERATION_RUNS : "event_id, generation_run_id"
    TEAM_MEMBERS }o--|| TEAMS : "event_id, team_id"
    TEAM_TASKS }o--|| TEAMS : "event_id, team_id"
    DEVLOGS }o--|| TEAMS : "event_id, team_id"
    SUPPORT_REQUESTS }o--|| TEAMS : "event_id, team_id"
    GAMES |o--|| TEAMS : "event_id, team_id"
    GAME_VERSIONS }o--|| GAMES : "event_id, game_id"
    GAME_VERSION_ASSETS }o--|| GAME_VERSIONS : "event_id, game_version_id"
    JUDGE_ASSIGNMENTS }o--|| GAMES : "event_id, game_id"
    EVALUATIONS }o--|| JUDGE_ASSIGNMENTS : "event_id, game_id, judge_user_id, rubric_version"
    EVALUATIONS }o--|| GAME_VERSIONS : "event_id, game_id, game_version_id, requires_jury_submission"
    EVALUATIONS }o--|| JUDGING_CRITERIA : "event_id, rubric_version, criterion_id, min_score, max_score"
    AWARDS }o--|| GAMES : "event_id, game_id"
    PUBLIC_VOTES }o--|| GAMES : "event_id, game_id"
```

## 06 Diğer

```mermaid
erDiagram
    ANNOUNCEMENTS {
        bigint id PK
        bigint event_id FK
        bigint author_user_id FK
        text status
        timestamptz publish_at
    }
    NOTIFICATIONS {
        bigint id PK
        bigint event_id FK
        bigint user_id FK
        timestamptz read_at
    }
    EMAIL_TEMPLATES {
        bigint id PK
        bigint event_id FK
    }
    MEDIA_ALBUMS {
        bigint id PK
        bigint event_id FK
    }
    MEDIA_ITEMS {
        bigint id PK
        bigint event_id FK
        bigint album_id FK
        bigint file_id FK
        bigint uploaded_by FK
        text visibility
        text status
    }
    MEDIA_TAGS {
        bigint id PK
        bigint event_id FK
        bigint media_item_id FK
        bigint tagged_user_id FK
        bigint tagged_team_id FK
    }
    MEDIA_COMMENTS {
        bigint id PK
        bigint media_item_id FK
        bigint user_id FK
    }
    MEDIA_LIKES {
        bigint id PK
        bigint media_item_id FK
        bigint user_id FK
    }
    MEDIA_REPORTS {
        bigint id PK
        bigint media_item_id FK
        bigint reporter_user_id FK
        text status
        bigint reviewed_by FK
    }
    CERTIFICATE_TEMPLATES {
        bigint id PK
        bigint event_id FK
        integer version_no
        jsonb layout
        bigint background_file_id FK
    }
    CERTIFICATES {
        bigint id PK
        bigint event_id FK
        bigint recipient_user_id FK
        bigint template_id FK
        text certificate_type FK
        uuid serial_no
        uuid verification_code
        bigint pdf_file_id FK
        timestamptz revoked_at
        bigint revoked_by FK
    }
    BUDGETS {
        bigint id PK
        bigint event_id FK
        text currency
        numeric planned_amount
    }
    BUDGET_ENTRIES {
        bigint id PK
        bigint event_id FK
        bigint budget_id FK
        bigint payout_payment_id FK
        bigint created_by FK
        text direction
        numeric amount
    }
    INVENTORY_ITEMS {
        bigint id PK
        bigint event_id FK
        text item_code
        integer total_quantity
    }
    INVENTORY_ALLOCATIONS {
        bigint id PK
        bigint event_id FK
        bigint item_id FK
        bigint team_id FK
        integer quantity
        timestamptz returned_at
    }
    MEAL_PLANS {
        bigint id PK
        bigint event_id FK
        timestamptz service_at
        integer headcount
    }
    ORGANIZER_TASKS {
        bigint id PK
        bigint event_id FK
        bigint assignee_user_id FK
        text organizer_role FK
        text status
        timestamptz due_at
    }
    MEDIA_ITEMS }o--o| MEDIA_ALBUMS : "event_id, album_id"
    MEDIA_TAGS }o--|| MEDIA_ITEMS : "event_id, media_item_id"
    MEDIA_COMMENTS }o--|| MEDIA_ITEMS : "media_item_id"
    MEDIA_LIKES }o--|| MEDIA_ITEMS : "media_item_id"
    MEDIA_REPORTS }o--|| MEDIA_ITEMS : "media_item_id"
    CERTIFICATES }o--|| CERTIFICATE_TEMPLATES : "event_id, template_id, certificate_type"
    BUDGET_ENTRIES }o--|| BUDGETS : "event_id, budget_id"
    INVENTORY_ALLOCATIONS }o--|| INVENTORY_ITEMS : "event_id, item_id"
```
