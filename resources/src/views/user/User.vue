<template>
  <div v-if="loading" class="h-full d-flex flex-grow-1 align-center justify-center" style="min-height: 400px">
    <v-progress-circular indeterminate color="primary"></v-progress-circular>
  </div>

  <div v-else>
    <h6 class="text-h6 font-weight-bold pa-5 d-flex align-center">
      <v-icon color="primary" class="mr-2">mdi-account-multiple</v-icon>
      <span class="flex-fill">{{ $t('userPage.title') }}</span>
      <v-btn icon variant="text" size="small" :aria-label="$t('common.refresh')" @click="refreshUsers">
        <v-icon>mdi-refresh</v-icon>
      </v-btn>
      <v-btn color="primary" variant="tonal" size="small" @click="openAddDialog">
        <v-icon left>mdi-plus</v-icon>
        {{ $t('userPage.addUser') }}
      </v-btn>
    </h6>

    <v-alert v-if="loadFailed" type="error" variant="tonal">{{ $t('common.loadFailed') }}</v-alert>
    <v-table v-else class="pa-3">
      <thead>
        <tr>
          <th class="text-left" v-for="header in headers" :key="header.title">
            {{ header.title }}
          </th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="item in paginatedUsers" :key="item.account">
          <td class="font-weight-bold">{{ item.account }}</td>
          <td>
            <v-chip :color="item.role === 1
                ? 'primary'
                : item.role === 2
                  ? 'success'
                  : 'grey'
              " size="small" class="font-weight-bold">
              {{ getRole(item.role) }}
            </v-chip>
          </td>
          <td>{{ formatTime(item.createTime) }}</td>
          <td>{{ item.remark || "-" }}</td>
          <td>
            <v-btn icon variant="text" size="small" :aria-label="$t('userPage.editPermission')" :disabled="item.role != 2" @click="oprEdit(item)">
              <v-icon color="primary">mdi-application-edit</v-icon>
            </v-btn>
            <v-btn icon variant="text" size="small" :aria-label="$t('userPage.editUser')" @click="editItem(item)" :disabled="item.role == 0">
              <v-icon color="warning">mdi-pencil</v-icon>
            </v-btn>
            <v-btn icon variant="text" size="small" :aria-label="$t('common.delete')" @click="deleteItem(item)" :disabled="item.role == 0">
              <v-icon color="error">mdi-delete</v-icon>
            </v-btn>
          </td>
        </tr>
        <tr v-if="users.length === 0">
          <td colspan="5" class="text-center text-secondary pa-8">
            {{ $t('common.noData') }}
          </td>
        </tr>
      </tbody>
    </v-table>

    <div v-if="!loadFailed" class="text-center pa-4">
      <v-pagination v-model="currentPage" :length="totalPages" :total-visible="7" density="compact"
        @update:model-value="handlePageChange"></v-pagination>
      <div class="mt-2 text-caption text-secondary">
        {{ $t('userPage.totalUsers', { n: users.length }) }}
      </div>
    </div>
  </div>

  <v-dialog v-model="dialog" :persistent="saving" max-width="520">
    <v-card class="rounded-xl">
      <v-card-title class="text-h6 font-weight-medium">{{ $t('userPage.editUser') }}</v-card-title>

      <v-divider></v-divider>

      <v-card-text class="pt-6">
        <v-container fluid>
          <v-row dense>
            <v-col cols="12">
              <v-select v-model="userForm.role" :items="items" item-title="label" :label="$t('userPage.selectRole')"
                variant="outlined" density="comfortable"></v-select>
            </v-col>
            <v-col cols="12">
              <v-text-field v-model="userForm.password" :append-inner-icon="show1 ? 'mdi-eye' : 'mdi-eye-off'"
                :type="show1 ? 'text' : 'password'" :label="$t('userPage.newPassword')"
                :hint="$t('userPage.passwordHint')" variant="outlined" density="comfortable"
                @click:append-inner="show1 = !show1"></v-text-field>
            </v-col>
            <v-col cols="12">
              <v-text-field v-model="userForm.remark" :label="$t('common.remark')" variant="outlined"
                density="comfortable"></v-text-field>
            </v-col>
          </v-row>
        </v-container>
      </v-card-text>

      <v-divider></v-divider>

      <v-card-actions class="justify-end pa-4">
        <v-btn variant="text" :disabled="saving" @click="close">{{ $t('common.cancel') }}</v-btn>
        <v-btn color="primary" :loading="saving" @click="save">{{ $t('common.confirm') }}</v-btn>
      </v-card-actions>
    </v-card>
  </v-dialog>

  <v-dialog v-model="dialogDelete" :persistent="saving" max-width="480">
    <v-card class="rounded-xl">
      <v-card-title class="text-h6 font-weight-medium">{{ $t('userPage.confirmDelete') }}</v-card-title>

      <v-divider></v-divider>

      <v-card-text class="pt-6">
        {{ $t('userPage.deleteConfirmMessage') }} <strong>{{ account }}</strong>
      </v-card-text>

      <v-divider></v-divider>

      <v-card-actions class="justify-end pa-4">
        <v-btn variant="text" :disabled="saving" @click="closeDelete">{{ $t('common.cancel') }}</v-btn>
        <v-btn color="error" :loading="saving" @click="deleteItemConfirm">{{ $t('userPage.deleteConfirm') }}</v-btn>
      </v-card-actions>
    </v-card>
  </v-dialog>

  <v-dialog v-model="addDialog" :persistent="saving" max-width="520">
    <v-card class="rounded-xl">
      <v-card-title class="text-h6 font-weight-medium">{{ $t('userPage.addNewUser') }}</v-card-title>

      <v-divider></v-divider>

      <v-card-text class="pt-6">
        <v-container fluid>
          <v-row dense>
            <v-col cols="12">
              <v-text-field v-model="addUserForm.account" :label="$t('userPage.username')" variant="outlined"
                density="comfortable"></v-text-field>
            </v-col>
            <v-col cols="12">
              <v-text-field v-model="addUserForm.password" :append-inner-icon="show1 ? 'mdi-eye' : 'mdi-eye-off'"
                :type="show1 ? 'text' : 'password'" :label="$t('userPage.password')" variant="outlined"
                density="comfortable" @click:append-inner="show1 = !show1"></v-text-field>
            </v-col>
            <v-col cols="12">
              <v-select v-model="addUserForm.role" :items="items" item-title="label" :label="$t('userPage.selectRole')"
                variant="outlined" density="comfortable"></v-select>
            </v-col>
            <v-col cols="12">
              <v-text-field v-model="addUserForm.remark" :label="$t('common.remark')" variant="outlined"
                density="comfortable"></v-text-field>
            </v-col>
          </v-row>
        </v-container>
      </v-card-text>

      <v-divider></v-divider>

      <v-card-actions class="justify-end pa-4">
        <v-btn variant="text" :disabled="saving" @click="addDialog = false">{{ $t('common.cancel') }}</v-btn>
        <v-btn color="primary" :loading="saving" :disabled="!addUserForm.account.trim() || !addUserForm.password || addUserForm.role == null" @click="add">{{ $t('common.confirm') }}</v-btn>
      </v-card-actions>
    </v-card>
  </v-dialog>

  <v-dialog v-model="oprEditdialog" :persistent="pendingPermissions.size > 0" max-width="900">
    <v-card class="rounded-xl">
      <v-card-title class="text-h6 font-weight-medium">
        <v-icon color="primary" class="mr-2">mdi-shield-edit-outline</v-icon>
        <span>{{ $t('userPage.permissions') }} · {{ account }}</span>
      </v-card-title>

      <v-divider></v-divider>

      <v-card-text class="pt-6">
        <v-progress-linear v-if="permissionLoading" indeterminate color="primary" />
        <v-alert v-else-if="permissionLoadFailed" type="error" variant="tonal">
          {{ $t('common.loadFailed') }}
          <v-btn variant="text" @click="oprEdit({ account })">{{ $t('common.refresh') }}</v-btn>
        </v-alert>
        <v-data-table v-else :headers="permissionHeaders" :items="oprList" class="elevation-1 rounded-lg" density="compact"
          hover>
          <template v-for="field in [
            'owned',
            'start',
            'stop',
            'terminal',
            'write',
            'log',
          ]" #[`item.${field}`]="{ item }">
            <v-switch color="primary" inset density="compact" hide-details :disabled="pendingPermissions.has(item.pid)" :model-value="item[field]"
              @change="$event.target.checked = item[field]"
              @update:model-value="updatePermission(item, field, $event)"></v-switch>
          </template>
        </v-data-table>
      </v-card-text>

      <v-divider></v-divider>

      <v-card-actions class="justify-end pa-4">
        <v-btn variant="text" :disabled="pendingPermissions.size > 0" @click="oprEditdialog = false">{{ $t('common.close') }}</v-btn>
      </v-card-actions>
    </v-card>
  </v-dialog>

</template>

<script setup>
import { ref, computed } from "vue";
import { useI18n } from "vue-i18n";
import {
  createUser,
  deleteUser,
  editUser,
  getUserList,
  getPermission,
  editPermission,
} from "~/src/api/user";
import { useSnackbarStore } from "~/src/stores/snackbarStore";

const { t } = useI18n();
const snackbarStore = useSnackbarStore();

const loading = ref(false);
const loadFailed = ref(false);
const saving = ref(false);
const dialog = ref(false);
const addDialog = ref(false);
const dialogDelete = ref(false);
const show1 = ref(false);
const account = ref("");

const oprEditdialog = ref(false);
const permissionLoading = ref(false);
const permissionLoadFailed = ref(false);
const pendingPermissions = ref(new Set());
let permissionVersion = 0;

const currentPage = ref(1);
const pageSize = ref(10);

const headers = computed(() => [
  { title: t("userPage.username"), key: "account" },
  { title: t("userPage.role"), key: "role" },
  { title: t("userPage.createTime"), key: "createTime" },
  { title: t("common.remark"), key: "remark" },
  { title: t("common.operation"), key: "actions", sortable: false },
]);
const permissionHeaders = computed(() => [
  { title: t("userPage.processId"), key: "pid", sortable: true },
  {
    title: t("userPage.processName"),
    sortable: true,
    key: "name",
  },
  { title: t("userPage.owned"), key: "owned", sortable: false },
  { title: t("userPage.start"), key: "start", sortable: false },
  { title: t("userPage.stop"), key: "stop", sortable: false },
  { title: t("userPage.terminal"), key: "terminal", sortable: false },
  { title: t("userPage.write"), key: "write", sortable: false },
  { title: t("userPage.log"), key: "log", sortable: false },
]);
const users = ref([]);
const oprList = ref([]);
const totalPages = computed(() => {
  return Math.ceil(users.value.length / pageSize.value);
});

const paginatedUsers = computed(() => {
  const start = (currentPage.value - 1) * pageSize.value;
  const end = start + pageSize.value;
  return users.value.slice(start, end);
});

const handlePageChange = (page) => {
  currentPage.value = page;
};

onMounted(() => {
  initialize();
});
const addUserForm = ref({ account: "", password: "", role: null, remark: "" });
const openAddDialog = () => {
  addUserForm.value = { account: "", password: "", role: null, remark: "" };
  show1.value = false;
  addDialog.value = true;
};
const userForm = ref({ account: "", password: "" });
const items = computed(() => [
  { label: t("userPage.admin"), value: 1 },
  { label: t("userPage.normalUser"), value: 2 },
]);

const formatTime = (t) => new Date(t).toLocaleString();

const roleMap = {
  0: "root",
  1: "admin",
  2: "user",
};

const getRole = (r) => roleMap[r];

const close = () => (dialog.value = false);
const submitUserChange = async (request, activeDialog) => {
  if (saving.value) return;
  saving.value = true;
  try {
    const { code } = await request();
    if (code === 0) {
      activeDialog.value = false;
      snackbarStore.showSuccessMessage(t("common.operationSuccess"));
      await initialize();
    }
  } catch {
    // The API interceptor displays the error. Keep the dialog available for retry.
  } finally {
    saving.value = false;
  }
};
const save = () => submitUserChange(() => editUser(userForm.value), dialog);
const add = () => submitUserChange(() => createUser(addUserForm.value), addDialog);
const deleteItem = (item) => {
  dialogDelete.value = true;
  account.value = item.account;
};
const deleteItemConfirm = () => submitUserChange(() => deleteUser(account.value), dialogDelete);
const closeDelete = () => (dialogDelete.value = false);
const initialize = async () => {
  loading.value = true;
  loadFailed.value = false;
  try {
    const { data } = await getUserList();
    users.value = data ?? [];
    currentPage.value = Math.min(currentPage.value, Math.max(1, totalPages.value));
  } catch {
    loadFailed.value = true;
  } finally {
    loading.value = false;
  }
};

const refreshUsers = () => {
  initialize();
};

const editItem = (item) => {
  show1.value = false;
  userForm.value = {
    account: item.account,
    password: "",
    role: item.role,
    remark: item.remark,
  };
  dialog.value = true;
};

const oprEdit = async ({ account: target }) => {
  if (pendingPermissions.value.size) return;
  const version = ++permissionVersion;
  account.value = target;
  oprList.value = [];
  permissionLoading.value = true;
  permissionLoadFailed.value = false;
  oprEditdialog.value = true;
  try {
    const { code, data } = await getPermission(target);
    if (version !== permissionVersion || !oprEditdialog.value) return;
    if (code === 0) oprList.value = data ?? [];
    else permissionLoadFailed.value = true;
  } catch {
    if (version === permissionVersion) permissionLoadFailed.value = true;
  } finally {
    if (version === permissionVersion) permissionLoading.value = false;
  }
};

const updatePermission = async (item, field, value) => {
  if (!oprEditdialog.value || !oprList.value.includes(item) || pendingPermissions.value.has(item.pid)) return;
  pendingPermissions.value.add(item.pid);
  try {
    const { code } = await editPermission({ ...item, account: account.value, [field]: value });
    if (code === 0) {
      item[field] = value;
      snackbarStore.showSuccessMessage(t("userPage.permissionUpdateSuccess"));
    }
  } catch {
    // The switch retains the last confirmed value.
  } finally {
    pendingPermissions.value.delete(item.pid);
  }
};
</script>

<style lang="scss" scoped>
.v-card-title {
  border-bottom: 1px solid rgba(0, 0, 0, 0.08);
}

.v-card-actions {
  border-top: 1px solid rgba(0, 0, 0, 0.08);
}
</style>
