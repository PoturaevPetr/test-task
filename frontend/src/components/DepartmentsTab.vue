<template>
  <section
    class="overflow-hidden rounded-[10px] border border-slate-200 bg-white shadow-sm"
  >
    <div
      class="flex items-center justify-between border-b border-slate-200 px-6 py-5"
    >
      <h2 class="text-base font-semibold">Отделы</h2>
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
      v-else-if="departments.length === 0"
      class="flex flex-col items-center gap-4 p-12 text-center text-slate-500"
    >
      <p>Отделов пока нет</p>
      <button
        class="inline-flex items-center gap-1.5 rounded-lg bg-blue-500 px-4 py-2 text-sm font-medium text-white transition hover:bg-blue-600 active:scale-[0.97]"
        @click="$emit('add')"
      >
        Добавить первый
      </button>
    </div>
    <div v-else class="grid gap-3 p-6">
      <div
        v-for="dep in departments"
        :key="dep.id"
        :class="[
          'overflow-hidden rounded-[10px] border border-slate-200 transition-shadow',
          expandedDept === dep.id && 'shadow-sm',
        ]"
      >
        <div
          class="flex cursor-pointer items-center justify-between px-5 py-4 transition-colors hover:bg-slate-50"
          @click="$emit('toggle', dep.id)"
        >
          <div>
            <h3 class="text-[0.95rem] font-semibold">{{ dep.name }}</h3>
            <p
              v-if="expandedDept === dep.id && deptDetails[dep.id]"
              class="mt-0.5 text-xs text-slate-500"
            >
              {{ deptDetails[dep.id].employees?.length || 0 }} сотрудников
            </p>
          </div>
          <div class="flex gap-1" @click.stop>
            <button
              class="inline-flex rounded-md p-1.5 text-slate-500 transition hover:bg-slate-100 hover:text-slate-800 active:scale-[0.97]"
              title="Редактировать"
              @click="$emit('edit', dep)"
            >
              <Pencil :size="16" />
            </button>
            <button
              class="inline-flex rounded-md p-1.5 text-red-500 transition hover:bg-red-50 hover:text-red-600 active:scale-[0.97]"
              title="Удалить"
              @click="$emit('delete', dep)"
            >
              <Trash2 :size="16" />
            </button>
          </div>
        </div>

        <Transition name="slide">
          <div
            v-if="expandedDept === dep.id && deptDetails[dep.id]"
            class="border-t border-slate-200 bg-slate-50 px-5 py-3"
          >
            <ul
              v-if="deptDetails[dep.id].employees?.length"
              class="flex flex-col gap-2"
            >
              <li
                v-for="emp in deptDetails[dep.id].employees"
                :key="emp.id"
                class="flex justify-between py-1 text-sm"
              >
                <strong>{{ emp.name }}</strong>
                <span class="text-slate-500">{{ emp.position }}</span>
              </li>
            </ul>
            <p v-else class="text-sm text-slate-500">Нет сотрудников в этом отделе</p>
          </div>
        </Transition>
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
import { Pencil, Plus, Trash2 } from '@lucide/vue'
import type { Department } from '../types'

defineProps<{
  departments: Department[]
  deptDetails: Record<number, Department>
  expandedDept: number | null
  loading: boolean
}>()

defineEmits<{
  add: []
  edit: [department: Department]
  delete: [department: Department]
  toggle: [id: number]
}>()
</script>
