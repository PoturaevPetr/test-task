<template>
  <div class="min-h-screen">
    <AppHeader />

    <main class="mx-auto max-w-[1100px] p-6">
      <div
        v-if="globalError"
        class="mb-4 flex items-center justify-between rounded-lg border border-red-200 bg-red-50 px-4 py-3 text-sm text-red-700"
      >
        {{ globalError }}
        <button
          class="inline-flex rounded-md p-1 hover:bg-black/5"
          @click="globalError = ''"
          aria-label="Закрыть"
        >
          <X :size="18" />
        </button>
      </div>

      <nav
        class="mb-5 flex w-fit gap-2 rounded-[10px] border border-slate-200 bg-white p-1.5"
      >
        <button
          :class="[
            'flex items-center gap-2 rounded-lg px-4 py-2 text-sm font-medium transition-colors active:scale-[0.97]',
            activeTab === 'employees'
              ? 'bg-blue-500 text-white'
              : 'text-slate-500 hover:text-slate-800',
          ]"
          @click="activeTab = 'employees'"
        >
          Сотрудники
          <span
            :class="[
              'rounded-full px-1.5 py-0.5 text-xs',
              activeTab === 'employees' ? 'bg-white/25' : 'bg-slate-100 text-slate-500',
            ]"
          >
            {{ employees.length }}
          </span>
        </button>
        <button
          :class="[
            'flex items-center gap-2 rounded-lg px-4 py-2 text-sm font-medium transition-colors active:scale-[0.97]',
            activeTab === 'departments'
              ? 'bg-blue-500 text-white'
              : 'text-slate-500 hover:text-slate-800',
          ]"
          @click="activeTab = 'departments'"
        >
          Отделы
          <span
            :class="[
              'rounded-full px-1.5 py-0.5 text-xs',
              activeTab === 'departments' ? 'bg-white/25' : 'bg-slate-100 text-slate-500',
            ]"
          >
            {{ departments.length }}
          </span>
        </button>
      </nav>

      <EmployeesTab
        v-if="activeTab === 'employees'"
        :employees="employees"
        :loading="loadingEmployees"
        @add="openEmployeeForm()"
        @edit="openEmployeeForm"
        @delete="confirmDeleteEmployee"
      />

      <DepartmentsTab
        v-if="activeTab === 'departments'"
        :departments="departments"
        :dept-details="deptDetails"
        :expanded-dept="expandedDept"
        :loading="loadingDepartments"
        @add="openDepartmentForm()"
        @edit="openDepartmentForm"
        @delete="confirmDeleteDepartment"
        @toggle="toggleDepartment"
      />
    </main>

    <EmployeeForm
      :visible="employeeFormVisible"
      :employee="editingEmployee"
      :departments="departments"
      :saving="saving"
      @close="employeeFormVisible = false"
      @save="saveEmployee"
    />

    <DepartmentForm
      :visible="departmentFormVisible"
      :department="editingDepartment"
      :saving="saving"
      @close="departmentFormVisible = false"
      @save="saveDepartment"
    />

    <ConfirmDialog
      :visible="confirmVisible"
      :title="confirmTitle"
      :message="confirmMessage"
      @confirm="handleConfirm"
      @cancel="confirmVisible = false"
    />
  </div>
</template>

<script setup lang="ts">
import { X } from '@lucide/vue'
import AppHeader from './components/AppHeader.vue'
import EmployeesTab from './components/EmployeesTab.vue'
import DepartmentsTab from './components/DepartmentsTab.vue'
import EmployeeForm from './components/EmployeeForm.vue'
import DepartmentForm from './components/DepartmentForm.vue'
import ConfirmDialog from './components/ConfirmDialog.vue'
import { useHrApp } from './composables/useHrApp'

const {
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
} = useHrApp()
</script>
