<script setup lang="ts">
import { ref } from "vue";
import { postProcessConfig } from "~/src/api/process";
import { getPushList } from "~/src/api/push";
import { ProcessConfig } from "~/src/types/process/process";

const dialog = ref(false);
const saving = ref(false);
const configForm = ref<Partial<ProcessConfig>>({
  termType: "pty",
});
const pushItems = ref<{ value: any; label: string }[]>([]);
const pushSelectedValues = ref([]);

// 环境变量键值对列表
const envVars = ref<{ key: string; value: string }[]>([]);

defineExpose({
  createProcessDialog: () => {
    initPushItem();
    dialog.value = true;
  },
});

const initPushItem = () => {
  getPushList().then((resp) => {
    // 3. 更新 ref 的 .value
    if (resp.data) {
      pushItems.value = resp.data.map((e) => ({
        value: e.id,
        label: `${e.remark} [${e.id}]`,
      }));
    }
  });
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

const create = async () => {
  if (saving.value) return;
  saving.value = true;
  try {
    const payload = {
      ...configForm.value,
      env: getEnvString(),
      pushIds: JSON.stringify(pushSelectedValues.value),
    };
    const { code } = await postProcessConfig(payload);
    if (code === 0) {
      dialog.value = false;
      configForm.value = { termType: "pty" };
      pushSelectedValues.value = [];
      envVars.value = [];
    }
  } catch {
    // The API interceptor reports the error. Preserve the draft for retry.
  } finally {
    saving.value = false;
  }
};
</script>

<template>
  <v-dialog v-model="dialog" :persistent="saving" width="700">
    <v-card>
      <v-card-title class="text-h5 grey lighten-2">
      <v-icon left>mdi-cog</v-icon>
      {{ $t("processCreatePage.title") }}
    </v-card-title>

      <v-card-text>
        <v-container>
          <v-row>
            <v-col cols="12" md="6">
              <v-text-field
                :label="$t('processCreatePage.processName')"
                v-model="configForm.name"
                variant="outlined"
                density="compact"
              ></v-text-field>
            </v-col>
            <v-col cols="12" md="6">
              <v-text-field
                :label="$t('processCreatePage.workingDirectory')"
                v-model="configForm.cwd"
                variant="outlined"
                density="compact"
              ></v-text-field>
            </v-col>

            <v-col cols="12" md="12">
              <v-textarea
                :label="$t('processCreatePage.startCommand')"
                rows="2"
                v-model="configForm.cmd"
                variant="outlined"
                density="compact"
              ></v-textarea>
            </v-col>
          </v-row>

          <v-divider class="my-4"></v-divider>

          <!-- 环境变量配置 -->
          <v-row>
            <v-col cols="12">
              <div class="d-flex align-center mb-2">
                <span class="text-subtitle-2">{{ $t("processCreatePage.environmentVariables") }}</span>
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
                :label="$t('processCreatePage.variableName')"
                v-model="env.key"
                variant="outlined"
                density="compact"
                :placeholder="$t('processCreatePage.variableNamePlaceholder')"
                hide-details
              ></v-text-field>
            </v-col>
            <v-col cols="12" sm="6">
              <v-text-field
                :label="$t('processCreatePage.variableValue')"
                v-model="env.value"
                variant="outlined"
                density="compact"
                :placeholder="$t('processCreatePage.variableValuePlaceholder')"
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
            :items="pushItems"
            item-title="label"
            item-value="value"
            chips
            :label="$t('processCreatePage.statusPush')"
            multiple
            variant="outlined"
            density="compact"
          ></v-select>
          <v-divider class="my-4"></v-divider>

          <v-row align="center">
            <v-col cols="12" sm="3">
              <v-switch
                v-model="configForm.cgroupEnable"
                :label="$t('processCreatePage.resourceLimit')"
                color="primary"
                hide-details
              ></v-switch>
            </v-col>
            <v-col cols="12" sm="4">
              <v-text-field
                :disabled="!configForm.cgroupEnable"
                :label="$t('processCreatePage.cpuLimit')"
                type="number"
                v-model.number="configForm.cpuLimit"
                variant="outlined"
                density="compact"
                hide-details="auto"
              ></v-text-field>
            </v-col>
            <v-col cols="12" sm="4">
              <v-text-field
                :disabled="!configForm.cgroupEnable"
                :label="$t('processCreatePage.memoryLimit')"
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
                :label="$t('processCreatePage.autoRestart')"
                color="primary"
                hide-details
              ></v-switch>
            </v-col>
            <v-col cols="12" sm="4">
              <v-switch
                :disabled="!configForm.autoRestart"
                v-model="configForm.compulsoryRestart"
                :label="$t('processCreatePage.compulsoryRestart')"
                color="primary"
                hide-details
              ></v-switch>
            </v-col>
            <v-col cols="12" sm="4">
              <v-switch
                v-model="configForm.logReport"
                :label="$t('processCreatePage.logReport')"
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
        <v-btn variant="text" color="grey-darken-1" :disabled="saving" @click="dialog = false">
          <v-icon left>mdi-close</v-icon>
          {{ $t("processCreatePage.cancel") }}
        </v-btn>
        <v-btn variant="flat" color="primary" :loading="saving" @click="create">
          <v-icon left>mdi-check</v-icon>
          {{ $t("processCreatePage.confirm") }}
        </v-btn>
      </v-card-actions>
    </v-card>
  </v-dialog>
</template>
