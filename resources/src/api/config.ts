import api from "./api";

export function getConfig() {
  return api.get("/settings", undefined).then((res) => res);
}

export function setConfig(data) {
  return api.put("/settings", data).then((res) => res);
}
