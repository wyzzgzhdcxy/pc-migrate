<template>
  <div
    v-for="result in results"
    :key="result.label"
    class="result"
    :class="!result.ok ? 'err' : result.warning ? 'warning' : 'ok'"
    role="status"
  >
    <b>{{ result.label }}</b> · {{ result.message }}
    <div v-if="result.hostsBackedUp" class="err-detail">
      原 Hosts 已备份到 <code>{{ result.hostsBackedUp }}</code>
    </div>
    <template v-for="group in detailGroups" :key="group.key">
      <details v-if="result[group.key]?.length" class="err-detail" :open="group.warning">
        <summary :class="{ 'path-bad': group.warning }">
          {{ group.title }}（{{ result[group.key].length }}）
        </summary>
        <div v-for="(line, i) in result[group.key]" :key="i" class="err-line">{{ line }}</div>
      </details>
    </template>
  </div>
</template>

<script setup>
defineProps({ results: { type: Array, required: true } })

const detailGroups = [
  { key: 'errors', title: '失败', warning: true },
  { key: 'needPwd', title: '需手动补密码的任务', warning: true },
  { key: 'pathLost', title: '失效的任务路径', warning: true },
  { key: 'pathFixed', title: '已改写的任务路径' },
  { key: 'skipped', title: '跳过' },
  { key: 'created', title: '新建' },
  { key: 'overwritten', title: '覆盖' },
  { key: 'fixedLines', title: '已改写的环境变量路径' },
  { key: 'missingLines', title: '需人工处理的失效路径', warning: true },
]
</script>

<style scoped>
.result.warning {
  background: var(--c-warning-light);
  color: #92400e;
  border-left-color: var(--c-warning);
}
summary { cursor: pointer; }
</style>
