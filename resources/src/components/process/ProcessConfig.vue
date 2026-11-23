<script setup lang="ts">
import { ref } from "vue";
import { useI18n } from "vue-i18n";
import { getProcessConfig, putProcessConfig } from "~/src/api/process";
import { getPushList } from "~/src/api/push";
import { useSnackbarStore } from "~/src/stores/snackbarStore";
import { ProcessConfig, ProcessItem } from "~/src/types/process/process";

const { t } = useI18n();
const snackbarStore = useSnackbarStore();
const dialog = ref(false);
const configForm = ref<Partial<ProcessConfig>>({});
const pushItems = ref<{ value: any; label: string }[]>([]);
const pushSelectedValues = ref([]);

// 环境变量键值对列表
const envVars = ref<{ key: string; value: string }[]>([]);

watch(
  pushSelectedValues,
  (newValues) => {
    configForm.value.pushIds = JSON.stringify(newValues);
  },
  { deep: true }
);

const props = defineProps<{
  data: ProcessItem;
}>();

defineExpose({
  openConfigDialog: () => {
    Promise.all([getConfig(), initPushItem()]).then(() => {
      const existingPushIds = new Set(
        pushItems.value.map((item) => String(item.value))
      );
      pushSelectedValues.value = pushSelectedValues.value.filter((id) =>
        existingPushIds.has(String(id))
      );
    });
    dialog.value = true;
  },
});

const getConfig = () => {
  return getProcessConfig(props.data.uuid, props.data.node).then((e) => {
    // 使用 Object.assign 来更新响应式对象，而不是替换它
    if (e.data) {
      Object.assign(configForm.value, e.data);
      pushSelectedValues.value = JSON.parse(
        (e.data!.pushIds as string) == "" ? "[]" : (e.data!.pushIds as string)
      );
      // 解析环境变量字符串为键值对数组
      parseEnvString(e.data.env || "");
    }
  });
};

const updateJsonString = () => {
  configForm.value.pushIds = JSON.stringify(pushSelectedValues);
};

// 解析环境变量字符串为键值对数组
const parseEnvString = (envString: string) => {
  if (!envString || envString.trim() === "") {
    envVars.value = [];
    return;
  }
  envVars.value = envString.split(";").map((item) => {
    const [key, ...valueParts] = item.split("=");
    return {
      key: key || "",
      value: valueParts.join("=") || "", // 处理值中可能包含 = 的情况
    };
  }).filter((env) => env.key.trim() !== "");
};

// 添加环境变量
const addEnvVar = () => {
  envVars.value.push({ key: "", value: "" });
};

// 删除环境变量
const removeEnvVar = (index: number) => {
  envVars.value.splice(index, 1);
};

// 将环境变量数组转换为分号分隔的字符串
const getEnvString = () => {
  return envVars.value
    .filter((env) => env.key.trim() !== "")
    .map((env) => `${env.key}=${env.value}`)
    .join(";");
};

const editConfig = () => {
  // 将环境变量转换为字符串格式
  configForm.value.env = getEnvString();

  putProcessConfig(configForm.value, props.data.node).then((e) => {
    if (e.code === 0) {
      snackbarStore.showSuccessMessage("sucess");
      dialog.value = false; // 成功后通常会关闭对话框
    }
  });
};

const initPushItem = () => {
  return getPushList().then((resp) => {
    // 3. 更新 ref 的 .value
    if (resp.data) {
      pushItems.value = resp.data.map((e) => ({
        value: e.id,
        label: `${e.remark} [${e.id}]`,
      }));
    }
  });
};
</script>

<template>
  <v-dialog v-model="dialog" width="700">
    <v-card>
      <v-card-title class="text-h5 grey lighten-2">
        <v-icon left>mdi-cog</v-icon>
        {{ t("processCreatePage.title") }}
      </v-card-title>

      <v-card-text>
        <v-container>
          <v-row>
            <v-col cols="12" md="6">
              <v-text-field
                :label="t('processCreatePage.processName')"
                v-model="configForm.name"
                variant="outlined"
                density="compact"
              ></v-text-field>
            </v-col>
            <v-col cols="12" md="6">
              <v-text-field
                :label="t('processCreatePage.workingDirectory')"
                v-model="configForm.cwd"
                variant="outlined"
                density="compact"
              ></v-text-field>
            </v-col>

            <v-col cols="12" md="12">
              <v-text-field
                :label="t('processCreatePage.startCommand')"
                v-model="configForm.cmd"
                variant="outlined"
                density="compact"
              ></v-text-field>
            </v-col>
          </v-row>

          <v-divider class="my-4"></v-divider>

          <!-- 环境变量配置 -->
          <v-row>
            <v-col cols="12">
              <div class="d-flex align-center mb-2">
                <span class="text-subtitle-2">{{ t("processCreatePage.environmentVariables") }}</span>
                <v-btn
                  size="small"
                  icon="mdi-plus"
                  variant="text"
                  color="primary"
                  @click="addEnvVar"
                  class="ml-2"
                ></v-btn>
              </div>
            </v-col>
          </v-row>

          <v-row
            v-for="(env, index) in envVars"
            :key="index"
            align="center"
            class="mb-2"
          >
            <v-col cols="12" sm="5">
              <v-text-field
                :label="t('processCreatePage.variableName')"
                v-model="env.key"
                variant="outlined"
                density="compact"
                :placeholder="t('processCreatePage.variableNamePlaceholder')"
                hide-details
              ></v-text-field>
            </v-col>
            <v-col cols="12" sm="6">
              <v-text-field
                :label="t('processCreatePage.variableValue')"
                v-model="env.value"
                variant="outlined"
                density="compact"
                :placeholder="t('processCreatePage.variableValuePlaceholder')"
                hide-details
              ></v-text-field>
            </v-col>
            <v-col cols="12" sm="1">
              <v-btn
                size="small"
                icon="mdi-delete"
                variant="text"
                color="error"
                @click="removeEnvVar(index)"
              ></v-btn>
            </v-col>
          </v-row>

          <v-divider class="my-4"></v-divider>
          <v-select
            v-model="pushSelectedValues"
            @change="updateJsonString"
            :items="pushItems"
            item-title="label"
            item-value="value"
            chips
            :label="t('processCreatePage.statusPush')"
            multiple
            variant="outlined"
            density="compact"
          ></v-select>
          <v-divider class="my-4"></v-divider>

          <v-row align="center">
            <v-col cols="12" sm="3">
              <v-switch
                :disabled="props.data.state?.state === 1"
                v-model="configForm.cgroupEnable"
                :label="t('processCreatePage.resourceLimit')"
                color="primary"
                hide-details
              ></v-switch>
            </v-col>
            <v-col cols="12" sm="4">
              <v-text-field
                :disabled="
                  !configForm.cgroupEnable || props.data.state?.state === 3
                "
                :label="t('processCreatePage.cpuLimit')"
                type="number"
                v-model.number="configForm.cpuLimit"
                variant="outlined"
                density="compact"
                hide-details="auto"
              ></v-text-field>
            </v-col>
            <v-col cols="12" sm="4">
              <v-text-field
                :disabled="
                  !configForm.cgroupEnable || props.data.state?.state === 3
                "
                :label="t('processCreatePage.memoryLimit')"
                type="number"
                v-model.number="configForm.memoryLimit"
                variant="outlined"
                density="compact"
                hide-details="auto"
              ></v-text-field>
            </v-col>
          </v-row>

          <v-divider class="my-4"></v-divider>

          <v-row>
            <v-col cols="12" sm="4">
              <v-switch
                v-model="configForm.autoRestart"
                :label="t('processCreatePage.autoRestart')"
                color="primary"
                hide-details
              ></v-switch>
            </v-col>
            <v-col cols="12" sm="4">
              <v-switch
                :disabled="!configForm.autoRestart"
                v-model="configForm.compulsoryRestart"
                :label="t('processCreatePage.compulsoryRestart')"
                color="primary"
                hide-details
              ></v-switch>
            </v-col>
            <v-col cols="12" sm="4">
              <v-switch
                v-model="configForm.logReport"
                :label="t('processCreatePage.logReport')"
                color="primary"
                hide-details
              ></v-switch>
            </v-col>
          </v-row>
        </v-container>
      </v-card-text>

      <v-divider></v-divider>

      <v-card-actions>
        <v-spacer></v-spacer>
        <v-btn variant="text" color="grey-darken-1" @click="dialog = false">
          <v-icon left>mdi-close</v-icon>
          {{ t("processCreatePage.cancel") }}
        </v-btn>
        <v-btn variant="flat" color="primary" @click="editConfig">
          <v-icon left>mdi-check</v-icon>
          {{ t("processCreatePage.confirm") }}
        </v-btn>
      </v-card-actions>
    </v-card>
  </v-dialog>
</template>
