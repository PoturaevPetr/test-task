INSERT INTO departments (name) VALUES
    ('Отдел продаж'),
    ('Отдел разработки'),
    ('HR отдел'),
    ('IT отдел'),
    ('Финансовый отдел')
ON CONFLICT (name) DO NOTHING;

INSERT INTO employees (name, position, department_id)
SELECT 'Иванов Иван Иванович', 'Менеджер', id FROM departments WHERE name = 'Отдел продаж'
UNION ALL
SELECT 'Петрова Анна Сергеевна', 'Разработчик', id FROM departments WHERE name = 'Отдел разработки'
UNION ALL
SELECT 'Сидоров Алексей Петрович', 'HR-специалист', id FROM departments WHERE name = 'HR отдел'
UNION ALL
SELECT 'Козлова Мария Дмитриевна', 'Бухгалтер', id FROM departments WHERE name = 'Финансовый отдел'
UNION ALL
SELECT 'Новиков Дмитрий Андреевич', 'Тимлид', id FROM departments WHERE name = 'Отдел разработки';
