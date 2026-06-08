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
          class="w-full max-w-sm rounded-[10px] bg-white p-6 shadow-lg"
        >
          <div class="mb-5 flex items-center justify-between">
            <h2 class="text-lg font-semibold">
              {{ isEdit ? 'Редактировать отдел' : 'Добавить отдел' }}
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
              <label for="dep-name" class="mb-1.5 block text-sm font-medium">
                Название <span class="text-red-500">*</span>
              </label>
              <input
                id="dep-name"
                v-model="form.name"
                :class="[
                  'w-full rounded-lg border px-3 py-2.5 text-sm transition focus:outline-none focus:ring-2 focus:ring-blue-500/20',
                  errors.name ? 'border-red-500' : 'border-slate-200 focus:border-blue-500',
                ]"
                placeholder="Отдел продаж"
              />
              <span v-if="errors.name" class="mt-1 block text-xs text-red-500">
                {{ errors.name }}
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
import type { Department, DepartmentInput } from '../types'

const props = defineProps<{
  visible: boolean
  department: Department | null
  saving: boolean
}>()

const emit = defineEmits<{
  close: []
  save: [data: DepartmentInput]
}>()

interface FormState {
  name: string
}

interface FormErrors {
  name?: string
}

const form = ref<FormState>({ name: '' })
const errors = ref<FormErrors>({})

const isEdit = computed(() => !!props.department)

watch(
  () => [props.visible, props.department],
  () => {
    if (props.visible) {
      form.value = { name: props.department?.name || '' }
      errors.value = {}
    }
  },
  { immediate: true }
)

function validate() {
  const e: FormErrors = {}
  if (!form.value.name.trim() || form.value.name.trim().length < 2) {
    e.name = 'Введите название (минимум 2 символа)'
  }
  errors.value = e
  return Object.keys(e).length === 0
}

function submit() {
  if (!validate()) return
  emit('save', { name: form.value.name.trim() })
}
</script>
