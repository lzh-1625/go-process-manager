import { ProcessConfig, ProcessItem } from "../types/process/process";
import api from "./api";

export function getProcessList() {
  return api.get<ProcessItem[]>("/process", undefined).then((res) => res);
}

export function getProcessListWait() {
  return api.get<ProcessItem[]>("/process/wait", undefined).then((res) => res);
}

export function killProcessAll() {
  return api.delete("/process/all", {  }).then((res) => res);
}

export function startProcessAll() {
  return api.put("/process/all", {  }).then((res) => res);
}

export function killProcess(uuid: number, sigkill = false, node?: string) {
  return api.delete("/process", { uuid, sigkill, node: node || undefined }).then((res) => res);
}

export function startProcess(uuid: number, node?: string) {
  return api.put("/process", { uuid, node: node || undefined }).then((res) => res);
}

export function getContorl(uuid: number, time: number) {
  return api.get("/process/control", { uuid, time }).then((res) => res);
}

export function getProcessConfig(uuid: number, node?: string) {
  return api.get<ProcessConfig>("/process/config", { uuid, node: node || undefined });
}

export function deleteProcessConfig(uuid) {
  return api.delete("/process/config", { uuid }).then((res) => res);
}

export function putProcessConfig(data: Partial<ProcessConfig>, node?: string) {
  return api.put("/process/config", { ...data, node: node || undefined });
}

export function postProcessConfig(data) {
  return api.post("/process/config", data).then((res) => res);
}

export function createProcessShare(data: { pid: number; minutes: number; write: boolean }) {
  return api.post<{ token: string }>("/process/share", data).then((res) => res);
}
