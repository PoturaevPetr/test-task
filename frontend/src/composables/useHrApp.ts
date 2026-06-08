import { ref, onMounted } from 'vue'
import {
  fetchEmployees,
  createEmployee,
  updateEmployee,
  deleteEmployee,
} from '../api/employees'
import {
  fetchDepartments,
  fetchDepartment,
  createDepartment,
  updateDepartment,
  deleteDepartment,
} from '../api/departments'
import type {
  Department,
  DepartmentInput,
  Employee,
  EmployeeInput,
  TabId,
} from '../types'

export function useHrApp() {
  const activeTab = ref<TabId>('employees')
  const employees = ref<Employee[]>([])
  const departments = ref<Department[]>([])
  const deptDetails = ref<Record<number, Department>>({})
  const expandedDept = ref<number | null>(null)

  const loadingEmployees = ref(false)
  const loadingDepartments = ref(false)
  const saving = ref(false)
  const globalError = ref('')

  const employeeFormVisible = ref(false)
  const editingEmployee = ref<Employee | null>(null)
  const departmentFormVisible = ref(false)
  const editingDepartment = ref<Department | null>(null)

  const confirmVisible = ref(false)
  const confirmTitle = ref('')
  const confirmMessage = ref('')
  let confirmAction: (() => Promise<void>) | null = null

  onMounted(async () => {
    await Promise.all([loadEmployees(), loadDepartments()])
  })

  async function loadEmployees() {
    loadingEmployees.value = true
    try {
      employees.value = await fetchEmployees()
    } catch (e) {
      globalError.value = e instanceof Error ? e.message : 'Ошибка загрузки сотрудников'
    } finally {
      loadingEmployees.value = false
    }
  }

  async function loadDepartments() {
    loadingDepartments.value = true
    try {
      departments.value = await fetchDepartments()
    } catch (e) {
      globalError.value = e instanceof Error ? e.message : 'Ошибка загрузки отделов'
    } finally {
      loadingDepartments.value = false
    }
  }

  function openEmployeeForm(employee: Employee | null = null) {
    editingEmployee.value = employee
    employeeFormVisible.value = true
  }

  function openDepartmentForm(department: Department | null = null) {
    editingDepartment.value = department
    departmentFormVisible.value = true
  }

  async function saveEmployee(data: EmployeeInput) {
    saving.value = true
    globalError.value = ''
    try {
      if (editingEmployee.value) {
        await updateEmployee(editingEmployee.value.id, data)
      } else {
        await createEmployee(data)
      }
      employeeFormVisible.value = false
      await loadEmployees()
      if (expandedDept.value) {
        await loadDepartmentDetails(expandedDept.value)
      }
    } catch (e) {
      globalError.value = e instanceof Error ? e.message : 'Ошибка сохранения сотрудника'
    } finally {
      saving.value = false
    }
  }

  async function saveDepartment(data: DepartmentInput) {
    saving.value = true
    globalError.value = ''
    try {
      if (editingDepartment.value) {
        await updateDepartment(editingDepartment.value.id, data)
      } else {
        await createDepartment(data)
      }
      departmentFormVisible.value = false
      await loadDepartments()
      await loadEmployees()
    } catch (e) {
      globalError.value = e instanceof Error ? e.message : 'Ошибка сохранения отдела'
    } finally {
      saving.value = false
    }
  }

  function confirmDeleteEmployee(employee: Employee) {
    confirmTitle.value = 'Удалить сотрудника'
    confirmMessage.value = `Удалить «${employee.name}»? Это действие нельзя отменить.`
    confirmAction = async () => {
      await deleteEmployee(employee.id)
      await loadEmployees()
      if (expandedDept.value) {
        await loadDepartmentDetails(expandedDept.value)
      }
    }
    confirmVisible.value = true
  }

  function confirmDeleteDepartment(department: Department) {
    confirmTitle.value = 'Удалить отдел'
    confirmMessage.value = `Удалить отдел «${department.name}»? Связь с сотрудниками будет удалена.`
    confirmAction = async () => {
      await deleteDepartment(department.id)
      if (expandedDept.value === department.id) {
        expandedDept.value = null
      }
      await loadDepartments()
      await loadEmployees()
    }
    confirmVisible.value = true
  }

  async function handleConfirm() {
    confirmVisible.value = false
    globalError.value = ''
    try {
      await confirmAction?.()
    } catch (e) {
      globalError.value = e instanceof Error ? e.message : 'Ошибка выполнения действия'
    }
    confirmAction = null
  }

  async function toggleDepartment(id: number) {
    if (expandedDept.value === id) {
      expandedDept.value = null
      return
    }
    expandedDept.value = id
    await loadDepartmentDetails(id)
  }

  async function loadDepartmentDetails(id: number) {
    try {
      deptDetails.value[id] = await fetchDepartment(id)
    } catch (e) {
      globalError.value = e instanceof Error ? e.message : 'Ошибка загрузки отдела'
    }
  }

  return {
    activeTab,
    employees,
    departments,
    deptDetails,
    expandedDept,
    loadingEmployees,
    loadingDepartments,
    saving,
    globalError,
    employeeFormVisible,
    editingEmployee,
    departmentFormVisible,
    editingDepartment,
    confirmVisible,
    confirmTitle,
    confirmMessage,
    openEmployeeForm,
    openDepartmentForm,
    saveEmployee,
    saveDepartment,
    confirmDeleteEmployee,
    confirmDeleteDepartment,
    handleConfirm,
    toggleDepartment,
  }
}
