package models

type Employee struct {
	ID            int      `json:"id"`
	Name          string   `json:"name"`
	Position      string   `json:"position"`
	Departments   []string `json:"departments"`
	DepartmentIDs []int    `json:"department_ids"`
}

type EmployeeInput struct {
	Name          string `json:"name" binding:"required,min=2,max=255"`
	Position      string `json:"position" binding:"required,min=2,max=255"`
	DepartmentIDs []int  `json:"department_ids" binding:"required,min=1,dive,gt=0"`
}
