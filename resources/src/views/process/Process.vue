<template>
  <v-container fluid class="py-6 px-8 rounded-lg">
    <div v-if="processData?.length" class="toolbar">
      <component :is="xs ? VBottomSheet : VMenu" v-model="filterOpen"
        v-bind="xs ? {} : { location: 'bottom end', offset: 6, closeOnContentClick: false }">
        <template #activator="{ props }">
          <v-btn v-bind="props" variant="text" prepend-icon="mdi-filter-variant"
            :color="activeFilters ? 'primary' : undefined">
            {{ $t("processPage.filter") }}{{ activeFilters ? ` · ${activeFilters}` : "" }}
          </v-btn>
        </template>
        <v-card class="pa-4" :width="xs ? '100%' : 300">
          <v-text-field v-model="nameFilter" :label="$t('processCreatePage.processName')"
            prepend-inner-icon="mdi-magnify" variant="outlined" density="compact"
            clearable hide-details class="mb-4" />
          <v-select v-model="nodeFilter" :items="nodeOptions" :label="$t('processPage.node')"
            variant="outlined" density="compact" clearable hide-details />
          <div class="d-flex justify-space-between mt-3">
            <v-btn variant="text" :disabled="!activeFilters" @click="clearFilters">
              {{ $t("processPage.clearFilters") }}
            </v-btn>
            <v-btn variant="text" color="primary" @click="filterOpen = false">{{ $t("common.close") }}</v-btn>
          </div>
        </v-card>
      </component>
    </div>

    <!-- 主体网格 -->
    <div v-if="visibleProcesses.length" class="flex-grid">
      <v-card v-for="(i, v) in visibleProcesses" :key="processKey(i)" class="responsive-box">
        <ProcessCard :data="i" :index="v" />
      </v-card>
    </div>

    <div v-else-if="processData?.length" class="text-center py-12">
      <p class="mb-3">{{ $t("processPage.noMatches") }}</p>
      <v-btn variant="text" color="primary" @click="clearFilters">{{ $t("processPage.clearFilters") }}</v-btn>
    </div>

    <!-- 空状态界面 -->
    <v-card v-else-if="initFirst" class="pa-12 rounded-2xl elevation-2 text-center" style="min-height: 400px">
      <div class="d-flex flex-column align-center justify-center" style="height: 100%">
        <v-icon size="120" color="grey-lighten-1" class="mb-6">
          mdi-application-outline
        </v-icon>
        <h3 class="text-h5 font-weight-medium text-grey-darken-1 mb-3">
          {{ $t('processPage.noProcess') }}
        </h3>
        <p class="text-body-1 text-grey mb-8">{{ $t('processPage.createFirst') }}</p>
        <v-btn v-permission="0" size="large" color="primary" variant="elevated" class="rounded-lg px-8" elevation="4"
          @click="processCreateComponent?.createProcessDialog()">
          <v-icon start size="large" v-permission="1">mdi-plus-circle</v-icon>
          {{ $t('processPage.createProcess') }}
        </v-btn>
      </div>
    </v-card>
  </v-container>

  <!-- 右下角悬浮按钮组 -->
  <div class="fab-wrapper">
    <v-speed-dial v-model="fab" location="bottom end" direction="top" transition="slide-y-reverse-transition"
      :open-on-hover="false">
      <template v-slot:activator="{ props: activatorProps }">
        <v-btn v-bind="activatorProps" color="primary" size="large" icon elevation="8" class="fab-main">
          <v-icon v-if="!fab" size="28">mdi-menu</v-icon>
          <v-icon v-else size="28">mdi-close</v-icon>
        </v-btn>
      </template>

      <v-tooltip location="start" :text="$t('processPage.createProcess')">
        <template v-slot:activator="{ props: tooltipProps }">
          <v-btn v-permission="0" v-bind="tooltipProps" icon color="primary" size="default" elevation="6"
            @click="handleCreateClick" class="fab-action">
            <v-icon size="24">mdi-plus-circle</v-icon>
          </v-btn>
        </template>
      </v-tooltip>

      <v-tooltip location="start" :text="$t('processPage.startAll')">
        <template v-slot:activator="{ props: tooltipProps }">
          <v-btn v-bind="tooltipProps" icon color="success" size="default" elevation="6" :loading="startingAll"
            :disabled="!localProcessCount" @click="confirmStartAll" class="fab-action">
            <v-icon size="24">mdi-play-circle</v-icon>
          </v-btn>
        </template>
      </v-tooltip>

      <v-tooltip location="start" :text="$t('processPage.stopAll')">
        <template v-slot:activator="{ props: tooltipProps }">
          <v-btn v-bind="tooltipProps" icon color="error" size="default" elevation="6" :loading="killingAll"
            :disabled="!localProcessCount" @click="confirmKillAll" class="fab-action">
            <v-icon size="24">mdi-stop-circle</v-icon>
          </v-btn>
        </template>
      </v-tooltip>
    </v-speed-dial>
  </div>

  <ProcessCreate ref="processCreateComponent"></ProcessCreate>

  <!-- 全部启动确认对话框 -->
  <v-dialog v-model="startAllDialog" max-width="480">
    <v-card class="rounded-xl">
      <v-card-title class="text-h6 font-weight-medium d-flex align-center">
        <v-icon color="success" class="mr-2">mdi-play-circle</v-icon>
        {{ $t('processPage.confirmStartAll') }}
      </v-card-title>

      <v-divider></v-divider>

      <v-card-text class="pt-6">
        <div class="text-body-1 mb-3">{{ $t('processPage.confirmStartAllMsg') }}</div>
        <div class="text-caption text-secondary">
          {{ $t('processPage.localProcessCount', { n: localProcessCount }) }}
        </div>
      </v-card-text>

      <v-divider></v-divider>

      <v-card-actions class="justify-end pa-4">
        <v-btn text @click="startAllDialog = false">{{ $t('common.cancel') }}</v-btn>
        <v-btn color="success" :disabled="!localProcessCount || startingAll" @click="executeStartAll">{{ $t('processPage.confirmStart') }}</v-btn>
      </v-card-actions>
    </v-card>
  </v-dialog>

  <!-- 全部停止确认对话框 -->
  <v-dialog v-model="killAllDialog" max-width="480">
    <v-card class="rounded-xl">
      <v-card-title class="text-h6 font-weight-medium d-flex align-center">
        <v-icon color="error" class="mr-2">mdi-stop-circle</v-icon>
        {{ $t('processPage.confirmStopAll') }}
      </v-card-title>

      <v-divider></v-divider>

      <v-card-text class="pt-6">
        <div class="text-body-1 mb-3">
          {{ $t('processPage.confirmStopAllMsg') }}
        </div>
        <div class="text-caption text-error">
          {{ $t('processPage.localProcessCount', { n: localProcessCount }) }}
        </div>
      </v-card-text>

      <v-divider></v-divider>

      <v-card-actions class="justify-end pa-4">
        <v-btn text @click="killAllDialog = false">{{ $t('common.cancel') }}</v-btn>
        <v-btn color="error" :disabled="!localProcessCount || killingAll" @click="executeKillAll">{{ $t('processPage.confirmStop') }}</v-btn>
      </v-card-actions>
    </v-card>
  </v-dialog>
</template>

<script setup lang="ts">
import { useDisplay } from "vuetify";
import { VBottomSheet, VMenu } from "vuetify/components";
import { useI18n } from "vue-i18n";
import ProcessCard from "@/components/process/ProcessCard.vue";
import axios from "axios";
import {
  getProcessList,
  killProcessAll,
  startProcessAll,
} from "~/src/api/process";
import ProcessCreate from "~/src/components/process/ProcessCreate.vue";
import { useSnackbarStore } from "~/src/stores/snackbarStore";
import { ProcessItem } from "~/src/types/process/process";
import {
  detectProcessChanges,
  processKey,
  type ProcessChange,
} from "~/src/utils/processNotifications";
type CreateHandle = {
  createProcessDialog: () => void;
  test: () => void;
};
const processCreateComponent = ref<CreateHandle | null>(null);
const processData = ref<ProcessItem[]>();
const localProcessCount = computed(() => processData.value?.filter(item => !item.node).length ?? 0);

const { t } = useI18n();
const { xs } = useDisplay();
const filterOpen = ref(false);
const nameFilter = ref<string | null>("");
const nodeFilter = ref<string | null>(null);
const query = computed(() => (nameFilter.value ?? "").trim().toLowerCase());
const activeFilters = computed(() => Number(Boolean(query.value)) + Number(nodeFilter.value !== null));
const nodeOptions = computed(() =>
  [...new Set((processData.value ?? []).map(item => item.node ?? ""))].map(node => ({
    title: node || t("processPage.localNode"),
    value: node,
  })),
);
const visibleProcesses = computed(() => (processData.value ?? []).filter(item =>
  (nodeFilter.value === null || (item.node ?? "") === nodeFilter.value) &&
  item.name.toLowerCase().includes(query.value),
));
const clearFilters = () => {
  nameFilter.value = "";
  nodeFilter.value = null;
};

const snackbarStore = useSnackbarStore();
const startingAll = ref(false);
const killingAll = ref(false);
const startAllDialog = ref(false);
const killAllDialog = ref(false);
const fab = ref(false);
const initFirst = ref(false);

const version = ref(0);
let previousProcessData: ProcessItem[] | null = null;

const sortProcessData = (items?: ProcessItem[]) =>
  [...(items || [])].sort(
    (a, b) =>
      (a.node ?? "").localeCompare(b.node ?? "") || a.name.localeCompare(b.name),
  );

const snapshotProcessData = (items: ProcessItem[]) =>
  items.map((item) => ({
    ...item,
    state: { ...item.state },
  }));

const notifyProcessChange = (change: ProcessChange) => {
  switch (change.type) {
    case "created":
      snackbarStore.showSuccessMessage(
        t("processPage.processCreated", { name: change.name }),
      );
      break;
    case "deleted":
      snackbarStore.showInfoMessage(
        t("processPage.processDeleted", { name: change.name }),
      );
      break;
    case "started":
      snackbarStore.showSuccessMessage(
        t("processPage.processStarted", { name: change.name }),
      );
      break;
    case "stopping":
      snackbarStore.showInfoMessage(
        t("processPage.processStopping", { name: change.name }),
      );
      break;
    case "waitingRestart":
      snackbarStore.showInfoMessage(
        t("processPage.processWaitingRestart", { name: change.name }),
      );
      break;
    case "stopped":
      snackbarStore.showInfoMessage(
        t("processPage.processStopped", { name: change.name }),
      );
      break;
    case "warning":
      snackbarStore.showWarningMessage(
        t("processPage.processWarning", {
          name: change.name,
          info: change.info || t("processPage.warningNoDetails"),
        }),
      );
      break;
  }
};

const initProcessData = () => {
  getProcessList().then((e) => {
    const nextProcessData = sortProcessData(e.data);
    processData.value = nextProcessData;
    previousProcessData = snapshotProcessData(nextProcessData);
    initFirst.value = true;
    getProcessListWait();
  });
};

// 显示启动确认对话框
const confirmStartAll = () => {
  if (!localProcessCount.value) return;
  fab.value = false; // 关闭悬浮按钮菜单
  startAllDialog.value = true;
};

// 显示停止确认对话框
const confirmKillAll = () => {
  if (!localProcessCount.value) return;
  fab.value = false; // 关闭悬浮按钮菜单
  killAllDialog.value = true;
};

// 处理创建按钮点击
const handleCreateClick = () => {
  fab.value = false; // 关闭悬浮按钮菜单
  processCreateComponent.value?.createProcessDialog();
};

// 执行全部启动
const executeStartAll = () => {
  startAllDialog.value = false;
  if (!localProcessCount.value || startingAll.value) return;
  startingAll.value = true;
  startProcessAll()
    .then((e) => {
      if (e.code !== 0) {
        snackbarStore.showErrorMessage(t("processPage.startFailed"));
      }
    })
    .catch(() => {
      snackbarStore.showErrorMessage(t("processPage.startError"));
    })
    .finally(() => {
      startingAll.value = false;
    });
};

// 执行全部停止
const executeKillAll = () => {
  killAllDialog.value = false;
  if (!localProcessCount.value || killingAll.value) return;
  killingAll.value = true;
  killProcessAll()
    .then((e) => {
      if (e.code !== 0) {
        snackbarStore.showErrorMessage(t("processPage.stopFailed"));
      }
    })
    .catch(() => {
      snackbarStore.showErrorMessage(t("processPage.stopError"));
    })
    .finally(() => {
      killingAll.value = false;
    });
};

let cancelTokenSource: any;
let retryTimer: ReturnType<typeof setTimeout> | null = null;

const clearRetryTimer = () => {
  if (retryTimer) {
    clearTimeout(retryTimer);
    retryTimer = null;
  }
};

const retryProcessListWait = () => {
  clearRetryTimer();
  retryTimer = setTimeout(() => {
    retryTimer = null;
    getProcessListWait();
  }, 1000);
};

onBeforeUnmount(() => {
  clearRetryTimer();
  if (cancelTokenSource) {
    cancelTokenSource.cancel("组件已销毁，取消请求");
  }
});

const getProcessListWait = () => {
  cancelTokenSource = axios.CancelToken.source();
  axios
    .get("/api/processes/wait", {
      cancelToken: cancelTokenSource.token,
      headers: {
        Authorization: "bearer " + localStorage.getItem("token"),
        Version: version.value,
      },
    })
    .then((response) => {
      clearRetryTimer();
      version.value = parseInt(response.headers?.version || "0");
      const nextProcessData = sortProcessData(response.data.data);
      if (previousProcessData) {
        detectProcessChanges(previousProcessData, nextProcessData).forEach(
          notifyProcessChange,
        );
      }
      processData.value = nextProcessData;
      previousProcessData = snapshotProcessData(nextProcessData);
      getProcessListWait();
    })
    .catch((error) => {
      if (axios.isCancel(error)) {
        return;
      }

      console.error("请求错误:", error);
      retryProcessListWait();
    });
};
onMounted(() => {
  initProcessData();
});
</script>

<style scoped>
/* 悬浮按钮包装器 - 固定定位 */
.fab-wrapper {
  position: fixed;
  bottom: 24px;
  right: 24px;
  z-index: 1000;
}

/* 确保 v-speed-dial 不会改变位置 */
.fab-wrapper :deep(.v-speed-dial) {
  position: relative !important;
}

/* 子按钮列表 */
.fab-wrapper :deep(.v-speed-dial__list) {
  position: absolute !important;
  bottom: 76px !important;
  right: 0 !important;
  align-items: flex-end !important;
}

.fab-main {
  width: 64px !important;
  height: 64px !important;
  border-radius: 50% !important;
  transition: transform 0.3s ease, box-shadow 0.3s ease, rotate 0.3s ease !important;
}

.fab-main:hover {
  transform: scale(1.1) !important;
  box-shadow: 0 12px 28px rgba(0, 0, 0, 0.25) !important;
}

/* 悬浮按钮打开时的旋转动画 */
.fab-wrapper :deep(.v-speed-dial--active .v-btn--icon) {
  rotate: 45deg;
}

.fab-action {
  margin-bottom: 12px !important;
  transition: transform 0.2s ease, box-shadow 0.2s ease !important;
}

.fab-action:hover {
  transform: scale(1.15) !important;
  box-shadow: 0 8px 20px rgba(0, 0, 0, 0.2) !important;
}

/* 工具栏样式 */
.toolbar {
  display: flex;
  justify-content: flex-end;
  /* 靠右对齐 */
  gap: 10px;
  margin-bottom: 20px;
  padding: 4px 0;
}

/* 原来的网格样式 */
.flex-grid {
  display: flex;
  flex-wrap: wrap;
  justify-content: space-between;
  gap: 80px;
}

.responsive-box {
  flex: 1 1 300px;
  min-width: 300px;
  max-width: 100%;
  border-radius: 16px;
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.08);
  text-align: center;
  padding: 10px;
  transition: transform 0.2s ease, box-shadow 0.2s ease;
}

.responsive-box:hover {
  box-shadow: 0 8px 20px rgba(0, 0, 0, 0.15);
}
</style>
