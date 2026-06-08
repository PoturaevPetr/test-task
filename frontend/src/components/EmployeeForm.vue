<template>
  <Transition name="fade">
    <div
      v-if="visible"
      class="fixed inset-0 z-[100] flex items-center justify-center bg-slate-900/45 p-4"
      @click.self="$emit('close')"
    >
      <Transition name="slide">
        <div
          v-if="visible"
          class="w-full max-w-md rounded-[10px] bg-white p-6 shadow-lg"
        >
          <div class="mb-5 flex items-center justify-between">
            <h2 class="text-lg font-semibold">
              {{ isEdit ? 'Редактировать сотрудника' : 'Добавить сотрудника' }}
            </h2>
            <button
              class="inline-flex rounded-md p-1.5 text-slate-500 transition hover:bg-slate-100 hover:text-slate-800"
              @click="$emit('close')"
              aria-label="Закрыть"
            >
              <X :size="20" />
            </button>
          </div>

          <form @submit.prevent="submit">
            <div class="mb-4">
              <label for="name" class="mb-1.5 block text-sm font-medium">
                ФИО <span class="text-red-500">*</span>
              </label>
              <input
                id="name"
                v-model="form.name"
                :class="[
                  'w-full rounded-lg border px-3 py-2.5 text-sm transition focus:outline-none focus:ring-2 focus:ring-blue-500/20',
                  errors.name ? 'border-red-500' : 'border-slate-200 focus:border-blue-500',
                ]"
                placeholder="Иванов Иван Иванович"
              />
              <span v-if="errors.name" class="mt-1 block text-xs text-red-500">
                {{ errors.name }}
              </span>
            </div>

            <div class="mb-4">
              <label for="position" class="mb-1.5 block text-sm font-medium">
                Должность <span class="text-red-500">*</span>
              </label>
              <input
                id="position"
                v-model="form.position"
                :class="[
                  'w-full rounded-lg border px-3 py-2.5 text-sm transition focus:outline-none focus:ring-2 focus:ring-blue-500/20',
                  errors.position ? 'border-red-500' : 'border-slate-200 focus:border-blue-500',
                ]"
                placeholder="Менеджер"
              />
              <span v-if="errors.position" class="mt-1 block text-xs text-red-500">
                {{ errors.position }}
              </span>
            </div>

            <div class="mb-4">
              <label class="mb-1.5 block text-sm font-medium">
                Отделы <span class="text-red-500">*</span>
              </label>
              <DepartmentPicker
                v-model="form.department_ids"
                :departments="departments"
                :error="errors.department_ids"
              />
              <span v-if="errors.department_ids" class="mt-1 block text-xs text-red-500">
                {{ errors.department_ids }}
              </span>
            </div>

            <div class="mt-6 flex justify-end gap-3">
              <button
                type="button"
                class="rounded-lg border border-slate-200 bg-slate-50 px-5 py-2.5 text-sm font-medium transition hover:bg-slate-200 active:scale-[0.97]"
                @click="$emit('close')"
              >
                Отмена
              </button>
              <button
                type="submit"
                class="rounded-lg bg-blue-500 px-5 py-2.5 text-sm font-medium text-white transition hover:bg-blue-600 active:scale-[0.97] disabled:cursor-not-allowed disabled:opacity-60"
                :disabled="saving"
              >
                {{ saving ? 'Сохранение...' : 'Сохранить' }}
              </button>
            </div>
          </form>
        </div>
      </Transition>
    </div>
  </Transition>
</template>

<script setup lang="ts">
import { ref, watch, computed } from 'vue'
import { X } from '@lucide/vue'
import DepartmentPicker from './DepartmentPicker.vue'
import type { Department, Employee, EmployeeInput } from '../types'

const props = defineProps<{
  visible: boolean
  employee: Employee | null
  departments: Department[]
  saving: boolean
}>()

const emit = defineEmits<{
  close: []
  save: [data: EmployeeInput]
}>()

interface FormState {
  name: string
  position: string
  department_ids: number[]
}

interface FormErrors {
  name?: string
  position?: string
  department_ids?: string
}

const form = ref<FormState>({ name: '', position: '', department_ids: [] })
const errors = ref<FormErrors>({})

const isEdit = computed(() => !!props.employee)

watch(
  () => [props.visible, props.employee],
  () => {
    if (props.visible) {
      form.value = {
        name: props.employee?.name || '',
        position: props.employee?.position || '',
        department_ids: [...(props.employee?.department_ids || [])],
      }
      errors.value = {}
    }
  },
  { immediate: true }
)

function validate() {
  const e: FormErrors = {}
  if (!form.value.name.trim() || form.value.name.trim().length < 2) {
    e.name = 'Введите ФИО (минимум 2 символа)'
  }
  if (!form.value.position.trim() || form.value.position.trim().length < 2) {
    e.position = 'Введите должность (минимум 2 символа)'
  }
  if (!form.value.department_ids.length) {
    e.department_ids = 'Выберите хотя бы один отдел'
  }
  errors.value = e
  return Object.keys(e).length === 0
}

function submit() {
  if (!validate()) return
  emit('save', {
    name: form.value.name.trim(),
    position: form.value.position.trim(),
    department_ids: [...form.value.department_ids],
  })
}
</script>
