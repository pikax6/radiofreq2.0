<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { api } from '@/services/api'
import type { PermissionGroup } from '@/types/domain'

const groups = ref<PermissionGroup[]>([])
const permissions = ref<string[]>([])
const dialogVisible = ref(false)
const editingId = ref('')
const form = reactive({ name: '', description: '', permissions: [] as string[] })

function resetForm() {
  editingId.value = ''
  form.name = ''
  form.description = ''
  form.permissions = []
}

async function load() {
  const [groupResponse, permissionResponse] = await Promise.all([api.listPermissionGroups(), api.listPermissions()])
  groups.value = groupResponse.items
  permissions.value = permissionResponse.items
}

function openCreate() {
  resetForm()
  dialogVisible.value = true
}

function openEdit(group: PermissionGroup) {
  editingId.value = group.id
  form.name = group.name
  form.description = group.description
  form.permissions = [...group.permissions]
  dialogVisible.value = true
}

async function saveGroup() {
  if (editingId.value) {
    await api.updatePermissionGroup(editingId.value, { ...form })
    ElMessage.success('权限组已更新')
  } else {
    await api.createPermissionGroup({ ...form })
    ElMessage.success('权限组已创建')
  }
  dialogVisible.value = false
  await load()
}

async function deleteGroup(group: PermissionGroup) {
  await ElMessageBox.confirm(`确认删除权限组 ${group.name}？`, '删除确认', { type: 'warning' })
  await api.deletePermissionGroup(group.id)
  ElMessage.success('权限组已删除')
  await load()
}

onMounted(load)
</script>

<template>
  <section class="space-y-5">
    <div class="flex items-center justify-between">
      <h1 class="text-2xl font-semibold text-slate-800">权限组</h1>
      <el-button type="primary" @click="openCreate">新建权限组</el-button>
    </div>
    <el-card shadow="never">
      <el-table :data="groups">
        <el-table-column prop="name" label="名称" width="180" />
        <el-table-column prop="description" label="描述" />
        <el-table-column label="内置" width="90"><template #default="{ row }">{{ row.builtIn ? '是' : '否' }}</template></el-table-column>
        <el-table-column label="权限"><template #default="{ row }">{{ row.permissions.join(', ') }}</template></el-table-column>
        <el-table-column label="操作" width="160">
          <template #default="{ row }">
            <el-button size="small" @click="openEdit(row)">编辑</el-button>
            <el-button size="small" type="danger" :disabled="row.builtIn" @click="deleteGroup(row)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-card>

    <el-dialog v-model="dialogVisible" :title="editingId ? '编辑权限组' : '新建权限组'" width="640px">
      <el-form label-width="80px">
        <el-form-item label="名称"><el-input v-model="form.name" /></el-form-item>
        <el-form-item label="描述"><el-input v-model="form.description" /></el-form-item>
        <el-form-item label="权限"><el-select v-model="form.permissions" multiple filterable class="w-full"><el-option v-for="permission in permissions" :key="permission" :label="permission" :value="permission" /></el-select></el-form-item>
      </el-form>
      <template #footer><el-button @click="dialogVisible = false">取消</el-button><el-button type="primary" @click="saveGroup">保存</el-button></template>
    </el-dialog>
  </section>
</template>
