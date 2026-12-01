import { ProcessConfig, ProcessItem } from "../types/process/process";
import api from "./api";

export function getProcessList() {
  return api.get<ProcessItem[]>("/processes", undefined).then((res) => res);
}

export function getProcessListWait() {
  return api.get<ProcessItem[]>("/processes/wait", undefined).then((res) => res);
}

export function killProcessAll() {
  return api.post("/processes/stop-all").then((res) => res);
}

export function startProcessAll() {
  return api.post("/processes/start-all").then((res) => res);
}

export function killProcess(uuid: number, sigkill = false, node?: string) {
  return api.post("/processes/stop", { uuid, sigkill, node: node || undefined }).then((res) => res);
}

export function startProcess(uuid: number, node?: string) {
  return api.post("/processes/start", { uuid, node: node || undefined }).then((res) => res);
}

export function getContorl(uuid: number, time: number) {
  return api.post("/processes/control", { uuid, time }).then((res) => res);
}

export function getProcessConfig(uuid: number, node?: string) {
  return api.get<ProcessConfig>("/processes/configs", { uuid, node: node || undefined });
}

export function deleteProcessConfig(uuid) {
  return api.delete("/processes/configs", { uuid }).then((res) => res);
}

export function putProcessConfig(data: Partial<ProcessConfig>, node?: string) {
  return api.put("/processes/configs", { ...data, node: node || undefined });
}

export function postProcessConfig(data) {
  return api.post("/processes/configs", data).then((res) => res);
}

export function createProcessShare(data: { pid: number; minutes: number; write: boolean }) {
  return api.post<{ token: string }>("/processes/shares", data).then((res) => res);
}
