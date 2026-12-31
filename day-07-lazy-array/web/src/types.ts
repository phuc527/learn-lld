export type Op = "add" | "mul" | "mod";

export interface ArrayView {
  id: number;
  parentId: number; // 0 với array nguồn.
  depth: number;
  op: Op | ""; // Rỗng với array nguồn.
  k: number;
  cells: (number | null)[]; // null là chưa tính.
}

export interface State {
  arrays: ArrayView[];
  calls: number;
  eagerCalls: number;
}

/** result là ID, giá trị, vị trí hoặc số phần tử, tùy lệnh. */
export interface Reply {
  result: number;
  calls: number;
  state: State;
}
