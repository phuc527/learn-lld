import type { ArrayView } from "./types";

/** Tên A, B, C… theo thứ tự tạo. Array nguồn luôn đứng đầu, và là A. */
export const nameOf = (arrays: ArrayView[], id: number) =>
  String.fromCharCode(65 + id - arrays[0].id);

/** Ví dụ: "B = A.map(x × 2)". */
export function formula(arrays: ArrayView[], array: ArrayView): string {
  const name = nameOf(arrays, array.id);
  if (!array.op) return `${name} = array nguồn`;
  const { op, k } = array;
  const f = {
    add: k < 0 ? `x - ${-k}` : `x + ${k}`,
    mul: `x × ${k}`,
    mod: `x mod ${k}`,
  }[op].replace("-", "−");
  return `${name} = ${nameOf(arrays, array.parentId)}.map(${f})`;
}
