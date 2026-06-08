<template>
  <section
    class="overflow-hidden rounded-[10px] border border-slate-200 bg-white shadow-sm"
  >
    <div
      class="flex items-center justify-between border-b border-slate-200 px-6 py-5"
    >
      <h2 class="text-base font-semibold">Сотрудники</h2>
      <button
        class="inline-flex items-center gap-1.5 rounded-lg bg-blue-500 px-4 py-2 text-sm font-medium text-white transition hover:bg-blue-600 active:scale-[0.97]"
        @click="$emit('add')"
      >
        <Plus :size="16" />
        Добавить
      </button>
    </div>

    <div v-if="loading" class="p-12 text-center text-slate-500">Загрузка...</div>
    <div
      v-else-if="employees.length === 0"
      class="flex flex-col items-center gap-4 p-12 text-center text-slate-500"
    >
      <p>Сотрудников пока нет</p>
      <button
        class="inline-flex items-center gap-1.5 rounded-lg bg-blue-500 px-4 py-2 text-sm font-medium text-white transition hover:bg-blue-600 active:scale-[0.97]"
        @click="$emit('add')"
      >
        Добавить первого
      </button>
    </div>
    <TransitionGroup v-else name="fade" tag="div" class="overflow-x-auto">
      <table class="w-full border-collapse" key="employees-table">
        <thead>
          <tr>
            <th
              class="border-b border-slate-200 bg-slate-50 px-6 py-3 text-left text-xs font-semibold uppercase tracking-wide text-slate-500"
            >
              ФИО
            </th>
            <th
              class="border-b border-slate-200 bg-slate-50 px-6 py-3 text-left text-xs font-semibold uppercase tracking-wide text-slate-500"
            >
              Должность
            </th>
            <th
              class="border-b border-slate-200 bg-slate-50 px-6 py-3 text-left text-xs font-semibold uppercase tracking-wide text-slate-500"
            >
              Отделы
            </th>
            <th
              class="border-b border-slate-200 bg-slate-50 px-6 py-3 text-left text-xs font-semibold uppercase tracking-wide text-slate-500"
            ></th>
          </tr>
        </thead>
        <tbody>
          <tr
            v-for="emp in employees"
            :key="emp.id"
            class="transition-colors hover:bg-slate-50"
          >
            <td class="border-b border-slate-200 px-6 py-3.5 text-sm font-medium">
              {{ emp.name }}
            </td>
            <td class="border-b border-slate-200 px-6 py-3.5 text-sm">
              {{ emp.position }}
            </td>
            <td class="border-b border-slate-200 px-6 py-3.5 text-sm">
              <div class="flex flex-wrap gap-1.5">
                <span
                  v-for="dep in emp.departments"
                  :key="dep"
                  class="whitespace-nowrap rounded-full bg-blue-50 px-2.5 py-0.5 text-xs text-blue-700"
                >
                  {{ dep }}
                </span>
              </div>
            </td>
            <td class="border-b border-slate-200 px-6 py-3.5 text-right">
              <button
                class="inline-flex rounded-md p-1.5 text-slate-500 transition hover:bg-slate-100 hover:text-slate-800 active:scale-[0.97]"
                title="Редактировать"
                @click="$emit('edit', emp)"
              >
                <Pencil :size="16" />
              </button>
              <button
                class="inline-flex rounded-md p-1.5 text-red-500 transition hover:bg-red-50 hover:text-red-600 active:scale-[0.97]"
                title="Удалить"
                @click="$emit('delete', emp)"
              >
                <Trash2 :size="16" />
              </button>
            </td>
          </tr>
        </tbody>
      </table>
    </TransitionGroup>
  </section>
</template>

<script setup lang="ts">
import { Pencil, Plus, Trash2 } from '@lucide/vue'
import type { Employee } from '../types'

defineProps<{
  employees: Employee[]
  loading: boolean
}>()

defineEmits<{
  add: []
  edit: [employee: Employee]
  delete: [employee: Employee]
}>()
</script>
