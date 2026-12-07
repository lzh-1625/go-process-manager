<script setup lang="ts">
import { ProcessItem, ProcessState } from "~/src/types/process/process";
import { useI18n } from "vue-i18n";
import { useTheme } from "vuetify";
import echarts from "@/plugins/echarts";
import TerminalPty from "./TerminalPty.vue";
import ProcessUserConnections from "./ProcessUserConnections.vue";
import {
  deleteProcessConfig,
  getContorl,
  killProcess,
  startProcess,
  createProcessShare,
} from "~/src/api/process";
import { useSnackbarStore } from "~/src/stores/snackbarStore";
import ProcessConfig from "./ProcessConfig.vue";
import { isProcessStartDisabled } from "~/src/utils/processState";
import { copyText } from "~/src/utils/clipboard";
import {
  CONTROL_DURATION_DEFAULT,
  isControlDuration,
} from "~/src/utils/controlDuration";
import { getChartTooltipOverflowBehavior } from "../dashboard/chartAppearance";

const { t } = useI18n();
const theme = useTheme();
const chartTextColor = computed(() =>
  theme.global.current.value.dark ? "#E7E9F6" : "#2F2B3D"
);
const chartTooltipStyle = computed(() =>
  theme.global.current.value.dark
    ? { backgroundColor: "#2B323B", borderColor: "#4A5072" }
    : { backgroundColor: "#FFFFFF", borderColor: "#D0D4F1" }
);
const chartElement = ref<HTMLDivElement | null>(null);
let chartInstance: echarts.ECharts | null = null;

const snackbarStore = useSnackbarStore();
const stopLoading = ref(false);
const initEChart = () => {
  if (!chartElement.value) return;
  props.data.usage.cpu = (props.data.usage.cpu ?? [0, 0]).map((num) =>
    parseFloat(num.toFixed(2))
  );
  props.data.usage.mem = (props.data.usage.mem ?? [0, 0]).map((num) =>
    parseFloat(num.toFixed(2))
  );
  const cpu = props.data.usage.cpu[props.data.usage.cpu.length - 1] ?? "-";
  const mem = props.data.usage.mem[props.data.usage.mem.length - 1] ?? "-";
  var myChart = echarts.init(chartElement.value);
  var option = {
    tooltip: {
      trigger: "axis",
      ...chartTooltipStyle.value,
      ...getChartTooltipOverflowBehavior(),
      textStyle: {
        color: chartTextColor.value,
      },
    },
    legend: {
      data: ["CPU", "Memery"],
      textStyle: {
        color: chartTextColor.value,
      },
    },
    animationDuration: 2000,
    grid: {
      left: "0%",
      right: "0%", // 原来 4%，改成更大
      bottom: "3%",
      containLabel: true,
    },
    xAxis: {
      type: "category",
      boundaryGap: false,
      show: false,
      data: props.data.usage.time,
    },
    yAxis: [
      {
        type: "value",
        name: "CPU(" + cpu + "%)",
        min: 0, // 设置CPU的y轴最小值为10
        max: props.data.usage.cpuCapacity,
        minInterval: 0.1,
        nameTextStyle: { color: chartTextColor.value },
        axisLabel: { color: chartTextColor.value },
        splitLine: {
          show: false,
        },
        axisLine: { show: false },
        axisTick: { show: false },
      },
      {
        type: "value",
        name: "Memery(" + (mem / 1024).toFixed(2) + "MB)",
        max: parseFloat((props.data.usage.memCapacity / 1024).toFixed(2)),
        nameTextStyle: { color: chartTextColor.value },
        axisLabel: { color: chartTextColor.value },
        axisLine: { show: false },
        axisTick: { show: false },
        splitLine: { show: false },
      },
    ],
    series: [
      {
        name: "CPU",
        type: "line",
        data: props.data.usage.cpu,
        yAxisIndex: 0,
        showSymbol: false,
        lineStyle: {
          color: "#4ee5b9",
        },
        itemStyle: {
          color: "#4ee5b9",
        },
      },
      {
        name: "Memery",
        type: "line",
        data: props.data.usage.mem.map((num) =>
          parseFloat((num / 1024).toFixed(2))
        ),
        yAxisIndex: 1,
        showSymbol: false,
        lineStyle: {
          color: "#ffe17e",
        },
        itemStyle: {
          color: "#ffe17e",
        },
      },
    ],
  };
  if (props.data.cgroupEnable) {
    if (props.data.cpuLimit) {
      (option.series as any).push({
        name: t("processCardPage.cpuLimit"),
        type: "line",
        yAxisIndex: 0,
        data: new Array(props.data.usage.time?.length ?? 0).fill(
          props.data.cpuLimit
        ),
        lineStyle: {
          type: "dashed",
          color: "#4ee5b9",
        },
        showSymbol: false,
      });
    }
    if (props.data.memoryLimit) {
      (option.series as any).push({
        name: t("processCardPage.memoryLimit"),
        type: "line",
        yAxisIndex: 1,
        data: new Array(props.data.usage.time?.length ?? 0).fill(
          props.data.memoryLimit
        ),
        lineStyle: {
          type: "dashed",
          color: "#ffe17e",
        },
        showSymbol: false,
      });
    }
  }
  myChart.setOption(option);
  chartInstance = myChart;
};

type WsHandle = {
  wsConnect: () => void;
};
const terminalComponent = ref<WsHandle | null>(null);

type ConfigHandle = {
  openConfigDialog: () => void;
};
const processConfigComponent = ref<ConfigHandle | null>(null);

const handleStart = () => {
  void startProcess(props.data.uuid, props.data.node);
};

const handleStop = () => {
  if (stopLoading.value && props.data.state.state !== 4) {
    return;
  }

  stopLoading.value = true;
  killProcess(props.data.uuid, props.data.state.state === 4, props.data.node).finally(() => {
    stopLoading.value = false;
  });
};

const handleResize = () => {
  chartInstance?.resize();
};

// 监听图表容器大小变化
let resizeObserver: ResizeObserver | null = null;

onMounted(() => {
  initEChart();

  // 监听窗口大小变化
  window.addEventListener("resize", handleResize);

  // 监听图表容器大小变化
  const chartEl = chartElement.value;
  if (chartEl) {
    resizeObserver = new ResizeObserver(() => {
      handleResize();
    });
    resizeObserver.observe(chartEl);
  }
});

watch(
  () => theme.global.current.value.dark,
  () => {
    chartInstance?.dispose();
    initEChart();
  }
);

onUnmounted(() => {
  window.removeEventListener("resize", handleResize);
  if (resizeObserver) {
    resizeObserver.disconnect();
  }
  // 销毁图表实例
  chartInstance?.dispose();
});

const props = defineProps<{
  data: ProcessItem;
}>();

const statusFields = [
  "status", "numThreads", "numFDs",
  "numCtxSwitchesVoluntary", "numCtxSwitchesInvoluntary",
  "ioReadBytes", "ioWriteBytes", "connections",
] as const;

const controlNow = ref(Date.now());
let controlExpiryTimer: ReturnType<typeof setTimeout> | null = null;

const clearControlExpiryTimer = () => {
  if (controlExpiryTimer) {
    clearTimeout(controlExpiryTimer);
    controlExpiryTimer = null;
  }
};

const scheduleControlExpiry = () => {
  clearControlExpiryTimer();
  controlNow.value = Date.now();

  const expiresAt = Date.parse(props.data.controlExpiredTime);
  if (!props.data.controller || !Number.isFinite(expiresAt)) {
    return;
  }

  const delay = expiresAt - controlNow.value;
  if (delay <= 0) {
    return;
  }

  controlExpiryTimer = setTimeout(() => {
    controlNow.value = Date.now();
    controlExpiryTimer = null;
  }, delay + 1);
};

watch(
  [() => props.data.controller, () => props.data.controlExpiredTime],
  scheduleControlExpiry,
  { immediate: true }
);

onUnmounted(clearControlExpiryTimer);

const hasValidController = computed(() => {
  const expiresAt = Date.parse(props.data.controlExpiredTime);
  return (
    !!props.data.controller &&
    Number.isFinite(expiresAt) &&
    expiresAt > controlNow.value
  );
});

const controlledByOther = computed(
  () =>
    hasValidController.value &&
    props.data.controller !== localStorage.getItem("name")
);

const terminalUnavailable = computed(
  () => props.data.startTime === "0001-01-01 00:00:00"
);

const canDelete = computed(
  () => props.data.state.state === 0 || props.data.state.state === 2
);

const controlDialog = ref(false);
const controlDuration = ref(CONTROL_DURATION_DEFAULT);
const isControlDurationValid = computed(() => isControlDuration(controlDuration.value));

const openControlDialog = () => {
  controlDuration.value = CONTROL_DURATION_DEFAULT;
  controlDialog.value = true;
};

const submitControl = () => {
  if (!isControlDurationValid.value) {
    return;
  }
  getContorl(props.data.uuid, controlDuration.value).then((e) => {
    if (e.code === 0) {
      controlDialog.value = false;
      snackbarStore.showSuccessMessage(t("processCardPage.controlSuccess"));
    }
  });
};

const deleteDialog = ref(false);
const deleting = ref(false);

const openDeleteDialog = () => {
  if (!canDelete.value) {
    return;
  }
  deleteDialog.value = true;
};

const del = () => {
  if (!canDelete.value || deleting.value) {
    return;
  }

  deleting.value = true;
  deleteProcessConfig(props.data.uuid).then((e) => {
    if (e.code === 0) {
      deleteDialog.value = false;
    }
  }).finally(() => {
    deleting.value = false;
  });
};

// 分享链接相关
const shareDialog = ref(false);
const shareForm = ref({
  minutes: 60,
  write: false,
});
const shareToken = ref("");
const shareUrl = ref("");

const openShareDialog = () => {
  shareDialog.value = true;
  shareToken.value = "";
  shareUrl.value = "";
  shareForm.value = {
    minutes: 60,
    write: false,
  };
};

const generateShareLink = () => {
  createProcessShare({
    pid: props.data.uuid,
    minutes: shareForm.value.minutes,
    write: shareForm.value.write,
  }).then((e) => {
    if (e.code === 0 && e.data) {
      shareToken.value = e.data.token;
      shareUrl.value = `${window.location.origin}/share?token=${e.data.token}`;
      snackbarStore.showSuccessMessage(t("processCardPage.createSuccess"));
    }
  });
};

const copyShareLink = async () => {
  if (await copyText(shareUrl.value)) {
    snackbarStore.showSuccessMessage(t("processCardPage.copySuccess"));
  } else {
    snackbarStore.showErrorMessage(t("processCardPage.copyFailed"));
  }
};

const copyToken = async () => {
  if (await copyText(shareToken.value)) {
    snackbarStore.showSuccessMessage(t("processCardPage.tokenCopySuccess"));
  } else {
    snackbarStore.showErrorMessage(t("processCardPage.copyFailed"));
  }
};
</script>

<template>
  <div class="chart-container" :class="{ 'has-node': props.data.node }">
    <!-- 顶部：进程名字 + 节点或菜单 -->
    <div class="header">
      <div class="top-left">
        <v-tooltip location="top">
          <template #activator="{ props: tooltipProps }">
            <span v-bind="tooltipProps" class="d-inline-flex" tabindex="0"
              role="img" :aria-label="t('processCardPage.runtime.status')">
              <v-icon v-if="data.state.state === ProcessState.Running || data.state.state === ProcessState.Starting"
                color="green" icon="mdi-checkbox-marked-circle" />
              <v-icon v-else-if="data.state.state === ProcessState.Stopped" color="red" icon="mdi-stop-circle" />
              <v-icon v-else-if="data.state.state === ProcessState.Stopping" color="orange" class="mdi-spin" icon="mdi-loading" />
              <v-icon v-else-if="data.state.state === ProcessState.WaitingRestart" color="orange" class="mdi-spin" icon="mdi-restart" />
              <v-icon v-else-if="data.state.state === ProcessState.Warning" color="yellow-accent-4" icon="mdi-alert-circle" />
            </span>
          </template>
          <div v-if="data.state.state === ProcessState.Warning && data.state.info">{{ data.state.info }}</div>
          <dl class="status-details">
            <template v-if="data.pid && data.pid > 0">
              <dt>PID</dt><dd>{{ data.pid }}</dd>
            </template>
            <template v-if="data.status">
              <template v-for="field in statusFields" :key="field">
                <dt>{{ t(`processCardPage.runtime.${field}`) }}</dt>
                <dd>{{ data.status[field] ?? "—" }}</dd>
              </template>
            </template>
          </dl>
          <div v-if="!data.status">{{ t("processCardPage.runtime.unavailable") }}</div>
        </v-tooltip>
        <span class="process-name text-truncate" :title="props.data.name">{{ props.data.name }}</span>
        <ProcessUserConnections :users="props.data.user" />
        <v-chip
          v-if="hasValidController"
          color="warning"
          variant="tonal"
          size="x-small"
          class="process-user-chip"
        >
          <v-icon size="10" class="mr-1">mdi-account-lock</v-icon>
          {{ props.data.controller }}
        </v-chip>
      </div>
      <span
        v-if="props.data.node"
        class="node-corner text-truncate"
        :title="props.data.node"
      >{{ props.data.node }}</span>

      <div v-else v-permission="1">
        <v-menu bottom left>
          <template v-slot:activator="{ props }">
            <v-btn
              variant="text"
              @click=""
              density="compact"
              class="px-1 min-w-0"
              v-bind="props"
            >
              <v-icon>mdi-dots-vertical</v-icon>
            </v-btn>
          </template>

          <v-list nav dense>
            <v-list-item @click="openControlDialog"> {{ $t("processCardPage.control") }} </v-list-item>
            <v-tooltip location="top" :disabled="canDelete" :text="$t('processCardPage.deleteUnavailable')">
              <template v-slot:activator="{ props: tooltipProps }">
                <span v-bind="tooltipProps">
                  <v-list-item
                    v-permission="0"
                    :disabled="!canDelete"
                    @click="openDeleteDialog"
                  >
                    {{ $t("processCardPage.delete") }}
                  </v-list-item>
                </span>
              </template>
            </v-tooltip>
            <v-list-item @click="openShareDialog"> {{ $t("processCardPage.createShareLink") }} </v-list-item>
          </v-list>
        </v-menu>
      </div>
    </div>

    <!-- 中间：ECharts -->
    <div ref="chartElement" class="chart"></div>

    <!-- 底部：按钮组 + 时间 -->
    <div class="footer">
      <div class="bottom-left">
        <v-chip size="small" variant="outlined" class="d-flex align-center">
          <!-- 终端按钮 -->
          <v-tooltip
            location="top"
            :disabled="!controlledByOther"
            :text="$t('processCardPage.terminalControlledBy', { controller: props.data.controller })"
          >
            <template v-slot:activator="{ props: tooltipProps }">
              <span v-bind="tooltipProps">
                <v-btn
                  @click="terminalComponent?.wsConnect()"
                  size="small"
                  icon="mdi-console"
                  variant="text"
                  density="comfortable"
                  :disabled="terminalUnavailable"
                />
              </span>
            </template>
          </v-tooltip>
          <!-- 启动按钮 -->
          <v-btn
            @click="handleStart"
            size="small"
            icon="mdi-play"
            variant="text"
            density="comfortable"
            :disabled="isProcessStartDisabled(props.data.state.state)"
          />
          <!-- 停止按钮 -->
          <v-btn
            @click="handleStop"
            size="small"
            icon="mdi-stop"
            variant="text"
            density="comfortable"
            :color="props.data.state.state === 4 ? 'red' : undefined"
            :loading="stopLoading && props.data.state.state !== 4"
            :disabled="
              props.data.state.state === ProcessState.Stopped ||
              props.data.state.state === ProcessState.Warning ||
              (stopLoading && props.data.state.state !== ProcessState.Stopping)
            "
          />
          <!-- 编辑按钮 -->
          <v-btn
            v-permission="0"
            @click="processConfigComponent?.openConfigDialog()"
            size="small"
            icon="mdi-pencil"
            variant="text"
            density="comfortable"
          />
        </v-chip>
      </div>

      <div class="bottom-right text-caption">
        <span>{{ props.data.startTime }}</span>
      </div>
    </div>

    <TerminalPty :data="props.data" ref="terminalComponent"></TerminalPty>
    <ProcessConfig
      :data="props.data"
      ref="processConfigComponent"
    ></ProcessConfig>

    <v-dialog v-model="controlDialog" max-width="480">
      <v-card class="rounded-xl">
        <v-card-title class="text-h6 font-weight-medium">
          {{ $t("processCardPage.control") }}
        </v-card-title>
        <v-divider></v-divider>
        <v-card-text class="pt-6">
          <p class="mb-4">{{ $t("processCardPage.controlDescription") }}</p>
          <v-text-field
            v-model.number="controlDuration"
            type="number"
            :min="1"
            :max="3600"
            :label="$t('processCardPage.controlDuration')"
            :hint="$t('processCardPage.controlDurationHint')"
            :rules="[(value) => isControlDuration(value) || $t('processCardPage.controlDurationRule')]"
            persistent-hint
          ></v-text-field>
        </v-card-text>
        <v-divider></v-divider>
        <v-card-actions class="justify-end pa-4">
          <v-btn @click="controlDialog = false">
            {{ $t("processCardPage.cancel") }}
          </v-btn>
          <v-btn color="primary" :disabled="!isControlDurationValid" @click="submitControl">
            {{ $t("common.confirm") }}
          </v-btn>
        </v-card-actions>
      </v-card>
    </v-dialog>

    <v-dialog v-model="deleteDialog" max-width="480" persistent>
      <v-card class="rounded-xl">
        <v-card-title class="text-h6 font-weight-medium">
          {{ $t("processCardPage.confirmDelete") }}
        </v-card-title>
        <v-divider></v-divider>
        <v-card-text class="pt-6">
          {{ $t("processCardPage.deleteConfirmMessage", { name: props.data.name }) }}
        </v-card-text>
        <v-divider></v-divider>
        <v-card-actions class="justify-end pa-4">
          <v-btn :disabled="deleting" @click="deleteDialog = false">
            {{ $t("processCardPage.cancel") }}
          </v-btn>
          <v-btn color="error" :loading="deleting" @click="del">
            {{ $t("processCardPage.confirmDelete") }}
          </v-btn>
        </v-card-actions>
      </v-card>
    </v-dialog>

    <!-- 分享链接对话框 -->
    <v-dialog v-model="shareDialog" max-width="600">
      <v-card class="rounded-xl">
        <v-card-title class="text-h6 font-weight-medium">
          <v-icon color="primary" class="mr-2">mdi-share-variant</v-icon>
          <span>{{ $t("processCardPage.shareDialogTitle") }}</span>
        </v-card-title>

        <v-divider></v-divider>

        <v-card-text class="pt-6">
          <v-container fluid v-if="!shareToken">
            <v-row dense>
              <v-col cols="12">
                <v-text-field
                  v-model.number="shareForm.minutes"
                  type="number"
                  :label="$t('processCardPage.validDuration')"
                  variant="outlined"
                  density="comfortable"
                  :hint="$t('processCardPage.validDurationHint')"
                  persistent-hint
                  :rules="[(v) => v > 0 || $t('processCardPage.validDurationRule')]"
                ></v-text-field>
              </v-col>
              <v-col cols="12">
                <div class="d-flex align-center justify-space-between">
                  <div>
                    <div class="font-weight-medium">{{ $t("processCardPage.allowWrite") }}</div>
                    <div class="text-caption text-grey">
                      {{ $t("processCardPage.allowWriteHint") }}
                    </div>
                  </div>
                  <v-switch
                    v-model="shareForm.write"
                    color="primary"
                    inset
                    hide-details
                  ></v-switch>
                </div>
              </v-col>
            </v-row>
          </v-container>

          <v-container fluid v-else>
            <v-row dense>
              <v-col cols="12">
                <v-alert type="success" variant="tonal" class="mb-4">
                  <div class="text-subtitle-2 mb-2">{{ $t("processCardPage.shareLinkGenerated") }}</div>
                  <div class="text-caption">
                    {{ $t("processCardPage.validity") }}：{{ shareForm.minutes }} {{ $t("processCardPage.minutes") }}
                    <span v-if="shareForm.write" class="ml-2">• {{ $t("processCardPage.writable") }}</span>
                    <span v-else class="ml-2">• {{ $t("processCardPage.readonly") }}</span>
                  </div>
                </v-alert>
              </v-col>
              <v-col cols="12">
                <v-text-field
                  :model-value="shareUrl"
                  :label="$t('processCardPage.shareLinkLabel')"
                  variant="outlined"
                  density="comfortable"
                  readonly
                  append-inner-icon="mdi-content-copy"
                  @click:append-inner="copyShareLink"
                ></v-text-field>
              </v-col>
              <v-col cols="12">
                <v-text-field
                  :model-value="shareToken"
                  :label="$t('processCardPage.tokenLabel')"
                  variant="outlined"
                  density="comfortable"
                  readonly
                  append-inner-icon="mdi-content-copy"
                  @click:append-inner="copyToken"
                ></v-text-field>
              </v-col>
            </v-row>
          </v-container>
        </v-card-text>

        <v-divider></v-divider>

        <v-card-actions class="justify-end pa-4">
          <v-btn text @click="shareDialog = false">
            {{ shareToken ? $t("processCardPage.close") : $t("processCardPage.cancel") }}
          </v-btn>
          <v-btn
            v-if="!shareToken"
            color="primary"
            @click="generateShareLink"
            :disabled="shareForm.minutes <= 0"
          >
            {{ $t("processCardPage.generateLink") }}
          </v-btn>
          <v-btn v-else color="primary" @click="copyShareLink">
            <v-icon left>mdi-content-copy</v-icon>
            {{ $t("processCardPage.copyLink") }}
          </v-btn>
        </v-card-actions>
      </v-card>
    </v-dialog>
  </div>
</template>

<style scoped>
.chart-container {
  display: flex;
  flex-direction: column;
  width: 100%;
  height: 250px; /* 可根据实际容器调整 */
  overflow: hidden;
}

/* 顶部 header */
.header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 8px;
  padding: 5px 5px;
  font-weight: bold;
  height: 30px; /* 顶部固定高度 */
}

.top-left {
  min-width: 0;
  overflow: hidden;
  display: flex;
  align-items: center;
  gap: 8px;
}

.status-details {
  display: grid;
  grid-template-columns: auto auto;
  column-gap: 16px;
}

.status-details dd {
  text-align: right;
  font-variant-numeric: tabular-nums;
}

.process-name {
  font-weight: bold;
}

/* 中间图表自适应 */
.chart {
  flex: 1; /* 占满剩余空间 */
  width: 90%;
  margin-left: 5%;
  margin-right: 5%;
}

/* 底部 footer */
.footer {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 5px 10px;
  min-height: 40px;
  gap: 8px;
}

.bottom-left {
  display: flex;
  gap: 5px;
}

.chart-container.has-node {
  overflow: visible;
}

.node-corner {
  align-self: flex-start;
  flex: 0 0 auto;
  max-width: 45%;
  /* Extend across the header and card padding to meet the outer corner. */
  margin: -15px -15px 0 0;
  padding: 5px 12px 8px 22px;
  border-bottom-left-radius: 30px;
  background: rgba(var(--v-theme-primary), 0.14);
  color: rgb(var(--v-theme-primary));
  font-size: 12px;
  line-height: 16px;
  text-align: right;
}

.bottom-right {
  display: flex;
  flex-direction: column;
  align-items: flex-end;
  min-width: 0;
  text-align: right;
}
</style>
