import api from "./api";

// 登录方法
export function login(data) {
  return api.post("/sessions", {
    account: data.account,
    password: data.password,
  }).then((res) => res);
}

export function createUser(data) {
  return api.post("/users", data).then((res) => res);
}

export function deleteUser(account) {
  return api.delete("/users", { account }).then((res) => res);
}

export function editUser(data) {
  return api.put("/users", data).then((res) => res);
}

export function getUserList() {
  return api.get("/users", undefined).then((res) => res);
}

export function getPermission(account: string) {
  return api.get("/permissions", { account }).then((res) => res);
}



export function editPermission(data) {
  return api.put("/permissions", data).then((res) => res);
}
