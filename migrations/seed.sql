INSERT INTO rooms (id, name, description, capacity)
VALUES
('019d2495-fa58-7b4a-a3a2-7167f64cb8f3', 'Переговорная А31', 'Прекрасные виды на Москву', 50),
('019d2495-fa76-7d23-9367-b13b839ab8f2', 'Солокомната для лютовго воркинга', 'Только 1 человек', 1)
ON CONFLICT (id) DO NOTHING;

INSERT INTO schedules (id, room_id, days_of_week, start_time, end_time)
VALUES
(gen_random_uuid(), '019d2495-fa58-7b4a-a3a2-7167f64cb8f3', '{1,2,4,5}', '09:00', '18:00'),
(gen_random_uuid(), '019d2495-fa76-7d23-9367-b13b839ab8f2', '{1,2,3,4,6,7}', '07:00', '20:00')
ON CONFLICT (room_id) DO NOTHING;
