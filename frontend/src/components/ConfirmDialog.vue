<template>
  <Transition name="fade">
    <div
      v-if="visible"
      class="fixed inset-0 z-[200] flex items-center justify-center bg-slate-900/45 p-4"
      @click.self="$emit('cancel')"
    >
      <div class="w-full max-w-sm rounded-[10px] bg-white p-6 shadow-lg">
        <h3 class="mb-2 text-lg font-semibold">{{ title }}</h3>
        <p class="mb-5 text-slate-500">{{ message }}</p>
        <div class="flex justify-end gap-3">
          <button
            class="rounded-lg border border-slate-200 bg-slate-50 px-4 py-2 text-sm font-medium transition hover:bg-slate-200 active:scale-[0.97]"
            @click="$emit('cancel')"
          >
            Отмена
          </button>
          <button
            class="rounded-lg bg-red-500 px-4 py-2 text-sm font-medium text-white transition hover:bg-red-600 active:scale-[0.97]"
            @click="$emit('confirm')"
          >
            Удалить
          </button>
        </div>
      </div>
    </div>
  </Transition>
</template>

<script setup lang="ts">
withDefaults(
  defineProps<{
    visible: boolean
    title?: string
    message?: string
  }>(),
  {
    title: 'Подтверждение',
    message: 'Вы уверены?',
  }
)

defineEmits<{
  confirm: []
  cancel: []
}>()
</script>
