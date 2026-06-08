<template>
  <div ref="root" class="relative">
    <div
      :class="[
        'flex min-h-[42px] cursor-text items-stretch rounded-lg border bg-white transition',
        hasError
          ? 'border-red-500'
          : open
            ? 'border-blue-500 ring-2 ring-blue-500/20'
            : 'border-slate-200 focus-within:border-blue-500 focus-within:ring-2 focus-within:ring-blue-500/20',
      ]"
      @click="focusInput"
    >
      <div class="flex min-w-0 flex-1 flex-wrap items-center gap-1.5 p-1.5">
        <span
          v-for="dep in selectedDepartments"
          :key="dep.id"
          class="inline-flex items-center gap-1 whitespace-nowrap rounded-full bg-blue-50 py-0.5 pl-2 pr-1 text-xs text-blue-700"
        >
          {{ dep.name }}
          <button
            type="button"
            class="inline-flex rounded-full p-0.5 text-blue-700 opacity-70 transition hover:bg-blue-100 hover:opacity-100"
            :aria-label="`Убрать ${dep.name}`"
            @click.stop="remove(dep.id)"
          >
            <X :size="12" />
          </button>
        </span>
        <input
          ref="inputRef"
          v-model="query"
          type="text"
          class="min-w-[80px] flex-1 border-none bg-transparent px-0.5 py-1 text-sm outline-none focus:ring-0"
          :placeholder="selectedDepartments.length ? '' : 'Выберите отделы...'"
          @focus="openDropdown"
          @input="openDropdown"
          @keydown="onKeydown"
        />
      </div>
      <button
        type="button"
        class="inline-flex shrink-0 items-center justify-center border-l border-slate-200 px-2.5 text-slate-500 transition hover:bg-slate-50 hover:text-slate-800"
        :aria-label="open ? 'Скрыть список' : 'Показать список'"
        @click.stop="toggleDropdown"
      >
        <ChevronDown
          :size="16"
          :class="['transition-transform', open && 'rotate-180']"
        />
      </button>
    </div>

    <ul
      v-if="open && filteredAvailable.length"
      class="absolute left-0 right-0 top-[calc(100%+4px)] z-10 max-h-[180px] overflow-y-auto rounded-lg border border-slate-200 bg-white p-1.5 shadow-lg"
    >
      <li
        v-for="(dep, index) in filteredAvailable"
        :key="dep.id"
        :class="[
          'cursor-pointer rounded-md px-2.5 py-2 text-sm transition-colors',
          index === highlightedIndex ? 'bg-slate-100' : 'hover:bg-slate-100',
        ]"
        @mousedown.prevent="add(dep.id)"
        @mouseenter="highlightedIndex = index"
      >
        {{ dep.name }}
      </li>
    </ul>

    <p
      v-else-if="open && query && !filteredAvailable.length"
      class="absolute left-0 right-0 top-[calc(100%+4px)] z-10 rounded-lg border border-slate-200 bg-white p-3 text-center text-sm text-slate-500 shadow-lg"
    >
      Отделы не найдены
    </p>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, watch, onMounted, onUnmounted } from 'vue'
import { ChevronDown, X } from '@lucide/vue'
import type { Department } from '../types'

const model = defineModel<number[]>({ default: () => [] })

const props = defineProps<{
  departments: Department[]
  error?: string
}>()

const root = ref<HTMLElement | null>(null)
const inputRef = ref<HTMLInputElement | null>(null)
const query = ref('')
const open = ref(false)
const highlightedIndex = ref(0)

const hasError = computed(() => !!props.error)

const selectedDepartments = computed(() =>
  props.departments.filter((dep) => model.value.includes(dep.id))
)

const availableDepartments = computed(() =>
  props.departments.filter((dep) => !model.value.includes(dep.id))
)

const filteredAvailable = computed(() => {
  const q = query.value.trim().toLowerCase()
  if (!q) return availableDepartments.value
  return availableDepartments.value.filter((dep) =>
    dep.name.toLowerCase().includes(q)
  )
})

watch(filteredAvailable, () => {
  highlightedIndex.value = 0
})

function openDropdown() {
  open.value = true
}

function toggleDropdown() {
  open.value = !open.value
  if (open.value) {
    focusInput()
  }
}

function focusInput() {
  inputRef.value?.focus()
  open.value = true
}

function add(id: number) {
  if (!model.value.includes(id)) {
    model.value = [...model.value, id]
  }
  query.value = ''
  highlightedIndex.value = 0
  focusInput()
}

function remove(id: number) {
  model.value = model.value.filter((item) => item !== id)
}

function onKeydown(event: KeyboardEvent) {
  if (event.key === 'ArrowDown') {
    event.preventDefault()
    open.value = true
    if (filteredAvailable.value.length) {
      highlightedIndex.value = (highlightedIndex.value + 1) % filteredAvailable.value.length
    }
    return
  }

  if (event.key === 'ArrowUp') {
    event.preventDefault()
    open.value = true
    if (filteredAvailable.value.length) {
      highlightedIndex.value =
        (highlightedIndex.value - 1 + filteredAvailable.value.length) %
        filteredAvailable.value.length
    }
    return
  }

  if (event.key === 'Enter') {
    event.preventDefault()
    const dep = filteredAvailable.value[highlightedIndex.value]
    if (dep) {
      add(dep.id)
    }
    return
  }

  if (event.key === 'Escape') {
    open.value = false
    query.value = ''
    return
  }

  if (event.key === 'Backspace' && !query.value && model.value.length) {
    model.value = model.value.slice(0, -1)
  }
}

function onClickOutside(event: MouseEvent) {
  if (root.value && !root.value.contains(event.target as Node)) {
    open.value = false
    query.value = ''
  }
}

onMounted(() => {
  document.addEventListener('mousedown', onClickOutside)
})

onUnmounted(() => {
  document.removeEventListener('mousedown', onClickOutside)
})
</script>
