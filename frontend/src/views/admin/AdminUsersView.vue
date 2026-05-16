<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { api } from '@/services/api'
import type { PermissionGroup, UserProfile } from '@/types/domain'

const loading = ref(false)
const users = ref<UserProfile[]>([])
const groups = ref<PermissionGroup[]>([])
const dialogVisible = ref(false)
const resetVisible = ref(false)
const editingId = ref('')
const resetUserId = ref('')
const resetPassword = ref('')
const form = reactive({ username: '', password: '', displayName: '', role: 'user', groupIds: ['viewer'] as string[], status: 'active' })

function emptyForm() {
  editingId.value = ''
  form.username = ''
  form.password = ''
  form.displayName = ''
  form.role = 'user'
  form.groupIds = ['viewer']
  form.status = 'active'
}

async function load() {
  loading.value = true
  try {
    const [userResponse, groupResponse] = await Promise.all([api.listAdminUsers(), api.listPermissionGroups()])
    users.value = userResponse.items
    groups.value = groupResponse.items
  } finally {
    loading.value = false
  }
}

function openCreate() {
  emptyForm()
  dialogVisible.value = true
}

function openEdit(user: UserProfile) {
  editingId.value = user.id
  form.username = user.username
  form.password = ''
  form.displayName = user.displayName
  form.role = user.role
  form.groupIds = [...(user.groupIds ?? [])]
  form.status = user.status
  dialogVisible.value = true
}

async function saveUser() {
  if (editingId.value) {
    await api.updateAdminUser(editingId.value, { displayName: form.displayName, role: form.role, groupIds: form.groupIds, status: form.status })
    ElMessage.success('用户已更新')
  } else {
    await api.createAdminUser({ ...form })
    ElMessage.success('用户已创建')
  }
  dialogVisible.value = false
  await load()
}

function openReset(user: UserProfile) {
  resetUserId.value = user.id
  resetPassword.value = ''
  resetVisible.value = true
}

async function submitReset() {
  await api.resetAdminUserPassword(resetUserId.value, resetPassword.value)
  resetVisible.value = false
  ElMessage.success('密码已重置')
}

async function toggleStatus(user: UserProfile) {
  await api.updateAdminUserStatus(user.id, user.status === 'active' ? 'disabled' : 'active')
  ElMessage.success('状态已更新')
  await load()
}

async function deleteUser(user: UserProfile) {
  await ElMessageBox.confirm(`确认删除用户 ${user.username}？`, '删除确认', { type: 'warning' })
  await api.deleteAdminUser(user.id)
  ElMessage.success('用户已删除')
  await load()
}

onMounted(load)
</script>

<template>
  <section class="space-y-5">
    <div class="flex items-center justify-between">
      <h1 class="text-2xl font-semibold text-slate-800">用户管理</h1>
      <el-button type="primary" @click="openCreate">新建用户</el-button>
    </div>
    <el-card shadow="never">
      <el-table v-loading="loading" :data="users">
        <el-table-column prop="username" label="用户名" />
        <el-table-column prop="displayName" label="显示名" />
        <el-table-column prop="status" label="状态" width="100" />
        <el-table-column label="权限组"><template #default="{ row }">{{ row.groupIds?.join(', ') }}</template></el-table-column>
        <el-table-column label="操作" width="320">
          <template #default="{ row }">
            <el-button size="small" @click="openEdit(row)">编辑</el-button>
            <el-button size="small" @click="openReset(row)">重置密码</el-button>
            <el-button size="small" @click="toggleStatus(row)">{{ row.status === 'active' ? '禁用' : '启用' }}</el-button>
            <el-button size="small" type="danger" @click="deleteUser(row)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-card>

    <el-dialog v-model="dialogVisible" :title="editingId ? '编辑用户' : '新建用户'" width="560px">
      <el-form label-width="80px">
        <el-form-item label="用户名"><el-input v-model="form.username" :disabled="Boolean(editingId)" /></el-form-item>
        <el-form-item v-if="!editingId" label="密码"><el-input v-model="form.password" type="password" show-password /></el-form-item>
        <el-form-item label="显示名"><el-input v-model="form.displayName" /></el-form-item>
        <el-form-item label="角色"><el-input v-model="form.role" /></el-form-item>
        <el-form-item label="状态"><el-select v-model="form.status"><el-option label="启用" value="active" /><el-option label="禁用" value="disabled" /></el-select></el-form-item>
        <el-form-item label="权限组"><el-select v-model="form.groupIds" multiple class="w-full"><el-option v-for="group in groups" :key="group.id" :label="group.name" :value="group.id" /></el-select></el-form-item>
      </el-form>
      <template #footer><el-button @click="dialogVisible = false">取消</el-button><el-button type="primary" @click="saveUser">保存</el-button></template>
    </el-dialog>

    <el-dialog v-model="resetVisible" title="重置密码" width="420px">
      <el-input v-model="resetPassword" type="password" show-password placeholder="请输入新密码" />
      <template #footer><el-button @click="resetVisible = false">取消</el-button><el-button type="primary" @click="submitReset">确认</el-button></template>
    </el-dialog>
  </section>
</template>
