import { TaskItem } from "../types/tassk/task";
import api from "./api";

export function getTaskAll() {
  return api.get<TaskItem[]>("/tasks", undefined).then((res) => res);
}

export function getTaskAllWait() {
  return api.get("/tasks/wait", undefined).then((res) => res);
}

export function GetTaskByID(id) {
  return api.get<TaskItem>(`/tasks/${id}`).then((res) => res);
}

export function startTaskById(id) {
  return api.post(`/tasks/${id}/start`).then((res) => res);
}

export function stopTaskById(id) {
  return api.post(`/tasks/${id}/stop`).then((res) => res);
}

export function editTask(body) {
  return api.put("/tasks", body).then((res) => res);
}

export function addTask(body) {
  return api.post("/tasks", body).then((res) => res);
}

export function deleteTaskById(id) {
  return api.delete(`/tasks/${id}`).then((res) => res);
}

export function changeTaskKey(id) {
  return api.post(`/tasks/${id}/api-key`).then((res) => res);
}
