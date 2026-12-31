export type Kind = "ok" | "flaky" | "invalid" | "slow";

export type Status =
  | "QUEUED"
  | "RUNNING"
  | "WAITING_RETRY"
  | "SUCCEEDED"
  | "FAILED";

export interface Job {
  id: string;
  kind: Kind;
  status: Status;
  attempts: { durationMs: number; error: string }[];
  retryInMs: number;
}

export const KINDS: Record<Kind, { label: string; hint: string }> = {
  ok: { label: "Thành công", hint: "Xong ngay lần đầu." },
  flaky: {
    label: "Lỗi tạm thời",
    hint: "Hỏng hai lần đầu, lần thứ ba thành công.",
  },
  invalid: {
    label: "Lỗi vĩnh viễn",
    hint: "Dữ liệu sai, thử lại cũng vô ích nên dừng ngay.",
  },
  slow: {
    label: "Quá thời gian",
    hint: "Lần nào cũng quá hạn, dừng khi hết số lần thử.",
  },
};

export const STATUS_LABEL: Record<Status, string> = {
  QUEUED: "Đang xếp hàng",
  RUNNING: "Đang chạy",
  WAITING_RETRY: "Chờ thử lại",
  SUCCEEDED: "Đã xong",
  FAILED: "Thất bại",
};
