export interface Employee {
  id: number
  name: string
  position: string
  departments: string[]
  department_ids: number[]
}

export interface EmployeeInput {
  name: string
  position: string
  department_ids: number[]
}

export interface Department {
  id: number
  name: string
  employees?: Employee[]
}

export interface DepartmentInput {
  name: string
}

export type TabId = 'employees' | 'departments'
