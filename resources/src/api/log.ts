import api from "./api";
import type { GetLogReq, LogResp } from "../types/log/log";

export function getLog(data: GetLogReq) {
  return api.post<LogResp>("/logs/search", data).then((res) => res);
}

export function getRunningLog() {
  return api.get<number>("/logs/running", undefined).then((res) => res);
}
