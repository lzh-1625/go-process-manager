<template>
  <div v-if="loading" class="h-full d-flex flex-grow-1 align-center justify-center" style="min-height: 400px">
    <v-progress-circular indeterminate color="primary"></v-progress-circular>
  </div>

  <div v-else>
    <h6 class="text-h6 font-weight-bold pa-5 d-flex align-center">
      <v-icon color="primary" class="mr-2">mdi-format-list-checks</v-icon>
      <span class="flex-fill">{{ $t('taskPage.title') }}</span>
      <v-btn icon variant="text" size="small" :aria-label="$t('common.refresh')" @click="refreshTasks">
        <v-icon>mdi-refresh</v-icon>
      </v-btn>
      <v-btn color="primary" variant="tonal" size="small" @click="addTaskBefore">
        <v-icon left>mdi-plus</v-icon>
        {{ $t('taskPage.newTask') }}
      </v-btn>
    </h6>

    <v-table class="pa-3">
      <thead>
        <tr>
          <th class="text-left" v-for="header in headers" :key="header.title">
            {{ header.title }}
          </th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="item in paginatedTasks" :key="item.id">
          <td class="font-weight-bold">
            <v-chip color="primary" size="small" class="font-weight-bold">
              {{ item.id }}
            </v-chip>
          </td>
          <td class="font-weight-bold">{{ item.name }}</td>
          <td>{{ item.nextId === null ? "-" : item.nextId }}</td>
          <td>
            <code v-if="item.cron">{{ item.cron }}</code>
            <span v-else class="text-secondary">-</span>
          </td>
          <td>{{ formatStartTime(item.startTime) }}</td>
          <td>
            <v-icon :icon="item.running ? 'mdi-progress-clock' : 'mdi-stop-circle-outline'"
              :color="item.running ? 'success' : 'secondary'" size="small" />
            {{ $t(item.running ? 'taskPage.conditionRunning' : 'taskPage.conditionStopped') }}
          </td>
          <td>
            <v-switch color="primary" :disabled="item.running || pendingEdits.has(item.id)"
              @change="($event.target as HTMLInputElement).checked = item.enable"
              :model-value="item.enable" @update:model-value="edit(item, 'enable', $event)" density="compact" inset
              hide-details></v-switch>
          </td>
          <td>
            <v-switch color="primary" :disabled="item.running || pendingEdits.has(item.id)"
              @change="($event.target as HTMLInputElement).checked = item.apiEnable"
              :model-value="item.apiEnable" @update:model-value="edit(item, 'apiEnable', $event)" density="compact" inset
              hide-details></v-switch>
          </td>
          <td>
            <v-btn icon variant="text" size="small" :aria-label="$t(item.running ? 'taskPage.eventStop' : 'taskPage.eventStart')"
              @click="item.running ? stopTask(item) : startTask(item)">
              <v-icon :icon="item.running ? 'mdi-stop' : 'mdi-play'" />
            </v-btn>
            <v-btn icon variant="text" size="small" color="warning" :aria-label="$t('taskPage.editTask')" @click="editTaskBefore(item)">
              <v-icon icon="mdi-pencil" />
            </v-btn>
            <v-btn icon variant="text" size="small" color="error" :aria-label="$t('common.delete')" @click="deleteTarget = item">
              <v-icon icon="mdi-delete" />
            </v-btn>
          </td>
        </tr>
        <tr v-if="taskData.length === 0">
          <td colspan="9" class="text-center text-secondary pa-8">
            {{ $t('common.noData') }}
          </td>
        </tr>
      </tbody>
    </v-table>

    <div class="text-center pa-4">
      <v-pagination v-model="currentPage" :length="totalPages" :total-visible="7" density="compact"
        @update:model-value="handlePageChange"></v-pagination>
      <div class="mt-2 text-caption text-secondary">
        {{ $t('taskPage.totalTasks', { n: taskData.length }) }}
      </div>
    </div>
  </div>


  <v-dialog :model-value="!!deleteTarget" :persistent="deleting" max-width="480" @update:model-value="deleteTarget = null">
    <v-card class="rounded-xl">
      <v-card-title class="text-h6">{{ $t('common.delete') }}</v-card-title>
      <v-divider />
      <v-card-text>{{ $t('taskPage.confirmDelete', { name: deleteTarget?.name }) }}</v-card-text>
      <v-card-actions class="justify-end pa-4">
        <v-btn :disabled="deleting" @click="deleteTarget = null">{{ $t('common.cancel') }}</v-btn>
        <v-btn color="error" :loading="deleting" @click="deleteTask">{{ $t('common.delete') }}</v-btn>
      </v-card-actions>
    </v-card>
  </v-dialog>

  <v-dialog v-model="taskDialog" :persistent="saving" max-width="600px">
    <v-card class="rounded-xl">
      <v-card-title class="text-h6 font-weight-medium">
        {{ isAdd ? $t('taskPage.addTask') : $t('taskPage.editTask') }}
      </v-card-title>

      <v-divider></v-divider>

      <v-card-text class="pt-6">
        <v-progress-linear v-if="loadingDetail" indeterminate color="primary" />
        <v-container v-else fluid>
          <v-row dense>
            <v-col cols="12" sm="12">
              <v-text-field :label="$t('taskPage.taskName')" variant="outlined" density="comfortable"
                v-model="taskForm.name" />
            </v-col>

            <v-col cols="12" sm="6">
              <v-autocomplete :label="$t('taskPage.judgeTarget')" item-title="name" item-value="value"
                variant="outlined" density="comfortable" :items="processSelect" v-model="taskForm.processId" />
            </v-col>

            <v-col cols="12" sm="6">
              <v-autocomplete :disabled="taskForm.processId == null" :label="$t('taskPage.judgeCondition')"
                item-title="name" item-value="value" variant="outlined" density="comfortable" :items="conditionSelect"
                v-model="taskForm.condition" />
            </v-col>

            <v-col cols="12" sm="6">
              <v-autocomplete :label="$t('taskPage.operationTarget')" item-title="name" item-value="value"
                variant="outlined" density="comfortable" :items="processSelect" v-model="taskForm.operationTarget" />
            </v-col>

            <v-col cols="12" sm="6">
              <v-autocomplete :disabled="taskForm.operationTarget == null" :label="$t('taskPage.executeOperation')"
                item-title="name" item-value="value" variant="outlined" density="comfortable" :items="operationSelect"
                v-model="taskForm.operation" />
            </v-col>

            <v-col cols="12" sm="6">
              <v-autocomplete :label="$t('taskPage.triggerTarget')" item-title="name" item-value="value"
                variant="outlined" density="comfortable" :items="processSelect" v-model="taskForm.triggerTarget" />
            </v-col>

            <v-col cols="12" sm="6">
              <v-autocomplete :disabled="taskForm.triggerTarget == null" :label="$t('taskPage.triggerEvent')"
                item-title="name" item-value="value" variant="outlined" density="comfortable" :items="eventSelect"
                v-model="taskForm.triggerEvent" />
            </v-col>

            <v-col cols="12" sm="6">
              <v-autocomplete :label="$t('taskPage.nextTask')" item-title="name" item-value="value" variant="outlined"
                density="comfortable" :items="taskSelect" v-model="taskForm.nextId" />
            </v-col>

            <v-col cols="12" sm="6">
              <v-text-field :label="$t('taskPage.cronJob')" variant="outlined" density="comfortable"
                placeholder="* * * * *" v-model="taskForm.cron" />
            </v-col>

            <v-col cols="12" v-if="!isAdd">
              <v-text-field label="API" variant="outlined" density="comfortable" readonly :model-value="apiUrl"
                append-inner-icon="mdi-content-copy" @click:append-inner="copyToClipboard">
                <template v-slot:append>
                  <v-btn v-if="taskForm?.key == null" @click="changeApi" color="primary" variant="tonal" size="small"
                    icon="mdi-plus">
                  </v-btn>
                  <v-btn v-else @click="changeApi" color="primary" variant="tonal" size="small" icon="mdi-refresh">
                  </v-btn>
                </template>
              </v-text-field>
            </v-col>
          </v-row>
        </v-container>
      </v-card-text>

      <v-divider></v-divider>

      <v-card-actions class="justify-end pa-4">
        <v-btn variant="text" :disabled="saving" @click="taskDialog = false">{{ $t('common.cancel') }}</v-btn>
        <v-btn color="primary" :disabled="loadingDetail" :loading="saving" @click="submit">{{ $t('common.confirm') }}</v-btn>
      </v-card-actions>
    </v-card>
  </v-dialog>
</template>

<script setup lang="ts">
import { computed } from "vue";
import { ref, onMounted } from "vue";
import { useI18n } from "vue-i18n";
import { getProcessList } from "~/src/api/process";
import {
  addTask,
  changeTaskKey,
  editTask,
  getTaskAll,
  GetTaskByID,
  deleteTaskById,
  startTaskById,
  stopTaskById,
} from "~/src/api/task";
import { useSnackbarStore } from "~/src/stores/snackbarStore";
import axios from "axios";
import { onBeforeUnmount } from "vue";
import { TaskItem } from "~/src/types/tassk/task";
import type { ProcessItem } from "~/src/types/process/process";

const { t } = useI18n();
const snackbarStore = useSnackbarStore();

const taskDialog = ref(false);
const taskForm = ref<Partial<TaskItem>>({});
const isAdd = ref(false);

const loadingDetail = ref(false);
const saving = ref(false);
const deleteTarget = ref<TaskItem | null>(null);
const deleting = ref(false);
let detailRequest = 0;
const processes = ref<ProcessItem[]>([]);
const processSelect = computed(() => [
  ...processes.value
    .filter((process) => !process.node)
    .map((process) => ({ name: process.name, value: process.uuid })),
  { name: t("common.none"), value: null },
]);
const conditionMap = {
  0: "taskPage.conditionRunning",
  1: "taskPage.conditionStopped",
  2: "taskPage.conditionError",
  3: "taskPage.conditionUnconditional",
};
const operationMap = {
  0: "taskPage.opAsyncStart",
  1: "taskPage.opAsyncStop",
  2: "taskPage.opCompleteStart",
  3: "taskPage.opCompleteStop",
  4: "taskPage.opRestart",
};
const eventMap = {
  0: "taskPage.eventStop",
  1: "taskPage.eventStart",
  2: "taskPage.eventException",
};

const translatedOptions = (labels: Record<number, string>) =>
  Object.entries(labels).map(([value, key]) => ({ name: t(key), value: Number(value) }));
const operationSelect = computed(() => translatedOptions(operationMap));
const eventSelect = computed(() => translatedOptions(eventMap));
const conditionSelect = computed(() => translatedOptions(conditionMap));

const urlBase = ref(`${window.location.origin}/api/task/api-key/`);

const version = ref(0);
const headers = computed(() => [
  { title: t("taskPage.taskId"), key: "id" },
  { title: t("taskPage.taskName"), key: "name" },
  { title: t("taskPage.nextStepId"), key: "nextId" },
  { title: t("taskPage.cronJob"), key: "cron" },
  { title: t("taskPage.startTime"), key: "startTime" },
  { title: t("taskPage.status"), key: "running" },
  { title: t("taskPage.enableCron"), key: "enable" },
  { title: t("taskPage.enableApi"), key: "apiEnable" },
  {
    title: t("common.operation"),
    key: "operate",
    headerProps: { style: "min-width: 150px;" },
  },
]);
const apiUrl = computed(() =>
  taskForm.value?.key ? urlBase.value + taskForm.value.key : t("taskPage.noApi")
);

const taskData = ref<TaskItem[]>([]);
const taskSelect = computed(() => [
  ...taskData.value.map(({ id }) => ({ name: String(id), value: id })),
  { name: t("common.none"), value: null },
]);
const loading = ref(false);

const currentPage = ref(1);
const pageSize = ref(10);

const totalPages = computed(() => {
  return Math.ceil(taskData.value.length / pageSize.value);
});

const paginatedTasks = computed(() => {
  const start = (currentPage.value - 1) * pageSize.value;
  const end = start + pageSize.value;
  return taskData.value.slice(start, end);
});

const handlePageChange = (page: number) => {
  currentPage.value = page;
};

const formatStartTime = (v: Date) => {
  if (!v) return "-";
  try {
    if (Number.isNaN(v.getTime())) return v;
    return v.toLocaleString();
  } catch {
    return v;
  }
};

onMounted(() => {
  refreshTasks();
});

const addTaskBefore = () => {
  detailRequest++;
  loadingDetail.value = false;
  isAdd.value = true;
  taskForm.value = {};
  taskDialog.value = true;
};

const editTaskBefore = async (row: TaskItem) => {
  const request = ++detailRequest;
  isAdd.value = false;
  taskForm.value = {};
  loadingDetail.value = true;
  taskDialog.value = true;
  try {
    const { data } = await GetTaskByID(row.id);
    if (request !== detailRequest || !taskDialog.value) return;
    if (data?.id !== row.id) {
      snackbarStore.showErrorMessage(t("common.loadFailed"));
      taskDialog.value = false;
      return;
    }
    taskForm.value = { ...data, processId: data.processId || undefined, operationTarget: data.operationTarget || undefined };
  } catch {
    if (request === detailRequest) taskDialog.value = false;
  } finally {
    if (request === detailRequest) loadingDetail.value = false;
  }
};

const deleteTask = async () => {
  if (!deleteTarget.value || deleting.value) return;
  deleting.value = true;
  try {
    const { code } = await deleteTaskById(deleteTarget.value.id);
    if (code === 0) {
      deleteTarget.value = null;
      snackbarStore.showSuccessMessage(t("common.deleteSuccess"));
    }
  } catch {
    // The API interceptor displays the error. Keep the target available for retry.
  } finally {
    deleting.value = false;
  }
};

const copyToClipboard = () => {
  if (!taskForm.value?.key) return;
  navigator.clipboard
    .writeText(urlBase.value + taskForm.value.key)
    .then(() => {
      snackbarStore.showSuccessMessage(t("common.copySuccess"));
    })
    .catch((err) => {
      console.error("复制失败:", err);
    });
};
let pollController: AbortController | undefined;
let retryTimer: ReturnType<typeof setTimeout> | undefined;
const stopPolling = () => {
  pollController?.abort();
  clearTimeout(retryTimer);
};
onBeforeUnmount(stopPolling);

const pollTasks = async (signal: AbortSignal) => {
  while (!signal.aborted) {
    try {
      const response = await axios.get("/api/task/all/wait", {
        signal,
        headers: { Authorization: "bearer " + localStorage.getItem("token"), Version: version.value },
      });
      if (signal.aborted) return;
      version.value = Number(response.headers.version ?? 0);
      taskData.value = response.data.data ?? [];
    } catch (error) {
      if (signal.aborted) return;
      if (axios.isAxiosError(error) && [401, 403].includes(error.response?.status ?? 0)) return;
      retryTimer = setTimeout(() => pollTasks(signal), 1000);
      return;
    }
  }
};

const refreshTasks = async () => {
  stopPolling();
  pollController = new AbortController();
  const { signal } = pollController;
  loading.value = true;
  getProcessList().then(({ data }) => {
    if (!signal.aborted) processes.value = data ?? [];
  }).catch(() => { /* The API interceptor reports failures. */ });
  try {
    const { data } = await getTaskAll();
    if (!signal.aborted) taskData.value = data ?? [];
  } catch {
    // Polling also recovers a failed initial load.
  } finally {
    if (!signal.aborted) {
      loading.value = false;
      void pollTasks(signal);
    }
  }
};

const pendingEdits = ref(new Set<number>());
const edit = async (item: TaskItem, field: "enable" | "apiEnable", value: boolean | null) => {
  if (value === null || item.running || pendingEdits.value.has(item.id)) return;
  pendingEdits.value.add(item.id);
  try {
    const { code } = await editTask({ ...item, [field]: value });
    if (code === 0) {
      item[field] = value;
      snackbarStore.showSuccessMessage(t("common.editSuccess"));
    }
  } catch {
    // Keep the server-confirmed switch value.
  } finally {
    pendingEdits.value.delete(item.id);
  }
};

const startTask = (item: TaskItem) => {
  startTaskById(item.id).then((res) => {
    if (res.code === 0) {
      snackbarStore.showSuccessMessage(t("common.operationSuccess"));
    }
  });
};
const stopTask = (item: TaskItem) => {
  stopTaskById(item.id).then((res) => {
    if (res.code === 0) {
      snackbarStore.showSuccessMessage(t("common.operationSuccess"));
    }
  });
};

const changeApi = async () => {
  const { id } = taskForm.value;
  if (!id) return;
  const request = detailRequest;
  const res = await changeTaskKey(id);
  if (res.code !== 0 || request !== detailRequest || !taskDialog.value) return;
  snackbarStore.showSuccessMessage(t("taskPage.apiUpdateSuccess"));
  const { data } = await GetTaskByID(id);
  if (data?.id === id && request === detailRequest) taskForm.value.key = data.key;
};

const submit = async () => {
  if (saving.value || loadingDetail.value || (!isAdd.value && !taskForm.value.id)) return;
  saving.value = true;
  try {
    const saveTask = isAdd.value ? addTask : editTask;
    const { code } = await saveTask(taskForm.value);
    if (code === 0) {
      taskDialog.value = false;
      snackbarStore.showSuccessMessage(t(isAdd.value ? "taskPage.addSuccess" : "common.editSuccess"));
    }
  } catch {
    // The API interceptor displays the error. Preserve the draft for retry.
  } finally {
    saving.value = false;
  }
};
</script>

<style lang="scss" scoped>
code {
  font-size: 0.85rem;
  background: rgba(0, 0, 0, 0.04);
  padding: 2px 6px;
  border-radius: 4px;
}
</style>
