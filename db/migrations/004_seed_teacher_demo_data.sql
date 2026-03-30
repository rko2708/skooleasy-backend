INSERT INTO schools (id, code, name)
VALUES ('11111111-1111-1111-1111-111111111111', 'school-skool-easy', 'SkoolEasy Public School')
ON CONFLICT (id) DO NOTHING;

INSERT INTO teachers (id, school_id, email, full_name, role, department, homeroom_label, password_hash)
VALUES (
  '22222222-2222-2222-2222-222222222222',
  '11111111-1111-1111-1111-111111111111',
  'ananya.mehta@skooleasy.school',
  'Ananya Mehta',
  'Class Teacher',
  'Mathematics',
  'Grade 7-B',
  '$2a$10$jIAHgzaWWgYzjqMQXosgm.o7ElaL1ykda5g4dpTu7Do6Uj0odkvqG'
)
ON CONFLICT (school_id, email) DO NOTHING;

INSERT INTO classes (id, school_id, label, section, class_teacher_id, strength)
VALUES
  ('33333333-3333-3333-3333-333333333331', '11111111-1111-1111-1111-111111111111', 'Grade 7-B', 'B', '22222222-2222-2222-2222-222222222222', 3),
  ('33333333-3333-3333-3333-333333333332', '11111111-1111-1111-1111-111111111111', 'Grade 8-A', 'A', NULL, 2)
ON CONFLICT (school_id, label, section) DO NOTHING;

INSERT INTO students (id, school_id, class_id, roll_number, full_name)
VALUES
  ('44444444-4444-4444-4444-444444444441', '11111111-1111-1111-1111-111111111111', '33333333-3333-3333-3333-333333333331', '07B-01', 'Riya Sharma'),
  ('44444444-4444-4444-4444-444444444442', '11111111-1111-1111-1111-111111111111', '33333333-3333-3333-3333-333333333331', '07B-02', 'Kabir Verma'),
  ('44444444-4444-4444-4444-444444444443', '11111111-1111-1111-1111-111111111111', '33333333-3333-3333-3333-333333333331', '07B-03', 'Siya Nair'),
  ('44444444-4444-4444-4444-444444444444', '11111111-1111-1111-1111-111111111111', '33333333-3333-3333-3333-333333333332', '08A-01', 'Aarav Patel'),
  ('44444444-4444-4444-4444-444444444445', '11111111-1111-1111-1111-111111111111', '33333333-3333-3333-3333-333333333332', '08A-02', 'Prisha Iyer')
ON CONFLICT (class_id, roll_number) DO NOTHING;

INSERT INTO timetable_entries (id, teacher_id, class_id, subject_name, room_label, weekday, starts_at, ends_at, status)
VALUES
  ('55555555-5555-5555-5555-555555555551', '22222222-2222-2222-2222-222222222222', '33333333-3333-3333-3333-333333333331', 'Mathematics', 'Room 204', 2, '08:30', '09:15', 'completed'),
  ('55555555-5555-5555-5555-555555555552', '22222222-2222-2222-2222-222222222222', '33333333-3333-3333-3333-333333333332', 'Mathematics', 'Room 207', 2, '09:20', '10:05', 'up-next')
ON CONFLICT DO NOTHING;

INSERT INTO attendance_sessions (id, class_id, teacher_id, mode, subject_name, session_label, attendance_date, cutoff_label, teacher_note, status)
VALUES
  ('66666666-6666-6666-6666-666666666661', '33333333-3333-3333-3333-333333333331', '22222222-2222-2222-2222-222222222222', 'Daily', 'Homeroom', 'Tuesday · Morning attendance', CURRENT_DATE, 'Submit by 10:15 AM', 'Class teacher should verify leave notes before final save.', 'pending'),
  ('66666666-6666-6666-6666-666666666662', '33333333-3333-3333-3333-333333333332', '22222222-2222-2222-2222-222222222222', 'Period', 'Mathematics', 'Tuesday · Period 2', CURRENT_DATE, 'Submit by 09:30 AM', 'Period attendance should be locked once the bell changes.', 'pending')
ON CONFLICT DO NOTHING;

INSERT INTO attendance_records (session_id, student_id, status)
VALUES
  ('66666666-6666-6666-6666-666666666661', '44444444-4444-4444-4444-444444444441', 'Present'),
  ('66666666-6666-6666-6666-666666666661', '44444444-4444-4444-4444-444444444442', 'Absent'),
  ('66666666-6666-6666-6666-666666666661', '44444444-4444-4444-4444-444444444443', 'Late'),
  ('66666666-6666-6666-6666-666666666662', '44444444-4444-4444-4444-444444444444', 'Present'),
  ('66666666-6666-6666-6666-666666666662', '44444444-4444-4444-4444-444444444445', 'Late')
ON CONFLICT (session_id, student_id) DO NOTHING;

INSERT INTO assignments (id, teacher_id, class_id, subject_name, title, instructions, due_label, attachment_label, status)
VALUES
  ('77777777-7777-7777-7777-777777777771', '22222222-2222-2222-2222-222222222222', '33333333-3333-3333-3333-333333333331', 'Mathematics', 'Fractions practice sheet', 'Complete questions 1 to 12 and upload a PDF or clear notebook images.', 'Due today, 4:00 PM', 'worksheet-fractions-set-3.pdf', 'review'),
  ('77777777-7777-7777-7777-777777777772', '22222222-2222-2222-2222-222222222222', '33333333-3333-3333-3333-333333333332', 'Mathematics', 'Linear equations quiz prep', 'Prepare a short worksheet with mixed-difficulty problems before publishing.', 'Schedule for tomorrow', 'No attachment yet', 'draft')
ON CONFLICT DO NOTHING;

INSERT INTO assignment_submissions (id, assignment_id, student_id, attachment_label, submitted_at, review_status, score_label)
VALUES
  ('88888888-8888-8888-8888-888888888881', '77777777-7777-7777-7777-777777777771', '44444444-4444-4444-4444-444444444441', 'riya-fractions.pdf', NOW() - INTERVAL '3 hours', 'Reviewed', '8 / 10'),
  ('88888888-8888-8888-8888-888888888882', '77777777-7777-7777-7777-777777777771', '44444444-4444-4444-4444-444444444442', 'kabir-fractions.pdf', NOW() - INTERVAL '2 hours', 'Pending Review', 'Not graded'),
  ('88888888-8888-8888-8888-888888888883', '77777777-7777-7777-7777-777777777771', '44444444-4444-4444-4444-444444444443', 'siya-fractions.pdf', NOW() - INTERVAL '1 hours', 'Needs Resubmission', 'Redo Q7 and Q9'),
  ('88888888-8888-8888-8888-888888888884', '77777777-7777-7777-7777-777777777772', '44444444-4444-4444-4444-444444444444', '', NULL, 'Pending Review', 'Not graded'),
  ('88888888-8888-8888-8888-888888888885', '77777777-7777-7777-7777-777777777772', '44444444-4444-4444-4444-444444444445', '', NULL, 'Pending Review', 'Not graded')
ON CONFLICT (assignment_id, student_id) DO NOTHING;
