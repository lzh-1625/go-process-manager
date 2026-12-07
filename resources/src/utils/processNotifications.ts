import {
  ProcessState,
  type ProcessItem,
} from "../types/process/process.ts";

type ProcessChangeBase = Pick<ProcessItem, "uuid" | "name">;

export type ProcessChange =
  | (ProcessChangeBase & { type: "started" })
  | (ProcessChangeBase & { type: "stopped" })
  | (ProcessChangeBase & { type: "warning"; info: string });

export const processKey = (process: ProcessItem) => `${process.node || ""}:${process.uuid}`;

const processChange = (
  type: Exclude<ProcessChange["type"], "warning">,
  process: ProcessItem,
): ProcessChange => ({ type, uuid: process.uuid, name: process.name });

export const detectProcessChanges = (
  previous: ProcessItem[],
  current: ProcessItem[],
): ProcessChange[] => {
  const changes: ProcessChange[] = [];
  const previousById = new Map(previous.map((process) => [processKey(process), process]));

  for (const process of current) {
    const oldProcess = previousById.get(processKey(process));
    const previousState = oldProcess?.state;
    if (process.state.state === ProcessState.Warning) {
      if (previousState?.state !== ProcessState.Warning || previousState.info !== process.state.info) {
        changes.push({
          type: "warning",
          uuid: process.uuid,
          name: process.name,
          info: process.state.info,
        });
      }
      continue;
    }

    if (!previousState || previousState.state === process.state.state) {
      continue;
    }

    if (process.state.state === ProcessState.Running) {
      changes.push(processChange("started", process));
    } else if (process.state.state === ProcessState.Stopped) {
      changes.push(processChange("stopped", process));
    }
  }

  return changes;
};
