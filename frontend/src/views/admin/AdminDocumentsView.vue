<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { UploadFilled } from '@element-plus/icons-vue'
import { api } from '@/services/api'
import type { AdminDocumentItem } from '@/types/domain'

const loading = ref(false)
const uploading = ref(false)
const documents = ref<AdminDocumentItem[]>([])
const dialogVisible = ref(false)
const uploadVisible = ref(false)
const editingId = ref('')
const selectedFile = ref<File | null>(null)
const selectedFileName = ref('')
const form = reactive({ title: '', snippet: '', updatedAt: '' })
const uploadForm = reactive({ title: '', snippet: '', updatedAt: '' })

async function load() {
  loading.value = true
  try {
    const response = await api.listAdminDocuments({ includeDeleted: true })
    documents.value = response.items
  } finally {
    loading.value = false
  }
}

function openEdit(row: AdminDocumentItem) {
  editingId.value = row.id
  form.title = row.title
  form.snippet = row.snippet
  form.updatedAt = row.updatedAt
  dialogVisible.value = true
}

async function saveDocument() {
  try {
    await api.updateAdminDocument(editingId.value, { ...form })
    dialogVisible.value = false
    ElMessage.success('文档已更新')
    await load()
  } catch (error) {
    ElMessage.error(error instanceof Error ? error.message : '文档更新失败')
  }
}

function openUpload() {
  selectedFile.value = null
  selectedFileName.value = ''
  uploadForm.title = ''
  uploadForm.snippet = ''
  uploadForm.updatedAt = ''
  uploadVisible.value = true
}

function onNativeFileChange(event: Event) {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0] ?? null
  selectedFile.value = file
  selectedFileName.value = file?.name ?? ''
  if (file && !uploadForm.title) {
    uploadForm.title = file.name.replace(/\.[^.]+$/, '')
  }
}

async function uploadDocument() {
  if (!selectedFile.value) {
    ElMessage.warning('请选择文件')
    return
  }

  uploading.value = true
  try {
    const data = new FormData()
    data.append('file', selectedFile.value)
    if (uploadForm.title.trim()) data.append('title', uploadForm.title.trim())
    if (uploadForm.snippet.trim()) data.append('snippet', uploadForm.snippet.trim())
    if (uploadForm.updatedAt.trim()) data.append('updatedAt', uploadForm.updatedAt.trim())
    await api.uploadAdminDocument(data)
    uploadVisible.value = false
    selectedFile.value = null
    selectedFileName.value = ''
    ElMessage.success('文档已上传')
    await load()
  } catch (error) {
    ElMessage.error(error instanceof Error ? error.message : '文档上传失败')
  } finally {
    uploading.value = false
  }
}

async function reextract(row: AdminDocumentItem) {
  try {
    await api.reextractAdminDocument(row.id)
    ElMessage.success('已重新提取全文')
    await load()
  } catch (error) {
    ElMessage.error(error instanceof Error ? error.message : '全文提取失败')
  }
}

async function remove(row: AdminDocumentItem, hardDelete = false) {
  await ElMessageBox.confirm(hardDelete ? '确认彻底删除文档和 S3 文件？' : '确认删除文档？', '删除确认', { type: 'warning' })
  await api.deleteAdminDocument(row.id, hardDelete)
  ElMessage.success(hardDelete ? '文档已彻底删除' : '文档已删除')
  await load()
}

async function restore(row: AdminDocumentItem) {
  await api.restoreAdminDocument(row.id)
  ElMessage.success('文档已恢复')
  await load()
}

onMounted(load)
</script>

<template>
  <section class="space-y-5">
    <div class="flex items-center justify-between rounded-2xl border border-sky-200/70 bg-white/80 p-4 shadow-sm">
      <div>
        <h1 class="text-2xl font-semibold text-slate-800">文档管理</h1>
        <p class="mt-1 text-sm text-slate-500">统一维护 S3 文档、全文提取与检索索引。</p>
      </div>
      <el-button class="upload-entry-button" @click="openUpload">
        <el-icon><UploadFilled /></el-icon>
        <span>上传文档</span>
      </el-button>
    </div>
    <el-card shadow="never">
      <el-table v-loading="loading" :data="documents">
        <el-table-column prop="title" label="标题" min-width="180" />
        <el-table-column prop="fileName" label="文件名" min-width="200" />
        <el-table-column prop="updatedAt" label="更新时间" width="130" />
        <el-table-column prop="fileSize" label="大小" width="110" />
        <el-table-column prop="uploadedBy" label="上传人" width="140" />
        <el-table-column label="状态" width="100"><template #default="{ row }">{{ row.deletedAt ? '已删除' : '正常' }}</template></el-table-column>
        <el-table-column label="操作" width="360">
          <template #default="{ row }">
            <el-button size="small" @click="openEdit(row)">编辑</el-button>
            <el-button size="small" @click="reextract(row)">重提取</el-button>
            <el-button v-if="row.deletedAt" size="small" @click="restore(row)">恢复</el-button>
            <el-button v-else size="small" type="danger" @click="remove(row)">删除</el-button>
            <el-button size="small" type="danger" plain @click="remove(row, true)">彻底删除</el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-card>

    <el-dialog v-model="dialogVisible" title="编辑文档" width="560px">
      <el-form label-width="80px">
        <el-form-item label="标题"><el-input v-model="form.title" /></el-form-item>
        <el-form-item label="摘要"><el-input v-model="form.snippet" type="textarea" /></el-form-item>
        <el-form-item label="更新时间"><el-input v-model="form.updatedAt" placeholder="YYYY-MM-DD" /></el-form-item>
      </el-form>
      <template #footer><el-button @click="dialogVisible = false">取消</el-button><el-button type="primary" @click="saveDocument">保存</el-button></template>
    </el-dialog>

    <el-dialog v-model="uploadVisible" title="上传文档" width="560px">
      <el-form label-width="80px">
        <el-form-item label="文件">
          <label class="upload-picker">
            <input class="sr-only" type="file" accept=".pdf,.doc,.docx,.docm,.dot,.dotx,.rtf,.wps" @change="onNativeFileChange" />
            <span class="upload-picker-icon"><el-icon><UploadFilled /></el-icon></span>
            <span class="min-w-0 flex-1">
              <span class="block truncate text-sm font-medium text-slate-700">{{ selectedFileName || '点击选择 PDF / Word 文档' }}</span>
              <span class="mt-1 block text-xs text-slate-400">支持 pdf、doc、docx、rtf、wps，文件将存储到 S3。</span>
            </span>
          </label>
        </el-form-item>
        <el-form-item label="标题"><el-input v-model="uploadForm.title" /></el-form-item>
        <el-form-item label="摘要"><el-input v-model="uploadForm.snippet" type="textarea" /></el-form-item>
        <el-form-item label="更新时间"><el-input v-model="uploadForm.updatedAt" placeholder="YYYY-MM-DD" /></el-form-item>
      </el-form>
      <template #footer>
        <el-button :disabled="uploading" @click="uploadVisible = false">取消</el-button>
        <el-button class="upload-submit-button" :loading="uploading" @click="uploadDocument">上传</el-button>
      </template>
    </el-dialog>
  </section>
</template>

<style scoped>
.upload-entry-button {
  height: 42px;
  border: 0;
  border-radius: 999px;
  padding: 0 20px;
  background: linear-gradient(135deg, #0ea5e9, #14b8a6);
  color: #fff;
  box-shadow: 0 12px 24px rgba(14, 165, 233, 0.22);
}

.upload-entry-button:hover,
.upload-submit-button:hover {
  color: #fff;
  filter: brightness(1.03);
  transform: translateY(-1px);
}

.upload-entry-button :deep(.el-icon) {
  margin-right: 6px;
}

.upload-picker {
  display: flex;
  width: 100%;
  cursor: pointer;
  align-items: center;
  gap: 14px;
  border-radius: 16px;
  border: 1px dashed rgba(14, 165, 233, 0.45);
  background: linear-gradient(135deg, rgba(240, 249, 255, 0.95), rgba(240, 253, 250, 0.85));
  padding: 18px;
  transition: border-color 0.2s ease, box-shadow 0.2s ease, transform 0.2s ease;
}

.upload-picker:hover {
  border-color: rgba(20, 184, 166, 0.8);
  box-shadow: 0 12px 28px rgba(14, 165, 233, 0.12);
  transform: translateY(-1px);
}

.upload-picker-icon {
  display: inline-flex;
  height: 44px;
  width: 44px;
  flex: none;
  align-items: center;
  justify-content: center;
  border-radius: 14px;
  background: linear-gradient(135deg, #0ea5e9, #14b8a6);
  color: #fff;
  font-size: 22px;
}

.upload-submit-button {
  border: 0;
  border-radius: 999px;
  padding: 0 22px;
  background: linear-gradient(135deg, #0ea5e9, #14b8a6);
  color: #fff;
  box-shadow: 0 10px 22px rgba(20, 184, 166, 0.2);
}
</style>
