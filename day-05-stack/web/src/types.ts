export type Kind = "numbers" | "words";
export type Value = number | string;

// items và mins xếp từ đỉnh xuống đáy.
export interface Snapshot {
  items: Value[];
  mins: { value: Value; count: number }[];
  top: Value | null;
  min: Value | null;
  capacity: number;
}

export interface RaceResult {
  items: number;
  workers: number;
  checkThenPop: { sawItem: number; got: number; missed: number };
  popOnly: { got: number; toldEmpty: number };
}
