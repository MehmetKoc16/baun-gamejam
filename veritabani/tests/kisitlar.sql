-- Altı modül yüklendikten sonra hata sonrası yürütmesi açık bir SQL istemcisinde çalıştırın.
-- Her beklenen hatayı SQLSTATE ile karşılaştırın. Kurulum ve olumlu kontroller hata vermemelidir.
BEGIN;

CREATE TEMP TABLE test_ids (key text PRIMARY KEY, id bigint NOT NULL) ON COMMIT DROP;
CREATE FUNCTION pg_temp.f(k text) RETURNS bigint
LANGUAGE sql STABLE AS $$
  SELECT id FROM pg_temp.test_ids WHERE key = k
$$;

DO $$
DECLARE
  suffix text := gen_random_uuid()::text;
  t timestamptz := now();
  organizer bigint;
  person_a bigint;
  person_b bigint;
  first_student bigint;
  second_student bigint;
  active_event bigint;
  past_event bigint;
  theme bigint;
  other_theme bigint;
  form bigint;
  other_form bigint;
  other_field bigint;
  first_app bigint;
  second_app bigint;
  first_decision bigint;
  second_decision bigint;
  first_invitation bigint;
  second_invitation bigint;
  current_token bigint;
  expired_token bigint;
  training bigint;
  assignment bigint;
  attendance bigint;
  expired_qr bigint;
  rate bigint;
  payout bigint;
  adjustment bigint;
  team bigint;
  second_team bigint;
  game bigint;
  second_game bigint;
  version_one bigint;
  version_two bigint;
  expired_version bigint;
  criterion bigint;
  evaluation bigint;
  file_row bigint;
  certificate_template bigint;
  certificate bigint;
  active_certificate bigint;
  faculty bigint;
  department bigint;
BEGIN
  INSERT INTO users (email, display_name) VALUES ('organizer-' || suffix || '@example.invalid', 'Sentetik Yetkili') RETURNING id INTO organizer;
  INSERT INTO users (email, display_name) VALUES ('a-' || suffix || '@example.invalid', 'Sentetik A') RETURNING id INTO person_a;
  INSERT INTO users (email, display_name) VALUES ('b-' || suffix || '@example.invalid', 'Sentetik B') RETURNING id INTO person_b;
  INSERT INTO students (user_id, student_number, university_email)
  VALUES (person_a, 'A-' || suffix, 'a-' || suffix || '@students.example.invalid') RETURNING id INTO first_student;
  INSERT INTO students (user_id, student_number, university_email)
  VALUES (person_b, 'B-' || suffix, 'b-' || suffix || '@students.example.invalid') RETURNING id INTO second_student;

  INSERT INTO events (slug, name, event_year, visibility, application_opens_at, application_closes_at,
            training_starts_at, training_ends_at, jam_starts_at, submission_closes_at, results_publish_at)
  VALUES ('active-' || suffix, 'Sentetik Etkinlik', 2026, 'public', t - interval '5 days', t - interval '4 days',
      t - interval '3 days', t - interval '2 days', t - '1 day'::interval, t + '1 day'::interval, t + interval '2 days')
  RETURNING id INTO active_event;
  INSERT INTO events (slug, name, event_year, visibility, application_opens_at, application_closes_at,
            training_starts_at, training_ends_at, jam_starts_at, submission_closes_at, results_publish_at)
  VALUES ('past-' || suffix, 'Geçmiş Sentetik Etkinlik', 2025, 'public', t - interval '15 days', t - interval '14 days',
      t - interval '13 days', t - interval '12 days', t - interval '11 days', t - interval '10 days', t - interval '9 days')
  RETURNING id INTO past_event;

  INSERT INTO event_theme_versions (event_id, version_no, design)
  VALUES (active_event, 1, '{"color":"blue"}') RETURNING id INTO theme;
  INSERT INTO event_theme_versions (event_id, version_no, design)
  VALUES (past_event, 1, '{"color":"green"}') RETURNING id INTO other_theme;
  UPDATE events SET status = 'published', published_theme_version_id = theme WHERE id = active_event;
  UPDATE events SET status = 'published', published_theme_version_id = other_theme WHERE id = past_event;

  INSERT INTO event_memberships (event_id, user_id, role, public_name) VALUES
    (active_event, organizer, 'organizer', 'Sentetik Yetkili'), (active_event, organizer, 'instructor', 'Sentetik Yetkili'),
    (active_event, person_a, 'participant', 'Sentetik A'), (active_event, person_b, 'participant', 'Sentetik B'),
    (active_event, person_b, 'judge', 'Sentetik B'), (past_event, person_a, 'participant', 'Sentetik A'),
    (past_event, organizer, 'organizer', 'Sentetik Yetkili');
  INSERT INTO event_quotas (event_id, category, capacity) VALUES (active_event, 'designer', 1), (past_event, 'designer', 1);

  INSERT INTO application_form_versions (event_id, version_no) VALUES (active_event, 1) RETURNING id INTO form;
  INSERT INTO application_form_versions (event_id, version_no) VALUES (past_event, 1) RETURNING id INTO other_form;
  INSERT INTO application_form_fields (form_version_id, field_key, label, field_type, sort_order)
  VALUES (other_form, 'sample', 'Sentetik alan', 'text', 0) RETURNING id INTO other_field;
  INSERT INTO faculties (name) VALUES ('Sentetik Fakülte ' || suffix) RETURNING id INTO faculty;
  INSERT INTO departments (faculty_id, name) VALUES (faculty, 'Sentetik Bölüm') RETURNING id INTO department;

  INSERT INTO applications (event_id, student_id, form_version_id, category)
  VALUES (active_event, first_student, form, 'designer') RETURNING id INTO first_app;
  INSERT INTO applications (event_id, student_id, form_version_id, category)
  VALUES (active_event, second_student, form, 'designer') RETURNING id INTO second_app;
  INSERT INTO selection_decisions (event_id, application_id, organizer_user_id, outcome, reason)
  VALUES (active_event, first_app, organizer, 'selected', 'Sentetik seçim') RETURNING id INTO first_decision;
  INSERT INTO selection_decisions (event_id, application_id, organizer_user_id, outcome, reason)
  VALUES (active_event, second_app, organizer, 'selected', 'Sentetik seçim') RETURNING id INTO second_decision;
  INSERT INTO invitations (event_id, application_id, category, decision_id, expires_at)
  VALUES (active_event, first_app, 'designer', first_decision, t + '1 day'::interval) RETURNING id INTO first_invitation;
  INSERT INTO invitations (event_id, application_id, category, decision_id, expires_at)
  VALUES (active_event, second_app, 'designer', second_decision, t + '1 day'::interval) RETURNING id INTO second_invitation;
  UPDATE invitations SET status = 'confirmed' WHERE id = first_invitation;

  INSERT INTO auth_tokens (user_id, token_digest, purpose, created_at, expires_at)
  VALUES (person_a, sha256(convert_to(suffix || 'current', 'UTF8')), 'temporary_password', t - interval '1 hour', t + '1 day'::interval)
  RETURNING id INTO current_token;
  UPDATE auth_tokens SET used_at = clock_timestamp() WHERE id = current_token;
  INSERT INTO auth_tokens (user_id, token_digest, purpose, created_at, expires_at)
  VALUES (person_a, sha256(convert_to(suffix || 'expired', 'UTF8')), 'activation', t - interval '2 hours', t - interval '1 hour')
  RETURNING id INTO expired_token;

  INSERT INTO trainings (event_id, title, starts_at, ends_at, planned_minutes)
  VALUES (active_event, 'Sentetik eğitim', t - interval '3 days', t - interval '3 days' + interval '1 hour', 60)
  RETURNING id INTO training;
  INSERT INTO training_instructors (event_id, training_id, user_id, role)
  VALUES (active_event, training, organizer, 'instructor') RETURNING id INTO assignment;
  INSERT INTO attendance_sessions (event_id, training_id, opens_at, closes_at)
  VALUES (active_event, training, t - '1 day'::interval, t + '1 day'::interval) RETURNING id INTO attendance;
  INSERT INTO attendance_qr_tokens (event_id, attendance_session_id, token_digest, issued_at, expires_at)
  VALUES (active_event, attendance, sha256(convert_to(suffix || 'qr', 'UTF8')), t - interval '2 hours', t - interval '1 hour')
  RETURNING id INTO expired_qr;
  INSERT INTO attendance_records (event_id, attendance_session_id, participant_user_id, source, status, changed_by)
  VALUES (active_event, attendance, person_a, 'manual', 'present', organizer);
  UPDATE attendance_records SET status = 'late', change_reason = 'Sentetik düzeltme'
  WHERE attendance_session_id = attendance AND participant_user_id = person_a;

  INSERT INTO rate_cards (event_id, training_id, user_id, role, valid_from, hourly_amount, currency)
  VALUES (active_event, training, organizer, 'instructor', t - interval '5 days', 120, 'TRY') RETURNING id INTO rate;
  INSERT INTO payouts (event_id, training_instructor_id, user_id, role, rate_card_id, performed_at, actual_minutes)
  VALUES (active_event, assignment, organizer, 'instructor', rate, t - interval '3 days', 90) RETURNING id INTO payout;
  UPDATE payouts SET status = 'approved', approved_by = organizer WHERE id = payout;
  UPDATE rate_cards SET hourly_amount = 300 WHERE id = rate;
  INSERT INTO payout_adjustments (event_id, payout_id, minutes_delta, hourly_amount, currency, reason, approved_by)
  VALUES (active_event, payout, -15, 120, 'TRY', 'Sentetik süre düzeltmesi', organizer) RETURNING id INTO adjustment;
  INSERT INTO payout_payments (event_id, payout_id, hourly_amount, currency, recorded_by, paid_at, description)
  VALUES (active_event, payout, 120, 'TRY', organizer, t, 'Sentetik ödeme');

  INSERT INTO teams (event_id, slug, name) VALUES (active_event, 'one', 'Bir') RETURNING id INTO team;
  INSERT INTO teams (event_id, slug, name) VALUES (active_event, 'two', 'İki') RETURNING id INTO second_team;
  INSERT INTO team_members (event_id, team_id, user_id, category, changed_by)
  VALUES (active_event, team, person_a, 'designer', organizer);
  INSERT INTO games (event_id, team_id, slug) VALUES (active_event, team, 'one') RETURNING id INTO game;
  INSERT INTO games (event_id, team_id, slug) VALUES (active_event, second_team, 'two') RETURNING id INTO second_game;
  INSERT INTO game_versions (event_id, game_id, version_no, title)
  VALUES (active_event, game, 1, 'Oyun V1') RETURNING id INTO version_one;
  INSERT INTO game_versions (event_id, game_id, version_no, title)
  VALUES (active_event, game, 2, 'Oyun V2') RETURNING id INTO version_two;
  UPDATE game_versions SET submitted_at = t, submitted_by = person_a WHERE id IN (version_one, version_two);
  UPDATE game_versions SET is_jury_submission = true WHERE id = version_one;
  INSERT INTO game_versions (event_id, game_id, version_no, title)
  VALUES (active_event, game, 3, 'Geç teslim denemesi') RETURNING id INTO expired_version;
  UPDATE events SET submission_closes_at = t - interval '1 hour' WHERE id = active_event;

  INSERT INTO judging_criteria (event_id, rubric_version, criterion_key, label, max_score, weight)
  VALUES (active_event, 1, 'play', 'Oynanış', 10, 100) RETURNING id INTO criterion;
  INSERT INTO judge_assignments (event_id, game_id, judge_user_id, rubric_version)
  VALUES (active_event, game, person_b, 1);
  INSERT INTO evaluations (event_id, game_id, game_version_id, judge_user_id, rubric_version,
              criterion_id, min_score, max_score, score, status, approved_at)
  VALUES (active_event, game, version_one, person_b, 1, criterion, 0, 10, 7, 'approved', t)
  RETURNING id INTO evaluation;
  INSERT INTO public_votes (event_id, game_id, voter_user_id) VALUES (active_event, game, person_a);
  INSERT INTO jam_themes (event_id, title, description, reveal_at)
  VALUES (active_event, 'Gizli Sentetik Tema', 'Sentetik tema', t + '1 day'::interval);

  INSERT INTO files (event_id, owner_user_id, storage_key, visibility, mime_type, size_bytes, sha256, scan_status)
  VALUES (active_event, organizer, 'test/' || suffix, 'private', 'application/pdf', 1,
      sha256(convert_to(suffix, 'UTF8')), 'clean') RETURNING id INTO file_row;
  INSERT INTO certificate_templates (event_id, certificate_type, version_no, layout)
  VALUES (active_event, 'instructor', 1, '{}') RETURNING id INTO certificate_template;
  INSERT INTO certificates (event_id, recipient_user_id, template_id, certificate_type, recipient_name, event_name, title, pdf_file_id)
  VALUES (active_event, organizer, certificate_template, 'instructor', 'Sentetik Yetkili', 'Sentetik Etkinlik', 'Eğitmen Belgesi', file_row)
  RETURNING id INTO certificate;
  UPDATE certificates SET revoked_at = t, revoked_by = organizer, revocation_reason = 'Sentetik iptal'
  WHERE id = certificate;
  INSERT INTO certificates (event_id, recipient_user_id, template_id, certificate_type, recipient_name, event_name, title, pdf_file_id)
  VALUES (active_event, organizer, certificate_template, 'instructor', 'Sentetik Yetkili', 'Sentetik Etkinlik', 'Eğitmen Belgesi', file_row)
  RETURNING id INTO active_certificate;
  UPDATE events SET status = 'archived' WHERE id = past_event;

  INSERT INTO test_ids (key, id) VALUES
    ('organizer', organizer), ('a', person_a), ('b', person_b), ('student_a', first_student),
    ('event', active_event), ('past_event', past_event), ('theme', theme), ('past_theme', other_theme),
    ('form', form), ('other_field', other_field), ('app', first_app), ('app_b', second_app),
    ('decision', first_decision), ('invitation_b', second_invitation), ('token', current_token), ('expired_token', expired_token),
    ('attendance', attendance), ('qr', expired_qr), ('payout', payout), ('adjustment', adjustment),
    ('team_b', second_team), ('game', game), ('game_b', second_game), ('version', version_one),
    ('version_b', version_two), ('late_version', expired_version), ('criterion', criterion), ('evaluation', evaluation),
    ('file', file_row), ('template', certificate_template), ('certificate', certificate), ('active_certificate', active_certificate),
    ('faculty', faculty), ('department', department);
END;
$$;

SAVEPOINT s01;
-- BEKLENEN: hata (unique_violation). Test 01 · aynı etkinlikte aynı öğrenci.
INSERT INTO applications (event_id, student_id, form_version_id, category)
VALUES (pg_temp.f('event'), pg_temp.f('student_a'), pg_temp.f('form'), 'designer');
ROLLBACK TO SAVEPOINT s01;

SAVEPOINT s02;
-- BEKLENEN: hata (check_violation). Test 02 · dolu kontenjanı doğrudan aşma.
UPDATE event_quotas SET accepted_count = capacity + 1 WHERE event_id = pg_temp.f('event');
ROLLBACK TO SAVEPOINT s02;

SAVEPOINT s03;
-- BEKLENEN: hata (check_violation). Test 02 · tek koltuk doluyken davet onayı.
UPDATE invitations SET status = 'confirmed' WHERE id = pg_temp.f('invitation_b');
ROLLBACK TO SAVEPOINT s03;

SAVEPOINT s04;
-- BEKLENEN: hata (unique_violation). Test 02 · başvuruya ikinci etkin davet.
INSERT INTO invitations (event_id, application_id, category, decision_id, expires_at)
VALUES (pg_temp.f('event'), pg_temp.f('app'), 'designer', pg_temp.f('decision'), now() + '1 day'::interval);
ROLLBACK TO SAVEPOINT s04;

SAVEPOINT s05;
-- BEKLENEN: hata (check_violation). Test 05 · kullanılmış kimlik bilgisini yeniden açma.
UPDATE auth_tokens SET used_at = NULL WHERE id = pg_temp.f('token');
ROLLBACK TO SAVEPOINT s05;

SAVEPOINT s06;
-- BEKLENEN: hata (check_violation). Test 05 · süresi dolmuş kimlik bilgisini tüketme.
UPDATE auth_tokens SET used_at = clock_timestamp() WHERE id = pg_temp.f('expired_token');
ROLLBACK TO SAVEPOINT s06;

SAVEPOINT s07;
-- BEKLENEN: hata (check_violation). Test 08 · süresi dolmuş yoklama QR kodu.
INSERT INTO attendance_records (event_id, attendance_session_id, participant_user_id, source, status, qr_token_id, changed_by)
VALUES (pg_temp.f('event'), pg_temp.f('attendance'), pg_temp.f('b'), 'qr', 'present', pg_temp.f('qr'), pg_temp.f('b'));
ROLLBACK TO SAVEPOINT s07;

SAVEPOINT s08;
-- BEKLENEN: hata (unique_violation). Test 09 · aynı oturumda ikinci yoklama.
INSERT INTO attendance_records (event_id, attendance_session_id, participant_user_id, source, status, changed_by)
VALUES (pg_temp.f('event'), pg_temp.f('attendance'), pg_temp.f('a'), 'manual', 'present', pg_temp.f('organizer'));
ROLLBACK TO SAVEPOINT s08;

SAVEPOINT s09;
-- BEKLENEN: hata (check_violation). Test 09 · gerekçesiz yoklama düzeltmesi.
UPDATE attendance_records SET status = 'present', change_reason = NULL WHERE attendance_session_id = pg_temp.f('attendance');
ROLLBACK TO SAVEPOINT s09;

SAVEPOINT s10;
-- BEKLENEN: hata (unique_violation). Test 10/12 · kişiye etkinlikte ikinci aktif takım.
INSERT INTO team_members (event_id, team_id, user_id, category, changed_by)
VALUES (pg_temp.f('event'), pg_temp.f('team_b'), pg_temp.f('a'), 'designer', pg_temp.f('organizer'));
ROLLBACK TO SAVEPOINT s10;

SAVEPOINT s11;
-- BEKLENEN: hata (check_violation). Test 13 · son tarihten sonra teslim.
UPDATE game_versions SET submitted_at = now(), submitted_by = pg_temp.f('a') WHERE id = pg_temp.f('late_version');
ROLLBACK TO SAVEPOINT s11;

SAVEPOINT s12;
-- BEKLENEN: hata (unique_violation). Test 13 · ikinci jüri sürümü.
UPDATE game_versions SET is_jury_submission = true WHERE id = pg_temp.f('version_b');
ROLLBACK TO SAVEPOINT s12;

SAVEPOINT s13;
-- BEKLENEN: hata (check_violation). Test 13 · teslim edilen içeriği değiştirme.
UPDATE game_versions SET title = 'Farklı' WHERE id = pg_temp.f('version');
ROLLBACK TO SAVEPOINT s13;

SAVEPOINT s14;
-- BEKLENEN: hata (unique_violation). Test 14 · jüri, oyun, kriter üçlüsüne ikinci puan.
INSERT INTO evaluations (event_id, game_id, game_version_id, judge_user_id, rubric_version, criterion_id, min_score, max_score, score)
VALUES (pg_temp.f('event'), pg_temp.f('game'), pg_temp.f('version'), pg_temp.f('b'), 1, pg_temp.f('criterion'), 0, 10, 5);
ROLLBACK TO SAVEPOINT s14;

SAVEPOINT s15;
-- BEKLENEN: hata (check_violation). Test 14 · onaylanmış puanı değiştirme.
UPDATE evaluations SET score = 8 WHERE id = pg_temp.f('evaluation');
ROLLBACK TO SAVEPOINT s15;

SAVEPOINT s16;
-- BEKLENEN: hata (foreign_key_violation). Test 14 · oyuna atanmamış kişi adına puan.
INSERT INTO evaluations (event_id, game_id, game_version_id, judge_user_id, rubric_version, criterion_id, min_score, max_score, score)
VALUES (pg_temp.f('event'), pg_temp.f('game'), pg_temp.f('version'), pg_temp.f('a'), 1, pg_temp.f('criterion'), 0, 10, 5);
ROLLBACK TO SAVEPOINT s16;

SAVEPOINT s17;
-- BEKLENEN: hata (check_violation). Test 15 · yüzde 100'ü aşan tek kriter ağırlığı.
INSERT INTO judging_criteria (event_id, rubric_version, criterion_key, label, max_score, weight)
VALUES (pg_temp.f('event'), 1, 'art', 'Görsel', 10, 101);
ROLLBACK TO SAVEPOINT s17;

SAVEPOINT s18;
-- BEKLENEN: hata (check_violation). Test 15 · aralık dışı jüri puanı.
INSERT INTO evaluations (event_id, game_id, game_version_id, judge_user_id, rubric_version, criterion_id, min_score, max_score, score)
VALUES (pg_temp.f('event'), pg_temp.f('game'), pg_temp.f('version'), pg_temp.f('b'), 1, pg_temp.f('criterion'), 0, 10, 11);
ROLLBACK TO SAVEPOINT s18;

SAVEPOINT s19;
-- BEKLENEN: hata (check_violation). Test 15 · sıfır başvuru kriter ağırlığı.
INSERT INTO evaluation_criteria (event_id, rubric_version, criterion_key, label, max_score, weight)
VALUES (pg_temp.f('event'), 1, 'portfolio', 'Portfolyo', 10, 0);
ROLLBACK TO SAVEPOINT s19;

SAVEPOINT s20;
-- BEKLENEN: hata (check_violation). Test 16 · onaylı hakedişin süresini değiştirme.
UPDATE payouts SET actual_minutes = 200 WHERE id = pg_temp.f('payout');
ROLLBACK TO SAVEPOINT s20;

SAVEPOINT s21;
-- BEKLENEN: hata (check_violation). Test 17 · süre düzeltmesinin gerekçesini değiştirme.
UPDATE payout_adjustments SET reason = 'Geriye dönük değişiklik' WHERE id = pg_temp.f('adjustment');
ROLLBACK TO SAVEPOINT s21;

SAVEPOINT s22;
-- BEKLENEN: hata (foreign_key_violation). Test 17 · düzeltmede kayıttan farklı tarife.
INSERT INTO payout_adjustments (event_id, payout_id, minutes_delta, hourly_amount, currency, reason, approved_by)
VALUES (pg_temp.f('event'), pg_temp.f('payout'), 5, 300, 'TRY', 'Sentetik', pg_temp.f('organizer'));
ROLLBACK TO SAVEPOINT s22;

SAVEPOINT s23;
-- BEKLENEN: hata (check_violation). Test 19 · tarama bitmeden dosyayı herkese açma.
UPDATE files SET visibility = 'public', scan_status = 'pending' WHERE id = pg_temp.f('file');
ROLLBACK TO SAVEPOINT s23;

SAVEPOINT s24;
-- BEKLENEN: hata (check_violation). Test 19 · 10 MB üstündeki transkript bilgisi.
INSERT INTO application_private_details (
  event_id, application_id, full_name, phone, university_email, student_number, faculty_id, department_id,
  faculty_name, department_name, class_year, grade_average, transcript_file_id, transcript_size_bytes
) VALUES (pg_temp.f('event'), pg_temp.f('app'), 'Sentetik A', '000', 'a@example.invalid', 'SYNTHETIC',
     pg_temp.f('faculty'), pg_temp.f('department'), 'Sentetik Fakülte', 'Sentetik Bölüm', 2, 3, pg_temp.f('file'), 10000001);
ROLLBACK TO SAVEPOINT s24;

SAVEPOINT s25;
-- BEKLENEN: hata (check_violation). Test 20 · arşivdeki tema sürümünün içeriğini değiştirme.
UPDATE event_theme_versions SET design = '{}' WHERE id = pg_temp.f('past_theme');
ROLLBACK TO SAVEPOINT s25;

SAVEPOINT s26;
-- BEKLENEN: hata (foreign_key_violation). Test 20 · başka etkinliğin tema sürümünü seçme.
UPDATE events SET published_theme_version_id = pg_temp.f('past_theme') WHERE id = pg_temp.f('event');
ROLLBACK TO SAVEPOINT s26;

SAVEPOINT s27;
-- BEKLENEN: hata (check_violation). Test 20 · arşivdeki etkinliğin yayın işaretçisini değiştirme.
UPDATE events SET published_theme_version_id = pg_temp.f('theme') WHERE id = pg_temp.f('past_event');
ROLLBACK TO SAVEPOINT s27;

SAVEPOINT s28;
-- BEKLENEN: hata (check_violation). Test 22 · iptal edilen belgeyi yeniden geçerli yapma.
UPDATE certificates SET revoked_at = NULL, revoked_by = NULL, revocation_reason = NULL WHERE id = pg_temp.f('certificate');
ROLLBACK TO SAVEPOINT s28;

SAVEPOINT s29;
-- BEKLENEN: hata (unique_violation). Test 22 · aynı belge numarasını başka belgeye verme.
INSERT INTO certificates (event_id, recipient_user_id, template_id, certificate_type, serial_no,
             recipient_name, event_name, title, pdf_file_id)
SELECT event_id, recipient_user_id, template_id, certificate_type, serial_no,
   recipient_name, event_name, 'Başka Belge', pdf_file_id
FROM certificates WHERE id = pg_temp.f('active_certificate');
ROLLBACK TO SAVEPOINT s29;

SAVEPOINT s30;
-- BEKLENEN: hata (unique_violation). Test 24 · oy verenin aynı etkinlikte ikinci oyu.
INSERT INTO public_votes (event_id, game_id, voter_user_id)
VALUES (pg_temp.f('event'), pg_temp.f('game_b'), pg_temp.f('a'));
ROLLBACK TO SAVEPOINT s30;

SAVEPOINT s31;
-- BEKLENEN: hata (foreign_key_violation). Test Ek · başka sürümdeki form alanına yanıt.
INSERT INTO application_answers (application_id, form_version_id, field_id, value)
VALUES (pg_temp.f('app'), pg_temp.f('form'), pg_temp.f('other_field'), '"sentetik"');
ROLLBACK TO SAVEPOINT s31;

SAVEPOINT s32;
INSERT INTO audit_logs (event_id, actor_user_id, action, resource_type)
VALUES (pg_temp.f('event'), pg_temp.f('organizer'), 'sentetik', 'test');
-- BEKLENEN: hata (check_violation). Test Ek · denetim geçmişini güncelleme.
UPDATE audit_logs SET action = 'farklı' WHERE event_id = pg_temp.f('event');
ROLLBACK TO SAVEPOINT s32;

-- Olumlu kontrollerde herhangi bir hata testin başarısız olduğunu gösterir.
DO $$
BEGIN
  IF (SELECT accepted_count FROM event_quotas WHERE event_id = pg_temp.f('event')) IS DISTINCT FROM 1
   OR (SELECT status FROM invitations WHERE id = pg_temp.f('invitation_b')) IS DISTINCT FROM 'pending' THEN
    RAISE EXCEPTION 'Başarısız onaydan sonra kota veya davet değişti';
  END IF;
  IF EXISTS (SELECT 1 FROM revealed_jam_themes WHERE event_id = pg_temp.f('event')) THEN
    RAISE EXCEPTION 'Tema erken göründü';
  END IF;
  IF (SELECT amount FROM payouts WHERE id = pg_temp.f('payout')) IS DISTINCT FROM 180::numeric
   OR (SELECT amount_delta FROM payout_adjustments WHERE id = pg_temp.f('adjustment')) IS DISTINCT FROM -30::numeric
   OR (SELECT status FROM payout_statuses WHERE payout_id = pg_temp.f('payout')) IS DISTINCT FROM 'paid' THEN
    RAISE EXCEPTION 'Tarife değişikliği, düzeltme veya ödeme geçmişi hatalı';
  END IF;
  IF NOT EXISTS (
    SELECT 1 FROM attendance_changes c JOIN attendance_records r ON r.id = c.attendance_record_id
    WHERE r.attendance_session_id = pg_temp.f('attendance') AND c.old_status = 'present' AND c.new_status = 'late'
  ) THEN
    RAISE EXCEPTION 'Yoklama düzeltmesi geçmişe yazılmadı';
  END IF;
  IF EXISTS (
    SELECT 1 FROM valid_certificates v JOIN certificates c USING (verification_code)
    WHERE c.id = pg_temp.f('certificate')
  ) OR NOT EXISTS (
    SELECT 1 FROM valid_certificates v JOIN certificates c USING (verification_code)
    WHERE c.id = pg_temp.f('active_certificate')
  ) THEN
    RAISE EXCEPTION 'Belgenin doğrulama durumu hatalı';
  END IF;
  IF NOT EXISTS (
    SELECT 1 FROM public_archived_events e
    JOIN event_theme_versions t ON t.event_id = e.id AND t.id = e.published_theme_version_id
    WHERE e.id = pg_temp.f('past_event') AND t.design->>'color' = 'green'
  ) THEN
    RAISE EXCEPTION 'Arşivin yayın teması korunmadı';
  END IF;
END;
$$;

ROLLBACK;
