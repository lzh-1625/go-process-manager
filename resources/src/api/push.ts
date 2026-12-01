import { PushItem } from "../types/push/push";
import api from "./api";

export function createPush(data) {
  return api.post("/push-configs", data).then((res) => res);
}

export function getPushList() {
  return api.get<PushItem[]>("/push-configs", undefined).then((res) => res);
}

export function deletePush(id) {
  return api.delete(`/push-configs/${id}`).then((res) => res);
}

export function getPush(id) {
  return api.get(`/push-configs/${id}`).then((res) => res);
}

export function editPush(data) {
  return api.put("/push-configs", data).then((res) => res);
}
