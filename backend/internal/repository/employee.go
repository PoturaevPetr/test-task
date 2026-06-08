package repository

import (
	"context"
	"errors"
	"fmt"

	"hr-app/internal/models"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrEmployeeNotFound = errors.New("employee not found")
var ErrInvalidDepartment = errors.New("one or more departments not found")

type EmployeeRepository struct {
	pool *pgxpool.Pool
}

func NewEmployeeRepository(pool *pgxpool.Pool) *EmployeeRepository {
	return &EmployeeRepository{pool: pool}
}

func (r *EmployeeRepository) List(ctx context.Context) ([]models.Employee, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT e.id, e.name, e.position,
		       COALESCE(array_agg(d.name ORDER BY d.name) FILTER (WHERE d.id IS NOT NULL), '{}'),
		       COALESCE(array_agg(d.id ORDER BY d.name) FILTER (WHERE d.id IS NOT NULL), '{}')
		FROM employees e
		LEFT JOIN employee_departments ed ON ed.employee_id = e.id
		LEFT JOIN departments d ON d.id = ed.department_id
		GROUP BY e.id, e.name, e.position
		ORDER BY e.id
	`)
	if err != nil {
		return nil, fmt.Errorf("list employees: %w", err)
	}
	defer rows.Close()

	return scanEmployees(rows)
}

func (r *EmployeeRepository) GetByID(ctx context.Context, id int) (models.Employee, error) {
	row := r.pool.QueryRow(ctx, `
		SELECT e.id, e.name, e.position,
		       COALESCE(array_agg(d.name ORDER BY d.name) FILTER (WHERE d.id IS NOT NULL), '{}'),
		       COALESCE(array_agg(d.id ORDER BY d.name) FILTER (WHERE d.id IS NOT NULL), '{}')
		FROM employees e
		LEFT JOIN employee_departments ed ON ed.employee_id = e.id
		LEFT JOIN departments d ON d.id = ed.department_id
		WHERE e.id = $1
		GROUP BY e.id, e.name, e.position
	`, id)

	emp, err := scanEmployee(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return models.Employee{}, ErrEmployeeNotFound
		}
		return models.Employee{}, fmt.Errorf("get employee: %w", err)
	}
	return emp, nil
}

func (r *EmployeeRepository) Create(ctx context.Context, input models.EmployeeInput) (models.Employee, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return models.Employee{}, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	if err := validateDepartmentIDs(ctx, tx, input.DepartmentIDs); err != nil {
		return models.Employee{}, err
	}

	var emp models.Employee
	err = tx.QueryRow(ctx, `
		INSERT INTO employees (name, position)
		VALUES ($1, $2)
		RETURNING id, name, position
	`, input.Name, input.Position).Scan(&emp.ID, &emp.Name, &emp.Position)
	if err != nil {
		return models.Employee{}, fmt.Errorf("create employee: %w", err)
	}

	if err := setEmployeeDepartments(ctx, tx, emp.ID, input.DepartmentIDs); err != nil {
		return models.Employee{}, err
	}

	if err := tx.Commit(ctx); err != nil {
		return models.Employee{}, fmt.Errorf("commit tx: %w", err)
	}

	return r.GetByID(ctx, emp.ID)
}

func (r *EmployeeRepository) Update(ctx context.Context, id int, input models.EmployeeInput) (models.Employee, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return models.Employee{}, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	if err := validateDepartmentIDs(ctx, tx, input.DepartmentIDs); err != nil {
		return models.Employee{}, err
	}

	var emp models.Employee
	err = tx.QueryRow(ctx, `
		UPDATE employees
		SET name = $1, position = $2
		WHERE id = $3
		RETURNING id, name, position
	`, input.Name, input.Position, id).Scan(&emp.ID, &emp.Name, &emp.Position)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return models.Employee{}, ErrEmployeeNotFound
		}
		return models.Employee{}, fmt.Errorf("update employee: %w", err)
	}

	if _, err := tx.Exec(ctx, `DELETE FROM employee_departments WHERE employee_id = $1`, id); err != nil {
		return models.Employee{}, fmt.Errorf("clear employee departments: %w", err)
	}

	if err := setEmployeeDepartments(ctx, tx, id, input.DepartmentIDs); err != nil {
		return models.Employee{}, err
	}

	if err := tx.Commit(ctx); err != nil {
		return models.Employee{}, fmt.Errorf("commit tx: %w", err)
	}

	return r.GetByID(ctx, id)
}

func (r *EmployeeRepository) Delete(ctx context.Context, id int) error {
	tag, err := r.pool.Exec(ctx, `DELETE FROM employees WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("delete employee: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrEmployeeNotFound
	}
	return nil
}

func validateDepartmentIDs(ctx context.Context, tx pgx.Tx, ids []int) error {
	unique := uniqueInts(ids)
	var count int
	err := tx.QueryRow(ctx, `SELECT COUNT(*) FROM departments WHERE id = ANY($1)`, unique).Scan(&count)
	if err != nil {
		return fmt.Errorf("validate departments: %w", err)
	}
	if count != len(unique) {
		return ErrInvalidDepartment
	}
	return nil
}

func setEmployeeDepartments(ctx context.Context, tx pgx.Tx, employeeID int, departmentIDs []int) error {
	for _, depID := range uniqueInts(departmentIDs) {
		if _, err := tx.Exec(ctx, `
			INSERT INTO employee_departments (employee_id, department_id)
			VALUES ($1, $2)
		`, employeeID, depID); err != nil {
			return fmt.Errorf("link employee department: %w", err)
		}
	}
	return nil
}

func uniqueInts(ids []int) []int {
	seen := make(map[int]struct{}, len(ids))
	result := make([]int, 0, len(ids))
	for _, id := range ids {
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		result = append(result, id)
	}
	return result
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanEmployee(row rowScanner) (models.Employee, error) {
	var emp models.Employee
	if err := row.Scan(&emp.ID, &emp.Name, &emp.Position, &emp.Departments, &emp.DepartmentIDs); err != nil {
		return models.Employee{}, err
	}
	if emp.Departments == nil {
		emp.Departments = []string{}
	}
	if emp.DepartmentIDs == nil {
		emp.DepartmentIDs = []int{}
	}
	return emp, nil
}

func scanEmployees(rows pgx.Rows) ([]models.Employee, error) {
	var employees []models.Employee
	for rows.Next() {
		emp, err := scanEmployee(rows)
		if err != nil {
			return nil, fmt.Errorf("scan employee: %w", err)
		}
		employees = append(employees, emp)
	}
	if employees == nil {
		employees = []models.Employee{}
	}
	return employees, rows.Err()
}
