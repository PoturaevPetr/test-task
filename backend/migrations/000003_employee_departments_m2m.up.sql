CREATE TABLE employee_departments (
    employee_id   INT NOT NULL REFERENCES employees(id) ON DELETE CASCADE,
    department_id INT NOT NULL REFERENCES departments(id) ON DELETE CASCADE,
    PRIMARY KEY (employee_id, department_id)
);

INSERT INTO employee_departments (employee_id, department_id)
SELECT id, department_id FROM employees WHERE department_id IS NOT NULL;

ALTER TABLE employees DROP COLUMN department_id;

-- Демо: Иванов в двух отделах (продажи + HR)
INSERT INTO employee_departments (employee_id, department_id)
SELECT e.id, d.id
FROM employees e, departments d
WHERE e.name = 'Иванов Иван Иванович' AND d.name = 'HR отдел'
ON CONFLICT DO NOTHING;
